// app/core/bootstrap.go
package container

import (
	"database/sql"
	"main/server/config"
	"main/server/core/controllers"
	"main/server/core/repository"
	"main/server/core/services"
	"main/server/helpers"
	"main/server/infrastructure"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Container struct {
	Config *config.Config
	Logger *helpers.AppLogger

	DB    *sql.DB
	Redis *redis.Client
	Zap   *zap.Logger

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

	zapLogger, err := infrastructure.NewLogger()
	if err != nil {
		return nil, err
	}

	appLogger := helpers.NewLogger(zapLogger)
	// repository
	repository := repository.NewRepository(db, redis)
	// service
	service := services.NewService(repository, appLogger)
	// controllers
	controller := controllers.NewController(service)

	return &Container{
		Config:     cfg,
		Repository: repository,
		Service:    service,
		Controller: controller,
	}, nil
}
