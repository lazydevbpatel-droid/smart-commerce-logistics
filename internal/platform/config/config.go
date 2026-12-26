package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppEnv          string
	HTTPAddr        string
	DatabaseURL     string
	DBMaxConns      int32
	DBMinConns      int32
	ShutdownTimeout time.Duration

	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:          env("APP_ENV", "development"),
		HTTPAddr:        env("HTTP_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		DBMaxConns:      10,
		DBMinConns:      2,
		ShutdownTimeout: 10 * time.Second,
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	cfg.JWTSecret = os.Getenv("JWT_SECRET")
	if len(cfg.JWTSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must contain at least 32 characters")
	}

	max, err := int32Env("DB_MAX_CONNS", cfg.DBMaxConns)
	if err != nil {
		return Config{}, err
	}

	min, err := int32Env("DB_MIN_CONNS", cfg.DBMinConns)
	if err != nil {
		return Config{}, err
	}

	if min < 0 || max < 1 || min > max {
		return Config{}, fmt.Errorf(
			"invalid DB connection limits: min=%d max=%d",
			min, max,
		)
	}

	cfg.DBMinConns, cfg.DBMaxConns = min, max

	d, err := time.ParseDuration(
		env("SHUTDOWN_TIMEOUT", cfg.ShutdownTimeout.String()),
	)
	if err != nil || d <= 0 {
		return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be a positive duration")
	}
	cfg.ShutdownTimeout = d

	cfg.AccessTokenTTL, err = durationEnv(
		"ACCESS_TOKEN_TTL",
		cfg.AccessTokenTTL,
	)
	if err != nil {
		return Config{}, err
	}

	cfg.RefreshTokenTTL, err = durationEnv(
		"REFRESH_TOKEN_TTL",
		cfg.RefreshTokenTTL,
	)
	if err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

func int32Env(k string, fallback int32) (int32, error) {
	v := os.Getenv(k)
	if v == "" {
		return fallback, nil
	}

	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", k, err)
	}
	return int32(n), nil
}

func durationEnv(k string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(k)
	if v == "" {
		return fallback, nil
	}

	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration", k)
	}
	return d, nil
}
