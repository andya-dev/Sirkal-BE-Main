package middlewares

import (
	"main/server/helpers"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func RequestContext(baseLogger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// requestid middleware already sets this
		reqID := c.GetRespHeader("X-Request-ID")
		if reqID == "" {
			reqID = c.Get("X-Request-ID")
		}
		if reqID == "" {
			reqID = "no-request-id"
		}

		// Build request scoped logger
		reqLogger := baseLogger.With(
			zap.String("request_id", reqID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.String("ip", c.IP()),
		)

		// Store it once
		c.Locals(helpers.LoggerKey, reqLogger)

		return c.Next()
	}
}
