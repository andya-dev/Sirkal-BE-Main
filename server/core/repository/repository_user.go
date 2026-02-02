package repository

import (
	"context"
	"database/sql"
	"main/server/constant"
	"main/server/core/model"

	"github.com/google/uuid"
	"github.com/jackc/pgconn"
)

func (r *Repository) GetUser(tx *sql.Tx, id int) error {
	_, err := tx.Exec("SELECT * FROM users WHERE id=$1", id)
	return err
}

func (r *Repository) UpdateUser(tx *sql.Tx, id int) error {
	_, err := tx.Exec("UPDATE users SET name='x' WHERE id=$1", id)
	return err
}

func (r *Repository) InsertLog(tx *sql.Tx) error {
	_, err := tx.Exec("INSERT INTO logs(msg) VALUES('done')")
	return err
}

func (r *Repository) GetUserByEmail(
	ctx context.Context,
	email string,
) (*model.User, error) {

	var u model.User

	err := r.db.QueryRowContext(ctx, `
		SELECT
			u.id,
			u.email,
			u.password_hash,
			COALESCE(r.name, 'viewer') AS role,
			u.is_active
		FROM users u
		LEFT JOIN user_roles ur ON ur.user_id = u.id
		LEFT JOIN roles r ON r.id = ur.role_id
		WHERE u.email = $1
	`, email).Scan(
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.Role,
		&u.IsActive,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, constant.ErrUnauthorized
		}
		return nil, err
	}

	if !u.IsActive {
		return nil, constant.ErrUnauthorized
	}

	return &u, nil
}

func (r *Repository) InsertUser(
	ctx context.Context,
	u model.UserCreate,
) (model.User, error) {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.User{}, err
	}
	defer tx.Rollback()

	var userID uuid.UUID

	err = tx.QueryRowContext(ctx, `
		INSERT INTO users (email, password_hash, full_name)
		VALUES ($1, $2, $3)
		RETURNING id
	`,
		u.Email,
		u.PasswordHash,
		u.FullName,
	).Scan(&userID)

	if err != nil {
		// 👇 THIS is the key part
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
				return model.User{}, constant.ErrEmailAlreadyUsed
			}
		}
		return model.User{}, err
	}

	// assign default role
	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = 'viewer'
	`, userID)
	if err != nil {
		return model.User{}, err
	}

	// create profile
	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_profiles (user_id)
		VALUES ($1)
	`, userID)
	if err != nil {
		return model.User{}, err
	}

	if err := tx.Commit(); err != nil {
		return model.User{}, err
	}

	return model.User{
		ID:    userID,
		Email: u.Email,
		Role:  "viewer",
	}, nil
}
