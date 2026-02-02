package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"main/server/constant"
	"main/server/core/model"
	"time"
)

func (r *Repository) GetWorkflowByID(
	ctx context.Context,
	workflowID int,
) (model.Workflow, error) {

	var row model.WorkflowRow

	err := r.db.QueryRowContext(ctx, `
		SELECT 
			id,
			code,
			description,
			mode,
			questions,
			created_at,
			updated_at
		FROM workflows
		WHERE id = $1
	`, workflowID).Scan(
		&row.ID,
		&row.Code,
		&row.Description,
		&row.Mode,
		&row.Questions,
		&row.CreatedAt,
		&row.UpdatedAt,
	)

	if err != nil {
		return model.Workflow{}, err
	}

	var questions []model.WorkflowQuestion
	if err := json.Unmarshal(row.Questions, &questions); err != nil {
		return model.Workflow{}, err
	}

	wf := model.Workflow{
		ID:          row.ID,
		Code:        row.Code,
		Description: row.Description,
		Mode:        row.Mode,
		Questions:   questions,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}

	return wf, nil
}

func (r *Repository) InsertUserActivity(
	ctx context.Context,
	activity model.UserActivity,
) error {

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_activities (
			user_id,
			type,
			target,
			description,
			is_done,
			finished_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`,
		activity.UserID,
		activity.Type,
		activity.Target,
		activity.Description,
		activity.IsDone,
		activity.FinishedAt,
	)

	return err
}

func (r *Repository) MarkDoneTodayUserActivity(
	ctx context.Context,
	userID string,
	target string,
	now time.Time,
) error {

	res, err := r.db.ExecContext(ctx, `
		UPDATE user_activities
		SET
			is_done = true,
			finished_at = $1
		WHERE
			user_id = $2
			AND target = $3
			AND created_at::date = $1::date
			AND is_done = false
	`,
		now,
		userID,
		target,
	)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return constant.ErrAlreadyDone // or ErrNotFound / ErrNoTodayActivity
	}

	return nil
}

func (r *Repository) GetUserKnowledge(
	ctx context.Context,
	userID string,
) (model.UserKnowledge, error) {

	var row model.UserKnowledgeRow

	err := r.db.QueryRowContext(ctx, `
		SELECT
			preferences,
			notes
		FROM user_knowledge
		WHERE user_id = $1
	`, userID).Scan(
		&row.Preferences,
		&row.Notes,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			// empty knowledge is valid
			return model.UserKnowledge{
				Preferences: map[string]string{},
				Notes:       []string{},
			}, nil
		}
		return model.UserKnowledge{}, err
	}

	var prefs map[string]string
	if err := json.Unmarshal(row.Preferences, &prefs); err != nil {
		return model.UserKnowledge{}, err
	}

	var notes []string
	if err := json.Unmarshal(row.Notes, &notes); err != nil {
		return model.UserKnowledge{}, err
	}

	return model.UserKnowledge{
		Preferences: prefs,
		Notes:       notes,
	}, nil
}

func (r *Repository) GetUserActivity(
	ctx context.Context,
	userID string,
) ([]model.UserActivity, error) {

	rows, err := r.db.QueryContext(ctx, `
		SELECT
			id,
			user_id,
			type,
			target,
			description,
			created_at,
			is_done,
			finished_at
		FROM user_activities
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	activities := make([]model.UserActivity, 0)

	for rows.Next() {
		var row model.UserActivityRow

		if err := rows.Scan(
			&row.ID,
			&row.UserID,
			&row.Type,
			&row.Target,
			&row.Description,
			&row.CreatedAt,
			&row.IsDone,
			&row.FinishedAt,
		); err != nil {
			return nil, err
		}

		activities = append(activities, model.UserActivity{
			ID:          row.ID,
			UserID:      row.UserID,
			Type:        row.Type,
			Target:      row.Target,
			Description: row.Description,
			CreatedAt:   row.CreatedAt,
			IsDone:      row.IsDone,
			FinishedAt:  row.FinishedAt,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return activities, nil
}

func (r *Repository) WorkflowActionHistory(
	ctx context.Context,
	userID string,
) ([]model.WorkflowAction, error) {

	rows, err := r.db.QueryContext(ctx, `
		SELECT
			w.id,
			w.code,
			wa.action,
			wa.created_at
		FROM workflow_actions wa
		JOIN workflows w ON w.id = wa.workflow_id
		WHERE wa.user_id = $1
		ORDER BY wa.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	actions := make([]model.WorkflowAction, 0)

	for rows.Next() {
		var a model.WorkflowAction

		if err := rows.Scan(
			&a.WorkflowID,
			&a.WorkflowCode,
			&a.Action,
			&a.CreatedAt,
		); err != nil {
			return nil, err
		}

		actions = append(actions, a)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return actions, nil
}

func (r *Repository) CountTodayUserActivity(
	ctx context.Context,
	userID string,
	target string,
) (int, error) {

	var count int

	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM user_activities
		WHERE
			user_id = $1
			AND target = $2
			AND created_at::date = CURRENT_DATE
	`,
		userID,
		target,
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}
