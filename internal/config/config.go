package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	HTTPPort string
	DBHost   string
	DBPort   string
	DBUser   string
	DBPass   string
	DBName   string
	MaxConns int32
}

func Load() Config {
	c := Config{
		HTTPPort: env("HTTP_PORT", "8080"),
		DBHost:   env("DB_HOST", "localhost"),
		DBPort:   env("DB_PORT", "5432"),
		DBUser:   env("DB_USER", "wallet"),
		DBPass:   env("DB_PASSWORD", "wallet"),
		DBName:   env("DB_NAME", "wallet"),
	}
	if n, err := strconv.Atoi(env("DB_MAX_CONNS", "50")); err == nil {
		c.MaxConns = int32(n)
	}
	return c
}

func (c Config) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName)
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
