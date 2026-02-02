package services

import (
	"context"
	"main/server/helpers"
)

func (s *Service) Health(ctx context.Context) string {
	log := helpers.LogFromContext(ctx)

	log.Info("health check called from service")

	return "user service ok"
}
