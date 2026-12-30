package repository

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func newUnavailableRedisClient() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:         "127.0.0.1:1",
		MaxRetries:   -1,
		DialTimeout:  100 * time.Millisecond,
		ReadTimeout:  100 * time.Millisecond,
		WriteTimeout: 100 * time.Millisecond,
	})
}

func TestRefreshTokenRepository_RedisErrors(t *testing.T) {
	ctx := context.Background()

	t.Run("store error", func(t *testing.T) {
		client := newUnavailableRedisClient()
		defer client.Close()

		repo := NewRefreshTokenRepository(client)

		err := repo.Store(ctx, "jti-1", "user-1", time.Hour)

		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "store refresh token") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("get error", func(t *testing.T) {
		client := newUnavailableRedisClient()
		defer client.Close()

		repo := NewRefreshTokenRepository(client)

		_, err := repo.Get(ctx, "jti-1")

		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "get refresh token") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("delete error", func(t *testing.T) {
		client := newUnavailableRedisClient()
		defer client.Close()

		repo := NewRefreshTokenRepository(client)

		err := repo.Delete(ctx, "jti-1")

		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "delete refresh token") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("rotate error", func(t *testing.T) {
		client := newUnavailableRedisClient()
		defer client.Close()

		repo := NewRefreshTokenRepository(client)

		err := repo.Rotate(
			ctx,
			"old-jti",
			"new-jti",
			"user-1",
			time.Hour,
		)

		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "rotate refresh token") {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
