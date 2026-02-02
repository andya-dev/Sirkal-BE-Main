package config

import (
	"main/server/utils"
	"strings"
)

type Config struct {
	AppPort     string
	PostgresURL string
	RedisURL    string
	Environment string

	Env         string
	CorsOrigins []string

	// Kafka config
	KafkaBrokers []string
	KafkaTopic   string
	KafkaGroupID string

	ScyllaHosts    []string
	ScyllaKeyspace string
	ScyllaUser     string
	ScyllaPassword string

	GROQ_API_KEY_FALLBACK string
}

func Load() *Config {
	return &Config{
		AppPort:     utils.GetEnv("APP_PORT", "8881"),
		PostgresURL: utils.GetEnv("POSTGRES_URL", "postgres://postgres:postgres@localhost:5432/app?sslmode=disable"),
		RedisURL:    utils.GetEnv("REDIS_URL", "redis://localhost:6379/0"),
		Environment: utils.GetEnv("APP_ENV", "local"),
		Env:         utils.GetEnv("ENV", "local"),
		CorsOrigins: strings.Split(utils.GetEnv("CORS_ORIGINS", "http://localhost:5173"), ","),

		KafkaBrokers: strings.Split(utils.GetEnv("KAFKA_BROKERS", "localhost:9092"), ","),
		KafkaTopic:   utils.GetEnv("KAFKA_TOPIC", "chat-messages"),
		KafkaGroupID: utils.GetEnv("KAFKA_GROUP_ID", "my-backend-group"),

		ScyllaHosts:    strings.Split(utils.GetEnv("SCYLLA_HOSTS", "localhost:9042"), ","),
		ScyllaKeyspace: utils.GetEnv("SCYLLA_KEYSPACE", "app"),
		ScyllaUser:     utils.GetEnv("SCYLLA_USER", "cassandra"),
		ScyllaPassword: utils.GetEnv("SCYLLA_PASSWORD", "cassandra"),

		GROQ_API_KEY_FALLBACK: utils.GetEnv("GROQ_API_KEY_FALLBACK", ""),
	}
}
