package helpers

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

const LoggerKey = "request_logger"

func Log(c *fiber.Ctx) *zap.Logger {
	return LogFromContext(c.Context())
}

// Log returns the request-scoped logger if exists, otherwise global logger
func LogFromContext(ctx context.Context) *zap.Logger {

	if l := ctx.Value(LoggerKey); l != nil {
		if logger, ok := l.(*zap.Logger); ok {
			return logger
		}
	}
	return zap.L()
}
