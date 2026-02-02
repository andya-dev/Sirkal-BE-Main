package controllers

import (
	"fmt"
	"main/server/constant"
	"main/server/core/model"
	"main/server/helpers"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func (c *Controller) Me(ctx *fiber.Ctx) error {
	log := helpers.Log(ctx)

	user := helpers.MetadataFromContext(ctx)
	if user == nil {
		log.Warn("unauthorized request")
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	log.Info("user fetched",
		zap.String("user_id", user.UserID.String()),
	)

	c.service.Health(ctx.Context())

	return ctx.JSON(fiber.Map{
		"user_id": user.UserID,
		"email":   user.Email,
		"role":    user.Role,
	})
}

func (c *Controller) Login(ctx *fiber.Ctx) error {
	var req model.LoginRequest

	if err := ctx.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid body")
	}

	if req.Email == "" || req.Password == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Email and password required")
	}

	tokens, userCtx, err := c.service.Login(
		ctx.Context(),
		req.Email,
		req.Password,
	)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid credentials")
	}

	ctx.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    tokens.RefreshToken,
		HTTPOnly: true,
		Secure:   true, // true in production
		SameSite: fiber.CookieSameSiteStrictMode,
		Path:     "/refresh",
		MaxAge:   60 * 60 * 24 * 30, // 30 days
	})

	csrfToken, err := helpers.GenerateCSRFToken()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to generate CSRF token")
	}

	ctx.Cookie(&fiber.Cookie{
		Name:     "csrf_token",
		Value:    csrfToken,
		HTTPOnly: false, // JS must read this
		Secure:   true,
		SameSite: fiber.CookieSameSiteStrictMode,
		Path:     "/refresh",
		MaxAge:   60 * 60 * 8, // 8 hours
	})

	return ctx.JSON(fiber.Map{
		"access_token": tokens.AccessToken,
		"token_type":   "Bearer",
		"user": fiber.Map{
			"id":    userCtx.UserID,
			"email": userCtx.Email,
			"role":  userCtx.Role,
		},
	})
}

func (c *Controller) Register(ctx *fiber.Ctx) error {
	var req model.RegisterRequest

	if err := ctx.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid body")
	}

	if req.Email == "" || req.Password == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Email and password required")
	}

	token, userCtx, err := c.service.Register(
		ctx.Context(),
		req.Email,
		req.Password,
		req.FullName,
	)
	if err != nil {
		switch err {
		case constant.ErrEmailAlreadyUsed:
			return fiber.NewError(fiber.StatusConflict, "Email already registered")
		default:
			fmt.Println("error", err)
			return fiber.NewError(fiber.StatusBadRequest, "Registration failed")
		}
	}

	return ctx.JSON(fiber.Map{
		"token": token,
		"type":  "Bearer",
		"user": fiber.Map{
			"id":    userCtx.UserID,
			"email": userCtx.Email,
			"role":  userCtx.Role,
		},
	})
}

func (c *Controller) RefreshToken(ctx *fiber.Ctx) error {
	refreshToken := ctx.Cookies("refresh_token")
	if refreshToken == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "Missing refresh token")
	}

	accessToken, err := c.service.RefreshToken(
		ctx.Context(),
		refreshToken,
	)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid refresh token")
	}

	return ctx.JSON(fiber.Map{
		"access_token": accessToken,
		"token_type":   "Bearer",
	})
}
