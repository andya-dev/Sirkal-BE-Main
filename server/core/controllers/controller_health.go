package controllers

import (
	"main/server/helpers"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func (c *Controller) Health(ctx *fiber.Ctx) error {

	log := helpers.Log(ctx)

	lol := c.service.Health(ctx.Context())
	log.Info("lol fetched", zap.String("lol", lol))
	return ctx.JSON(fiber.Map{
		"status": c.service.Health(ctx.Context()),
	})
}
