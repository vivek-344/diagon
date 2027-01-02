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

// A family is the chain of refresh tokens issued from one login.
func refreshFamilyKey(jti string) string {
	return "refresh_family:" + jti
}

func refreshCurrentKey(familyID string) string {
	return "refresh_current:" + familyID
}

func (r *RefreshTokenRepository) Store(
	ctx context.Context,
	jti string,
	userID string,
	ttl time.Duration,
) error {
	pipe := r.client.TxPipeline()
	pipe.Set(ctx, refreshTokenKey(jti), userID, ttl)
	pipe.Set(ctx, refreshFamilyKey(jti), jti, ttl)
	pipe.Set(ctx, refreshCurrentKey(jti), jti, ttl)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("repository: store refresh token: %w", err)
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
	// The family's current key is derived inside the script, which is fine on
	// a single Redis instance but not on Redis Cluster.
	const script = `
local oldKey = KEYS[1]
local newKey = KEYS[2]
local oldFamilyKey = KEYS[3]
local newFamilyKey = KEYS[4]
local expectedUserID = ARGV[1]
local ttl = tonumber(ARGV[2])
local oldJTI = ARGV[3]
local newJTI = ARGV[4]

local storedUserID = redis.call("GET", oldKey)
local family = redis.call("GET", oldFamilyKey)

if not storedUserID then
	if not family then
		return 0
	end

	-- A rotated token was presented again: revoke its live successor.
	local currentKey = "refresh_current:" .. family
	local current = redis.call("GET", currentKey)

	if not current then
		return 0
	end

	redis.call("DEL", "refresh:" .. current, currentKey)

	return -2
end

if storedUserID ~= expectedUserID then
	return -1
end

family = family or oldJTI

redis.call("DEL", oldKey)
redis.call("SET", newKey, expectedUserID, "EX", ttl)
redis.call("SET", oldFamilyKey, family, "EX", ttl)
redis.call("SET", newFamilyKey, family, "EX", ttl)
redis.call("SET", "refresh_current:" .. family, newJTI, "EX", ttl)

return 1
`

	result, err := r.client.Eval(
		ctx,
		script,
		[]string{
			refreshTokenKey(oldJTI),
			refreshTokenKey(newJTI),
			refreshFamilyKey(oldJTI),
			refreshFamilyKey(newJTI),
		},
		userID,
		int64(ttl.Seconds()),
		oldJTI,
		newJTI,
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

	case int64(-2):
		return ErrRefreshTokenReused

	default:
		return fmt.Errorf(
			"repository: unexpected rotate result: %v",
			result,
		)
	}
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

// RevokeFamily invalidates the currently active refresh token for the family
// containing jti. The token's signed subject is checked by the service before
// this method is called. The operation is atomic with Rotate, so a concurrent
// refresh either completes before revocation (and its successor is revoked)
// or observes the revoked family and fails.
func (r *RefreshTokenRepository) RevokeFamily(
	ctx context.Context,
	jti string,
	userID string,
) error {
	const script = `
local family = redis.call("GET", KEYS[1])
if not family then
	return 0
end

local currentKey = "refresh_current:" .. family
local currentJTI = redis.call("GET", currentKey)
if not currentJTI then
	-- Already revoked. Keep the family marker until its TTL expires so
	-- repeated logout requests remain idempotent and old tokens cannot revive.
	return 1
end

local currentTokenKey = "refresh:" .. currentJTI
local currentUserID = redis.call("GET", currentTokenKey)
if currentUserID and currentUserID ~= ARGV[1] then
	return -1
end

redis.call("DEL", currentTokenKey, currentKey)
return 1
`

	result, err := r.client.Eval(
		ctx,
		script,
		[]string{refreshFamilyKey(jti)},
		userID,
	).Int()
	if err != nil {
		return fmt.Errorf("repository: revoke refresh token family: %w", err)
	}

	switch result {
	case 1:
		return nil
	case 0:
		return ErrRefreshTokenNotFound
	case -1:
		return ErrRefreshTokenUserMismatch
	default:
		return fmt.Errorf("repository: unexpected revoke result: %d", result)
	}
}
