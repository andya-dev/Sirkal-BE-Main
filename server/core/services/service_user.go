package services

import (
	"context"
	"errors"
	"main/server/core/model"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

func (s *Service) LoadUserContext(
	ctx context.Context,
	userID string,
) (*model.UserScope, error) {

	var (
		knowledge model.UserKnowledge
		activity  []model.UserActivity
		history   []model.WorkflowAction
	)

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		var err error
		knowledge, err = s.repository.GetUserKnowledge(ctx, userID)
		return err
	})

	g.Go(func() error {
		var err error
		activity, err = s.repository.GetUserActivity(ctx, userID)
		return err
	})

	g.Go(func() error {
		var err error
		history, err = s.repository.WorkflowActionHistory(ctx, userID)
		return err
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return &model.UserScope{
		Knowledge:       knowledge,
		Activity:        activity,
		WorkflowHistory: history,
	}, nil
}

func (s *Service) Me(tokenStr string) (*model.UserContext, error) {
	if tokenStr == "" {
		return nil, errors.New("missing token")
	}

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	userID, err := uuid.Parse(claims["sub"].(string))
	if err != nil {
		return nil, errors.New("invalid user ID format")
	}

	user := &model.UserContext{
		UserID: userID,
		Email:  claims["email"].(string),
		Role:   claims["role"].(string),
	}

	return user, nil
}

func (s *Service) DoSomething(ctx context.Context) error {
	tx, err := s.repository.BeginTx(ctx)
	if err != nil {
		return err
	}

	defer tx.Rollback()

	if err := s.repository.GetUser(tx, 1); err != nil {
		return err
	}

	if err := s.repository.UpdateUser(tx, 1); err != nil {
		return err
	}

	if err := s.repository.UpdateUser(tx, 2); err != nil {
		return err
	}

	if err := s.repository.InsertLog(tx); err != nil {
		return err
	}

	return tx.Commit()
}
