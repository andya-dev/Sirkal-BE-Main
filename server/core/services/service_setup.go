// app/core/services/Main_service.go

package services

import (
	"main/server/core/interfaces"
	"main/server/helpers"
)

type Service struct {
	repository interfaces.Repository
	log        *helpers.AppLogger
}

func NewService(repository interfaces.Repository, log *helpers.AppLogger) *Service {
	return &Service{repository: repository, log: log}
}

var _ interfaces.Service = (*Service)(nil)
