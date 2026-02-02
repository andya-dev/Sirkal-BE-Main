// app/server/api/http/middlewares/logger.go
package middlewares

import (
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func Logger() fiber.Handler {
	return logger.New(logger.Config{
		// Example format:
		// 2026-01-25 10:12:43 | 200 | 15ms | 192.168.1.1 | GET | /api/me
		Format: "${time} | ${status} | ${latency} | ${ip} | ${method} | ${path}\n",

		TimeFormat: "2006-01-02 15:04:05",
		TimeZone:   "Local",

		Output: os.Stdout,

		DisableColors: false,

		TimeInterval: 500 * time.Millisecond,
	})
}
