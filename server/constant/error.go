package constant

import "errors"

var ErrAlreadyDone = errors.New("activity already marked as done")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrUnauthorized = errors.New("unauthorized")
var ErrForbidden = errors.New("forbidden")
var ErrNotFound = errors.New("not found")
var ErrInternal = errors.New("internal server error")
var ErrBadRequest = errors.New("bad request")

var ErrEmailAlreadyUsed = errors.New("email already registered")
