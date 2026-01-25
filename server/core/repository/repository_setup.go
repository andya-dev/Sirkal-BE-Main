// app/core/services/Main_service.go

package repository

import (
	"database/sql"
	"main/server/core/interfaces"

	"github.com/redis/go-redis/v9"
)

type Repository struct {
	db    *sql.DB
	redis *redis.Client
}

func NewRepository(db *sql.DB, redis *redis.Client) *Repository {
	return &Repository{db: db}
}

// compile-time interface check
var _ interfaces.Repository = (*Repository)(nil)
