package services

import (
	"context"
	"main/server/constant"
	"main/server/core/model"
	"main/server/helpers"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (model.TokenPair, model.UserContext, error) {

	user, err := s.repository.GetUserByEmail(ctx, email)
	if err != nil {
		return model.TokenPair{}, model.UserContext{}, constant.ErrInvalidCredentials
	}

	if !helpers.Match(password, user.PasswordHash) {
		return model.TokenPair{}, model.UserContext{}, constant.ErrInvalidCredentials
	}

	userCtx := model.UserContext{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
	}

	accessClaims := jwt.MapClaims{
		"sub":   userCtx.UserID,
		"email": userCtx.Email,
		"role":  userCtx.Role,
		"exp":   time.Now().Add(15 * time.Minute).Unix(),
		"iat":   time.Now().Unix(),
		"type":  "access",
	}

	refreshClaims := jwt.MapClaims{
		"sub":  userCtx.UserID,
		"exp":  time.Now().Add(30 * 24 * time.Hour).Unix(),
		"iat":  time.Now().Unix(),
		"type": "refresh",
	}

	accessToken, err := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		accessClaims,
	).SignedString(s.jwtSecret)
	if err != nil {
		return model.TokenPair{}, model.UserContext{}, err
	}

	refreshToken, err := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		refreshClaims,
	).SignedString(s.jwtSecret)
	if err != nil {
		return model.TokenPair{}, model.UserContext{}, err
	}

	return model.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, userCtx, nil
}

func (s *Service) Register(
	ctx context.Context,
	email string,
	password string,
	fullName string,
) (string, model.UserContext, error) {

	// hash password
	hash, err := helpers.Hash(password)
	if err != nil {
		return "", model.UserContext{}, err
	}

	user, err := s.repository.InsertUser(ctx, model.UserCreate{
		Email:        email,
		PasswordHash: hash,
		FullName:     fullName,
	})
	if err != nil {
		return "", model.UserContext{}, err
	}

	userCtx := model.UserContext{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
	}

	claims := jwt.MapClaims{
		"sub":   userCtx.UserID,
		"email": userCtx.Email,
		"role":  userCtx.Role,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", model.UserContext{}, err
	}

	return signed, userCtx, nil
}

func (s *Service) RefreshToken(
	ctx context.Context,
	refreshToken string,
) (string, error) {

	parsed, err := jwt.Parse(refreshToken, func(t *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})
	if err != nil || !parsed.Valid {
		return "", constant.ErrInvalidCredentials
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || claims["type"] != "refresh" {
		return "", constant.ErrInvalidCredentials
	}

	userID := claims["sub"]

	accessClaims := jwt.MapClaims{
		"sub":  userID,
		"exp":  time.Now().Add(15 * time.Minute).Unix(),
		"iat":  time.Now().Unix(),
		"type": "access",
	}

	return jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		accessClaims,
	).SignedString(s.jwtSecret)
}
