package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	DatabaseURL    string
	RedisURL       string
	JWTSecret      string
	JWTAccessTTL   time.Duration
	JWTRefreshTTL  time.Duration
	LDAPHost       string
	LDAPPort       int
	LDAPBaseDN     string
	LDAPBindDN     string
	LDAPBindPassword string
	LDAPUseSSL     bool
	LDAPUserSearchFilter string
	SMTPHost       string
	SMTPPort       int
	SMTPUser       string
	SMTPPassword   string
	SMTPFrom       string
	S3Endpoint     string
	S3AccessKey    string
	S3SecretKey    string
	S3Bucket       string
	S3UseSSL       bool
	AppURL         string
}

// Load reads all configuration from environment variables, applying defaults
// where appropriate and validating required values.
func Load() (*Config, error) {
	cfg := &Config{}

	cfg.DatabaseURL = getEnv("DATABASE_URL", "")
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	cfg.RedisURL = getEnv("REDIS_URL", "localhost:6379")

	cfg.JWTSecret = getEnv("JWT_SECRET", "")
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	accessTTL := getEnv("JWT_ACCESS_TTL", "15m")
	accessDur, err := time.ParseDuration(accessTTL)
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_ACCESS_TTL %q: %w", accessTTL, err)
	}
	cfg.JWTAccessTTL = accessDur

	refreshTTL := getEnv("JWT_REFRESH_TTL", "168h")
	refreshDur, err := time.ParseDuration(refreshTTL)
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_REFRESH_TTL %q: %w", refreshTTL, err)
	}
	cfg.JWTRefreshTTL = refreshDur

	cfg.LDAPHost = getEnv("LDAP_HOST", "")
	cfg.LDAPPort = getEnvInt("LDAP_PORT", 389)
	cfg.LDAPBaseDN = getEnv("LDAP_BASE_DN", "")
	cfg.LDAPBindDN = getEnv("LDAP_BIND_DN", "")
	cfg.LDAPBindPassword = getEnv("LDAP_BIND_PASSWORD", "")
	cfg.LDAPUseSSL = getEnvBool("LDAP_USE_SSL", false)
	cfg.LDAPUserSearchFilter = getEnv("LDAP_USER_SEARCH_FILTER", "(uid=%s)")

	cfg.SMTPHost = getEnv("SMTP_HOST", "")
	cfg.SMTPPort = getEnvInt("SMTP_PORT", 587)
	cfg.SMTPUser = getEnv("SMTP_USER", "")
	cfg.SMTPPassword = getEnv("SMTP_PASSWORD", "")
	cfg.SMTPFrom = getEnv("SMTP_FROM", "noreply@whiteboard.local")

	cfg.S3Endpoint = getEnv("S3_ENDPOINT", "localhost:9000")
	cfg.S3AccessKey = getEnv("S3_ACCESS_KEY", "minioadmin")
	cfg.S3SecretKey = getEnv("S3_SECRET_KEY", "minioadmin")
	cfg.S3Bucket = getEnv("S3_BUCKET", "whiteboard")
	cfg.S3UseSSL = getEnvBool("S3_USE_SSL", false)

	cfg.AppURL = getEnv("APP_URL", "http://localhost")

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val, ok := os.LookupEnv(key); ok {
		n, err := strconv.Atoi(val)
		if err != nil {
			return fallback
		}
		return n
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if val, ok := os.LookupEnv(key); ok {
		b, err := strconv.ParseBool(val)
		if err != nil {
			return fallback
		}
		return b
	}
	return fallback
}
