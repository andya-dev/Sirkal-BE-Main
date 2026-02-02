// app/core/bootstrap.go
package container

import (
	"database/sql"
	"main/server/api/ws"
	"main/server/config"
	"main/server/core/controllers"
	"main/server/core/repository"
	"main/server/core/services"
	"main/server/infrastructure"
	"main/server/lib/ai"

	fiberRedis "github.com/gofiber/storage/redis"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Container struct {
	Config *config.Config

	DB    *sql.DB
	Redis *redis.Client
	Zap   *zap.Logger

	RateLimitStore *fiberRedis.Storage

	Hub    *ws.Hub                // 🔥 ADD THIS
	Kafka  *infrastructure.Kafka  // 🔥 add Kafka client
	Scylla *infrastructure.Scylla // 🔥 add Scylla

	Repository *repository.Repository
	Service    *services.Service
	Controller *controllers.Controller
}

func NewContainer() (*Container, error) {
	cfg := config.Load()

	db, err := infrastructure.NewPostgres(cfg.PostgresURL)
	if err != nil {
		return nil, err
	}

	redis, err := infrastructure.NewRedis(cfg.RedisURL)
	if err != nil {
		return nil, err
	}

	rateStore, err := infrastructure.NewFiberRedis(cfg.RedisURL)
	if err != nil {
		return nil, err
	}

	logger, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}

	kafkaClient := infrastructure.NewKafka(
		cfg.KafkaBrokers, // from .env, comma separated
		cfg.KafkaGroupID,
		cfg.KafkaTopic,
	)

	scyllaClient, err := infrastructure.NewScylla(
		cfg.ScyllaHosts,
		cfg.ScyllaUser,
		cfg.ScyllaPassword,
		cfg.ScyllaKeyspace,
	)
	if err != nil {
		return nil, err
	}

	// optional: check connectivity immediately
	if err := scyllaClient.Ping(); err != nil {
		return nil, err
	}

	hub := ws.NewHub()
	langchain, err := ai.NewLangchain(cfg.GROQ_API_KEY_FALLBACK)
	if err != nil {
		return nil, err
	}

	repository := repository.NewRepository(db, redis)
	service := services.NewService(repository, hub, kafkaClient, langchain)
	controller := controllers.NewController(service)

	return &Container{
		Config:         cfg,
		DB:             db,
		Redis:          redis,
		Zap:            logger,
		RateLimitStore: rateStore,
		Hub:            hub,
		Kafka:          kafkaClient,
		Scylla:         scyllaClient,

		Repository: repository,
		Service:    service,
		Controller: controller,
	}, nil
}
