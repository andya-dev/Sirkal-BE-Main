package interfaces

import (
	"context"
	"main/server/core/model"
)

type Service interface {
	Health(ctx context.Context) string
	Login(
		ctx context.Context,
		email string,
		password string,
	) (model.TokenPair, model.UserContext, error)
	Register(
		ctx context.Context,
		email string,
		password string,
		fullName string,
	) (string, model.UserContext, error)
	RefreshToken(
		ctx context.Context,
		refreshToken string,
	) (string, error)
}
