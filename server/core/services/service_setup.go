// app/core/services/Main_service.go

package services

import (
	"main/server/core/interfaces"
	"main/server/core/model"
	"main/server/infrastructure"
	"sync"

	"github.com/tmc/langchaingo/llms"
)

type Service struct {
	repository interfaces.Repository
	rt         interfaces.RealtimeGateway
	kafka      *infrastructure.Kafka
	jwtSecret  []byte
	ai         llms.Model
	mu         sync.Mutex
	sessions   map[string]*model.WorkflowSession
}

func NewService(repository interfaces.Repository, rt interfaces.RealtimeGateway, kafka *infrastructure.Kafka, ai llms.Model) *Service {
	return &Service{
		repository: repository,
		rt:         rt,
		kafka:      kafka,
		jwtSecret:  []byte("super-secret-key"),
		ai:         ai,
		sessions:   map[string]*model.WorkflowSession{},
	}
}

var _ interfaces.Service = (*Service)(nil)
