package helpers

import (
	"main/server/core/model"
	"sync"
)

type WorkflowSessionStore struct {
	mu       sync.Mutex
	sessions map[string]*model.WorkflowSession // userID → session
}

func NewWorkflowSessionStore() *WorkflowSessionStore {
	return &WorkflowSessionStore{
		sessions: make(map[string]*model.WorkflowSession),
	}
}

func (s *WorkflowSessionStore) Get(userID string) *model.WorkflowSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessions[userID]
}

func (s *WorkflowSessionStore) Set(userID string, sess *model.WorkflowSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[userID] = sess
}

func (s *WorkflowSessionStore) Clear(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, userID)
}
