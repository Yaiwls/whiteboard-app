package service

import (
	"errors"

	"github.com/minio/minio-go/v7"
	"github.com/go-redis/redis/v8"

	"github.com/whiteboard-app/backend/internal/config"
	"github.com/whiteboard-app/backend/internal/repository"
)

// ─── Sentinel Errors ───

var (
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrBadRequest         = errors.New("bad request")
	ErrNotFound           = errors.New("not found")
	Err2FARequired        = errors.New("2FA verification required")
	ErrInvalid2FACode     = errors.New("invalid 2FA code")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTokenExpired       = errors.New("token expired")
	ErrInvalidToken       = errors.New("invalid token")
	ErrNotMember          = errors.New("not a workspace member")
	ErrNotAdmin           = errors.New("admin access required")
	ErrNotEditor          = errors.New("editor access required")
)

// ─── Service ───

// Service provides the business logic layer for the whiteboard application.
type Service struct {
	repo        *repository.PostgresRepo
	cfg         *config.Config
	rdb         *redis.Client
	minioClient *minio.Client
}

// NewService creates a new Service instance.
func NewService(repo *repository.PostgresRepo, cfg *config.Config, rdb *redis.Client, minioClient *minio.Client) *Service {
	return &Service{
		repo:        repo,
		cfg:         cfg,
		rdb:         rdb,
		minioClient: minioClient,
	}
}
