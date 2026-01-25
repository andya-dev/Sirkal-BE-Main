package config

import "main/server/utils"

type Config struct {
	AppPort     string
	PostgresURL string
	RedisURL    string
	Environment string
}

func Load() *Config {
	return &Config{
		AppPort:     utils.GetEnv("APP_PORT", "8000"),
		PostgresURL: utils.GetEnv("POSTGRES_URL", "postgres://postgres:postgres@localhost:5432/app?sslmode=disable"),
		RedisURL:    utils.GetEnv("REDIS_URL", "redis://localhost:6379/0"),
		Environment: utils.GetEnv("APP_ENV", "local"),
	}
}
