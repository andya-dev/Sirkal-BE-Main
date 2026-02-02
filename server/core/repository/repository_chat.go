package repository

import (
	"context"
	"main/server/scripts"
	"math"
	"time"
)

func (l *Repository) Allow(ctx context.Context, userID string) (bool, error) {
	// ---- L1: local memory limiter ----
	if !l.allowL1(userID) {
		return false, nil
	}

	// ---- L2: Redis global limiter ----
	key := "rl:" + userID

	now := time.Now().Unix()
	capacity := 20.0
	refillRate := 2.0 // 2 msg/sec → 20 in 10s
	requested := 1.0

	res, err := l.redis.Eval(ctx, scripts.RateLimitLua, []string{key},
		capacity,
		refillRate,
		now,
		requested,
	).Int()
	if err != nil {
		return false, err
	}

	return res == 1, nil
}

func (l *Repository) allowL1(userID string) bool {
	const (
		capacity   = 5.0 // small burst per node
		refillRate = 2.0 // 2 msg/sec
	)

	now := time.Now()

	l.l1Mu.Lock()
	defer l.l1Mu.Unlock()

	b, ok := l.l1Bucket[userID]
	if !ok {
		b = &l1Bucket{
			tokens: capacity,
			last:   now,
		}
		l.l1Bucket[userID] = b
	}

	elapsed := now.Sub(b.last).Seconds()
	b.tokens = math.Min(capacity, b.tokens+(elapsed*refillRate))
	b.last = now

	if b.tokens < 1 {
		return false
	}

	b.tokens -= 1
	return true
}
