package repository

import "errors"

var (
	ErrUserNotFound             = errors.New("user not found")
	ErrUserAlreadyExists        = errors.New("user already exists")
	ErrRefreshTokenNotFound     = errors.New("refresh token not found")
	ErrRefreshTokenUserMismatch = errors.New("refresh token user mismatch")
	ErrRefreshTokenReused       = errors.New("refresh token reused")
)
