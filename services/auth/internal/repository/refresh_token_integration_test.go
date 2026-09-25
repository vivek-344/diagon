package repository

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func newTestRedisClient(t *testing.T) *redis.Client {
	t.Helper()

	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   15,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("failed to connect to test redis: %v", err)
	}

	return client
}

func TestRefreshTokenRepository_StoreGetDelete(t *testing.T) {
	client := newTestRedisClient(t)
	defer client.Close()

	ctx := context.Background()
	repo := NewRefreshTokenRepository(client)

	jti := "test-jti"
	userID := "user-123"
	ttl := 5 * time.Minute

	t.Cleanup(func() {
		_ = client.Del(ctx, refreshTokenKey(jti)).Err()
	})

	if err := repo.Store(ctx, jti, userID, ttl); err != nil {
		t.Fatalf("Store() error = %v", err)
	}

	got, err := repo.Get(ctx, jti)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if got != userID {
		t.Fatalf("Get() = %q, want %q", got, userID)
	}

	remainingTTL, err := client.TTL(ctx, refreshTokenKey(jti)).Result()
	if err != nil {
		t.Fatalf("TTL() error = %v", err)
	}

	if remainingTTL <= 0 {
		t.Fatalf("TTL() = %v, want positive TTL", remainingTTL)
	}

	if err := repo.Delete(ctx, jti); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	_, err = repo.Get(ctx, jti)
	if err != ErrRefreshTokenNotFound {
		t.Fatalf(
			"Get() after Delete() error = %v, want %v",
			err,
			ErrRefreshTokenNotFound,
		)
	}
}

func TestRefreshTokenRepository_GetNotFound(t *testing.T) {
	client := newTestRedisClient(t)
	defer client.Close()

	ctx := context.Background()
	repo := NewRefreshTokenRepository(client)

	_, err := repo.Get(ctx, "non-existent-jti")

	if err != ErrRefreshTokenNotFound {
		t.Fatalf(
			"Get() error = %v, want %v",
			err,
			ErrRefreshTokenNotFound,
		)
	}
}

func TestRefreshTokenRepository_Rotate(t *testing.T) {
	client := newTestRedisClient(t)
	defer client.Close()

	ctx := context.Background()
	repo := NewRefreshTokenRepository(client)

	oldJTI := "test-old-jti"
	newJTI := "test-new-jti"
	userID := "user-123"
	ttl := 5 * time.Minute

	t.Cleanup(func() {
		_ = client.Del(
			ctx,
			refreshTokenKey(oldJTI),
			refreshTokenKey(newJTI),
		).Err()
	})

	if err := repo.Store(ctx, oldJTI, userID, ttl); err != nil {
		t.Fatalf("Store() error = %v", err)
	}

	if err := repo.Rotate(
		ctx,
		oldJTI,
		newJTI,
		userID,
		ttl,
	); err != nil {
		t.Fatalf("Rotate() error = %v", err)
	}

	_, err := repo.Get(ctx, oldJTI)
	if err != ErrRefreshTokenNotFound {
		t.Fatalf(
			"Get(oldJTI) error = %v, want %v",
			err,
			ErrRefreshTokenNotFound,
		)
	}

	got, err := repo.Get(ctx, newJTI)
	if err != nil {
		t.Fatalf("Get(newJTI) error = %v", err)
	}

	if got != userID {
		t.Fatalf(
			"Get(newJTI) = %q, want %q",
			got,
			userID,
		)
	}
}

func TestRefreshTokenRepository_RotateNotFound(t *testing.T) {
	client := newTestRedisClient(t)
	defer client.Close()

	ctx := context.Background()
	repo := NewRefreshTokenRepository(client)

	err := repo.Rotate(
		ctx,
		"missing-old-jti",
		"new-jti",
		"user-123",
		5*time.Minute,
	)

	if err != ErrRefreshTokenNotFound {
		t.Fatalf(
			"Rotate() error = %v, want %v",
			err,
			ErrRefreshTokenNotFound,
		)
	}
}

func TestRefreshTokenRepository_RotateUserMismatch(t *testing.T) {
	client := newTestRedisClient(t)
	defer client.Close()

	ctx := context.Background()
	repo := NewRefreshTokenRepository(client)

	oldJTI := "test-mismatch-old-jti"
	newJTI := "test-mismatch-new-jti"

	t.Cleanup(func() {
		_ = client.Del(
			ctx,
			refreshTokenKey(oldJTI),
			refreshTokenKey(newJTI),
		).Err()
	})

	if err := repo.Store(
		ctx,
		oldJTI,
		"user-123",
		5*time.Minute,
	); err != nil {
		t.Fatalf("Store() error = %v", err)
	}

	err := repo.Rotate(
		ctx,
		oldJTI,
		newJTI,
		"user-456",
		5*time.Minute,
	)

	if err != ErrRefreshTokenUserMismatch {
		t.Fatalf(
			"Rotate() error = %v, want %v",
			err,
			ErrRefreshTokenUserMismatch,
		)
	}

	got, err := repo.Get(ctx, oldJTI)
	if err != nil {
		t.Fatalf("Get(oldJTI) error = %v", err)
	}

	if got != "user-123" {
		t.Fatalf(
			"Get(oldJTI) = %q, want %q",
			got,
			"user-123",
		)
	}
}
