// app/core/middleware/auth.go
package middlewares

import (
	"strings"

	"main/server/core/model"
	"main/server/helpers"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var jwtSecret = []byte("super-secret-key") // move to env later

func Auth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		auth := c.Get("Authorization")
		if auth == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "Missing Authorization header")
		}

		parts := strings.Split(auth, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return fiber.NewError(fiber.StatusUnauthorized, "Invalid Authorization format")
		}

		tokenStr := parts[1]

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid signing method")
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			return fiber.NewError(fiber.StatusUnauthorized, "Invalid or expired token")
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return fiber.NewError(fiber.StatusUnauthorized, "Invalid token claims")
		}

		// Build your unified user object
		userID, err := uuid.Parse(claims["sub"].(string))
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "Invalid user ID format")
		}

		user := &model.UserContext{
			UserID: userID,
			Email:  claims["email"].(string),
			Role:   claims["role"].(string),
		}

		// Store in context once, use everywhere
		c.Locals(helpers.UserContextKey, user)

		return c.Next()
	}
}

func CSRF() fiber.Handler {
	return func(c *fiber.Ctx) error {
		cookie := c.Cookies("csrf_token")
		header := c.Get("X-CSRF-Token")

		if cookie == "" || header == "" || cookie != header {
			return fiber.NewError(fiber.StatusForbidden, "CSRF validation failed")
		}

		return c.Next()
	}
}
