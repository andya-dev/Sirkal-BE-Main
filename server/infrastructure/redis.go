// app/infrastructure/redis.go
package infrastructure

import (
	"context"
	"time"

	fiberRedis "github.com/gofiber/storage/redis"

	"github.com/redis/go-redis/v9"
)

func NewRedis(url string) (*redis.Client, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}

	// Optional tuning
	opt.DialTimeout = 5 * time.Second
	opt.ReadTimeout = 3 * time.Second
	opt.WriteTimeout = 3 * time.Second
	opt.PoolSize = 20
	opt.MinIdleConns = 5

	rdb := redis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return rdb, nil
}

func NewFiberRedis(url string) (*fiberRedis.Storage, error) {
	return fiberRedis.New(fiberRedis.Config{
		URL: url,
	}), nil
}
