package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/joho/godotenv"
)

const minSecretBytes = 32

type Config struct {
	AppEnv       string
	Port         string
	DatabaseURL  string
	JWTSecret    string
	JWTTTL       time.Duration
	CookieSecure bool
	UploadDir    string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	ttl, err := time.ParseDuration(getenv("JWT_TTL", "8h"))
	if err != nil {
		return Config{}, errors.New("JWT_TTL must be a duration, such as 8h")
	}

	cfg := Config{
		AppEnv:       getenv("APP_ENV", "development"),
		Port:         getenv("PORT", "8080"),
		DatabaseURL:  getenv("DATABASE_URL", ""),
		JWTSecret:    getenv("JWT_SECRET", ""),
		JWTTTL:       ttl,
		CookieSecure: getenv("COOKIE_SECURE", "false") == "true",
		UploadDir:    getenv("UPLOAD_DIR", "./uploads"),
	}
	return cfg, cfg.validate()
}

func (cfg Config) validate() error {
	if cfg.DatabaseURL == "" {
		return errors.New("DATABASE_URL is missing")
	}
	if len(cfg.JWTSecret) < minSecretBytes {
		return fmt.Errorf("JWT_SECRET must have at least %d bytes", minSecretBytes)
	}
	if cfg.JWTTTL <= 0 {
		return errors.New("JWT_TTL must be positive")
	}
	return nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
