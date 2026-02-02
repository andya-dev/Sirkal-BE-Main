package interfaces

import (
	"context"
	"database/sql"
	"main/server/core/model"
	"time"
)

type Repository interface {
	InsertUser(ctx context.Context, user model.UserCreate) (model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)

	BeginTx(ctx context.Context) (*sql.Tx, error)

	GetUser(tx *sql.Tx, id int) error
	UpdateUser(tx *sql.Tx, id int) error
	InsertLog(tx *sql.Tx) error

	Allow(ctx context.Context, userID string) (bool, error)

	// Not Yet Implemented
	GetWorkflowByID(ctx context.Context, workflowId int) (model.Workflow, error)

	CountTodayUserActivity(ctx context.Context, userID string, target string) (int, error)
	InsertUserActivity(ctx context.Context, activity model.UserActivity) error
	MarkDoneTodayUserActivity(ctx context.Context, userID string, target string, now time.Time) error

	GetUserKnowledge(ctx context.Context, userID string) (model.UserKnowledge, error)
	GetUserActivity(ctx context.Context, userID string) ([]model.UserActivity, error)
	WorkflowActionHistory(ctx context.Context, userID string) ([]model.WorkflowAction, error)
}
