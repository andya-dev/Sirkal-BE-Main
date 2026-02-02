package model

import (
	"strings"
	"time"
)

type UserCreate struct {
	Email        string
	PasswordHash string
	FullName     string
}

type UserScope struct {
	Knowledge       UserKnowledge
	Activity        []UserActivity
	WorkflowHistory []WorkflowAction
}

type UserKnowledge struct {
	Preferences map[string]string
	Notes       []string
}

// Summary returns a compact, prompt-safe description
func (k UserKnowledge) Summary() string {
	if len(k.Preferences) == 0 && len(k.Notes) == 0 {
		return "- No known preferences."
	}

	var sb strings.Builder

	if len(k.Preferences) > 0 {
		sb.WriteString("- Preferences:\n")
		for k, v := range k.Preferences {
			sb.WriteString("  • " + k + ": " + v + "\n")
		}
	}

	if len(k.Notes) > 0 {
		sb.WriteString("- Notes:\n")
		for _, n := range k.Notes {
			sb.WriteString("  • " + n + "\n")
		}
	}

	return sb.String()
}

type UserActivity struct {
	ID     int64
	UserID string

	Type        string // "habit", "workflow", "payment", etc
	Target      string // e.g. "workout", "reading", "meditation"
	Description string
	CreatedAt   time.Time

	IsDone     bool
	FinishedAt *time.Time
}

func (a UserActivity) Summary() string {
	return a.Type + " → " + a.Target
}

type WorkflowAction struct {
	WorkflowID   int
	WorkflowCode string
	Action       string
	UserID       string
	CreatedAt    time.Time
}

type ActivityIntent struct {
	Type       string // "log_activity", "complete_activity", "check_activity", "none"
	Target     string // "workout", "reading", etc
	Time       string // "today", "yesterday", "unspecified"
	Confidence float64
}
