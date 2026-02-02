package model

import "github.com/google/uuid"

type UserContext struct {
	RequestID string
	UserID    uuid.UUID
	Email     string
	Role      string
}
