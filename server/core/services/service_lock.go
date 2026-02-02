package services

import "main/server/core/model"

func (s *Service) GetSessionMemory(userID string) *model.WorkflowSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessions[userID]
}

func (s *Service) SetSessionMemory(userID string, sess *model.WorkflowSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[userID] = sess
}

func (s *Service) ClearSessionMemory(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, userID)
}
