package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RefreshTokenRepository struct {
	client *redis.Client
}

func NewRefreshTokenRepository(client *redis.Client) *RefreshTokenRepository {
	return &RefreshTokenRepository{
		client: client,
	}
}

func refreshTokenKey(jti string) string {
	return "refresh:" + jti
}

func (r *RefreshTokenRepository) Store(
	ctx context.Context,
	jti string,
	userID string,
	ttl time.Duration,
) error {
	if err := r.client.Set(
		ctx,
		refreshTokenKey(jti),
		userID,
		ttl,
	).Err(); err != nil {
		return fmt.Errorf("repository: store refresh token: %w", err)
	}

	return nil
}

func (r *RefreshTokenRepository) Get(
	ctx context.Context,
	jti string,
) (string, error) {
	userID, err := r.client.Get(
		ctx,
		refreshTokenKey(jti),
	).Result()

	if err != nil {
		if err == redis.Nil {
			return "", ErrRefreshTokenNotFound
		}

		return "", fmt.Errorf(
			"repository: get refresh token: %w",
			err,
		)
	}

	return userID, nil
}

func (r *RefreshTokenRepository) Delete(
	ctx context.Context,
	jti string,
) error {
	if err := r.client.Del(
		ctx,
		refreshTokenKey(jti),
	).Err(); err != nil {
		return fmt.Errorf(
			"repository: delete refresh token: %w",
			err,
		)
	}

	return nil
}

func (r *RefreshTokenRepository) Rotate(
	ctx context.Context,
	oldJTI string,
	newJTI string,
	userID string,
	ttl time.Duration,
) error {
	const script = `
local oldKey = KEYS[1]
local newKey = KEYS[2]
local expectedUserID = ARGV[1]
local ttl = tonumber(ARGV[2])

local storedUserID = redis.call("GET", oldKey)

if not storedUserID then
	return 0
end

if storedUserID ~= expectedUserID then
	return -1
end

redis.call("DEL", oldKey)
redis.call("SET", newKey, expectedUserID, "EX", ttl)

return 1
`

	result, err := r.client.Eval(
		ctx,
		script,
		[]string{
			refreshTokenKey(oldJTI),
			refreshTokenKey(newJTI),
		},
		userID,
		int64(ttl.Seconds()),
	).Result()

	if err != nil {
		return fmt.Errorf(
			"repository: rotate refresh token: %w",
			err,
		)
	}

	switch result {
	case int64(1):
		return nil

	case int64(0):
		return ErrRefreshTokenNotFound

	case int64(-1):
		return ErrRefreshTokenUserMismatch

	default:
		return fmt.Errorf(
			"repository: unexpected rotate result: %v",
			result,
		)
	}
}
