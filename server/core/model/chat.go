package model

import "time"

type ChatEvent struct {
	Event string      `json:"event"`
	Data  ChatPayload `json:"data"`
}

type ChatPayload struct {
	ConversationID string    `json:"conversation_id"`
	SenderID       string    `json:"sender_id"`
	ReceiverID     string    `json:"receiver_id"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
}

type Workflow struct {
	ID          int
	Code        string
	Description string
	Questions   []WorkflowQuestion
	Mode        string // "sync" | "interactive"
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type WorkflowSession struct {
	UserID     string
	WorkflowID int
	StepIndex  int
	Confirmed  bool
	Answers    map[string]string
	CreatedAt  time.Time
	LastActive time.Time
}

type WorkflowQuestion struct {
	ID       string
	Question string
	Required bool
	Validate func(input string) bool
	Invalid  string
}

type GetUserWorkflowsResponse struct {
	Workflows []Workflow `json:"workflows"`
	AsString  string     `json:"as_string"`
}

type RouterResponse struct {
	Type      string           `json:"type"`
	Workflows []RoutedWorkflow `json:"workflows"`
	Activity  ActivityIntent   `json:"activity"`
	Reason    string           `json:"reason"`
}

type RoutedWorkflow struct {
	ID         int
	Confidence float64
}
