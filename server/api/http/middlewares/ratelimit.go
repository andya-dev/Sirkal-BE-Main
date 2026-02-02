// app/server/api/http/middlewares/ratelimit.go
package middlewares

import (
	"fmt"
	"time"

	"main/server/helpers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/storage/redis"
	"github.com/google/uuid"
)

func RateLimit(store *redis.Storage) fiber.Handler {

	return limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Minute,
		Storage:    store, // 🔥 Redis-backed storage
		KeyGenerator: func(c *fiber.Ctx) string {
			ip := c.IP()
			user := helpers.MetadataFromContext(c)

			if user != nil && user.UserID != uuid.Nil {
				return fmt.Sprintf("user:%s|ip:%s", user.UserID.String(), ip)
			}
			return fmt.Sprintf("ip:%s", ip)
		},
		LimitReached: func(c *fiber.Ctx) error {
			return fiber.NewError(
				fiber.StatusTooManyRequests,
				"Too many requests, slow down",
			)
		},
	})
}
