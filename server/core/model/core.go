package model

import (
	"time"

	"github.com/gocql/gocql"
	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Role         string
	IsActive     bool
}

type Bot struct {
	BotID          gocql.UUID             `db:"bot_id"`
	OwnerAccountID gocql.UUID             `db:"owner_account_id"`
	Description    string                 `db:"description"`
	ModelProvider  string                 `db:"model_provider"`
	ModelName      string                 `db:"model_name"`
	Config         map[string]interface{} `db:"config"` // JSON
	CreatedAt      time.Time              `db:"created_at"`
}

type ConversationParticipant struct {
	ConversationID gocql.UUID `db:"conversation_id"`
	AccountID      gocql.UUID `db:"account_id"`
	Role           string     `db:"role"` // owner | member | bot
	JoinedAt       time.Time  `db:"joined_at"`
}

type Device struct {
	DeviceID    gocql.UUID `db:"device_id"`
	DeviceToken string     `db:"device_token"`
	Platform    string     `db:"platform"`
	LastSeenAt  time.Time  `db:"last_seen_at"`
	AccountID   gocql.UUID `db:"account_id"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
}

type Conversation struct {
	ConversationID gocql.UUID `db:"conversation_id"`
	Type           string     `db:"type"` // direct | group | bot
	Title          string     `db:"title"`
	CreatedBy      gocql.UUID `db:"created_by"`
	CreatedAt      time.Time  `db:"created_at"`
}

type MessageByConversation struct {
	ConversationID gocql.UUID `db:"conversation_id"`
	MessageID      gocql.UUID `db:"message_id"` // TIMEUUID
	AccountID      gocql.UUID `db:"account_id"` // user or bot
	Type           string     `db:"type"`       // text | image | system | tool
	Content        string     `db:"content"`
	CreatedAt      time.Time  `db:"created_at"`
	EditedAt       *time.Time `db:"edited_at"`
	DeletedAt      *time.Time `db:"deleted_at"`
}

type MessageDelivery struct {
	MessageID   gocql.UUID `db:"message_id"`
	DeviceID    gocql.UUID `db:"device_id"`
	DeliveredAt time.Time  `db:"delivered_at"`
	ReadAt      *time.Time `db:"read_at"`
}

type TypingEvent struct {
	ConversationID gocql.UUID `db:"conversation_id"`
	AccountID      gocql.UUID `db:"account_id"`
	StartedAt      time.Time  `db:"started_at"`
}

type ConversationState struct {
	ConversationID    gocql.UUID `db:"conversation_id"`
	AccountID         gocql.UUID `db:"account_id"`
	LastReadMessageID gocql.UUID `db:"last_read_message_id"`
	LastSeenAt        time.Time  `db:"last_seen_at"`
}

type WorkflowRow struct {
	ID          int
	Code        string
	Description string
	Mode        string
	Questions   []byte // JSON dari DB
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type UserKnowledgeRow struct {
	Preferences []byte
	Notes       []byte
}

type UserActivityRow struct {
	ID          int64
	UserID      string
	Type        string
	Target      string
	Description string
	CreatedAt   time.Time
	IsDone      bool
	FinishedAt  *time.Time
}
