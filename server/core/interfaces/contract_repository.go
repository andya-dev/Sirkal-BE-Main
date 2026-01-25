package interfaces

import (
	"context"
	"database/sql"
)

type Repository interface {
	BeginTx(ctx context.Context) (*sql.Tx, error)

	GetUser(tx *sql.Tx, id int) error
	UpdateUser(tx *sql.Tx, id int) error
	InsertLog(tx *sql.Tx) error
}
