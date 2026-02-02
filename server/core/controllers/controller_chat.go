package controllers

import (
	"main/server/helpers"

	"github.com/gofiber/fiber/v2"
)

func (c *Controller) SendChatWebsite(ctx *fiber.Ctx) error {

	log := helpers.Log(ctx)
	user := helpers.MetadataFromContext(ctx)
	if user == nil {
		log.Warn("unauthorized request")
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	return nil
}
