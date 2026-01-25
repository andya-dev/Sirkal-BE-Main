package services

import (
	"context"
)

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
