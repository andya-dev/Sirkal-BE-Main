// app/core/services/Main_service.go

package repository

import (
	"database/sql"
	"main/server/core/interfaces"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type l1Bucket struct {
	tokens float64
	last   time.Time
}

type Repository struct {
	db    *sql.DB
	redis *redis.Client

	// L1 cache
	l1Mu     sync.Mutex
	l1Bucket map[string]*l1Bucket
}

func NewRepository(db *sql.DB, redis *redis.Client) *Repository {
	return &Repository{
		db:       db,
		redis:    redis,
		l1Bucket: make(map[string]*l1Bucket),
	}
}

// compile-time interface check
var _ interfaces.Repository = (*Repository)(nil)
