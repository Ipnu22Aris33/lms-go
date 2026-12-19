package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv            string
	AppPort           string
	DatabaseURL       string
	SeedAdminName      string
	SeedAdminRole     string
	SeedAdminEmail    string
	SeedAdminPassword string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:            os.Getenv("APP_ENV"),
		AppPort:           os.Getenv("APP_PORT"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		SeedAdminName:      os.Getenv("SEED_ADMIN_NAME"),
		SeedAdminRole:     os.Getenv("SEED_ADMIN_ROLE"),
		SeedAdminEmail:    os.Getenv("SEED_ADMIN_EMAIL"),
		SeedAdminPassword: os.Getenv("SEED_ADMIN_PASSWORD"),
	}

	if cfg.AppEnv == "" {
		cfg.AppEnv = "development"
		fmt.Print("env development")
	}

	if cfg.AppPort == "" {
		cfg.AppPort = "8080"
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("database_url is required")
	}

	if strings.TrimSpace(cfg.SeedAdminName) == "" || strings.TrimSpace(cfg.SeedAdminEmail) == "" || strings.TrimSpace(cfg.SeedAdminRole) == "" || strings.TrimSpace(cfg.SeedAdminPassword) == "" {
		return nil, fmt.Errorf("admin credentials are required")
	}

	return cfg, nil
}
