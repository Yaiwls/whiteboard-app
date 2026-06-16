package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/whiteboard-app/backend/internal/config"
	"github.com/whiteboard-app/backend/internal/handler"
	"github.com/whiteboard-app/backend/internal/middleware"
	"github.com/whiteboard-app/backend/internal/repository"
	"github.com/whiteboard-app/backend/internal/service"
	"github.com/whiteboard-app/backend/internal/ws"
)

func main() {
	logger := log.New(os.Stdout, "[whiteboard] ", log.LstdFlags|log.Lmsgprefix)

	// ── Load Configuration ──
	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("Failed to load config: %v", err)
	}
	logger.Println("Configuration loaded successfully")

	// ── Connect to PostgreSQL ──
	ctx := context.Background()

	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		logger.Fatalf("Failed to parse DATABASE_URL: %v", err)
	}
	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = 1 * time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute
	poolConfig.HealthCheckPeriod = 1 * time.Minute

	dbPool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		logger.Fatalf("Failed to create pgx pool: %v", err)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		logger.Fatalf("Failed to ping PostgreSQL: %v", err)
	}
	logger.Println("Connected to PostgreSQL")

	// ── Run Migrations ──
	migrationsPath := "file://internal/migrations"
	m, err := migrate.New(migrationsPath, cfg.DatabaseURL)
	if err != nil {
		logger.Fatalf("Failed to create migrate instance: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		logger.Fatalf("Failed to run migrations: %v", err)
	}
	logger.Println("Database migrations applied")

	sourceErr, dbErr := m.Close()
	if sourceErr != nil {
		logger.Printf("Warning: migrate source close error: %v", sourceErr)
	}
	if dbErr != nil {
		logger.Printf("Warning: migrate db close error: %v", dbErr)
	}

	// ── Connect to Redis ──
	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.RedisURL,
		Password:     "",
		DB:           0,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Fatalf("Failed to ping Redis: %v", err)
	}
	logger.Println("Connected to Redis")

	// ── Connect to MinIO and ensure bucket exists ──
	minioClient, err := minio.New(cfg.S3Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""),
		Secure: cfg.S3UseSSL,
	})
	if err != nil {
		logger.Fatalf("Failed to create MinIO client: %v", err)
	}

	bucketExists, err := minioClient.BucketExists(ctx, cfg.S3Bucket)
	if err != nil {
		logger.Fatalf("Failed to check MinIO bucket: %v", err)
	}
	if !bucketExists {
		if err := minioClient.MakeBucket(ctx, cfg.S3Bucket, minio.MakeBucketOptions{}); err != nil {
			logger.Fatalf("Failed to create MinIO bucket %q: %v", cfg.S3Bucket, err)
		}
		logger.Printf("Created MinIO bucket: %s", cfg.S3Bucket)
	} else {
		logger.Printf("MinIO bucket already exists: %s", cfg.S3Bucket)
	}

	// ── Initialize layers ──
	repo := repository.NewPostgresRepo(dbPool)
	svc := service.NewService(repo, cfg, rdb, minioClient)
	h := handler.NewHandler(svc)
	hub := ws.NewHub(repo, cfg)

	// Start WebSocket hub
	go hub.Run()

	// Seed system templates
	if err := svc.SeedTemplates(ctx); err != nil {
		logger.Printf("Warning: failed to seed templates: %v", err)
	}

	if err := svc.SeedAdmin(ctx); err != nil {
		logger.Printf("Warning: failed to seed admin user: %v", err)
	}

	// ── Setup Gin Router ──
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(middleware.LoggingMiddleware())
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware(true))

	// Health check
	router.GET("/api/health", func(c *gin.Context) {
		health := gin.H{
			"status":    "ok",
			"timestamp": time.Now().UTC(),
		}
		if err := dbPool.Ping(c.Request.Context()); err != nil {
			health["postgres"] = "unhealthy"
		} else {
			health["postgres"] = "healthy"
		}
		if err := rdb.Ping(c.Request.Context()).Err(); err != nil {
			health["redis"] = "unhealthy"
		} else {
			health["redis"] = "healthy"
		}
		c.JSON(http.StatusOK, health)
	})

	// ── API Routes ──
	api := router.Group("/api")

	// Public routes (no auth required)
	h.RegisterPublicRoutes(api)

	// Protected routes (auth required)
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(cfg))
	h.RegisterProtectedRoutes(protected)

	// WebSocket endpoint (auth via query param token)
	api.GET("/v1/boards/:id/ws", hub.HandleWebSocket())

	// ── Start Server ──
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Printf("Server starting on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Printf("Server forced shutdown: %v", err)
	}

	logger.Println("Server exited")
}
