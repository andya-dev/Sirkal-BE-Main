// app/routes/routes.go
package routes

import (
	"main/server/api/http/middlewares"
	"main/server/api/ws"
	"main/server/core/container"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

// app/server/api/http/routes/routes.go
func Register(app *fiber.App, c *container.Container) {
	api := app.Group("/api")

	api.Get("/health",
		middlewares.RateLimit(c.RateLimitStore),
		c.Controller.Health,
	)

	api.Post("/login", c.Controller.Login)
	api.Post("/register", c.Controller.Register)
	api.Post("/refresh-token", middlewares.CSRF(), c.Controller.RefreshToken)

	app.Use("/ws", func(ctx *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(ctx) {
			return ctx.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws/chat", websocket.New(ws.ChatHandler(c.Hub, c.Service)))

	protected := api.Group("/",
		middlewares.Auth(),
		middlewares.RateLimit(c.RateLimitStore),
	)

	protected.Get("/me", c.Controller.Me)
}
