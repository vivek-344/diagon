package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRefreshTokenRepository_RotateReuseRevokesFamily(t *testing.T) {
	client := newTestRedisClient(t)
	defer client.Close()

	ctx := context.Background()
	repo := NewRefreshTokenRepository(client)
	first, second, third := uuid.NewString(), uuid.NewString(), uuid.NewString()

	if err := repo.Store(ctx, first, "user-1", time.Minute); err != nil {
		t.Fatalf("Store() error = %v", err)
	}

	if err := repo.Rotate(ctx, first, second, "user-1", time.Minute); err != nil {
		t.Fatalf("Rotate() error = %v", err)
	}

	err := repo.Rotate(ctx, first, third, "user-1", time.Minute)
	if err != ErrRefreshTokenReused {
		t.Fatalf("Rotate() error = %v, want %v", err, ErrRefreshTokenReused)
	}

	if _, err := repo.Get(ctx, second); err != ErrRefreshTokenNotFound {
		t.Fatalf("Get() error = %v, want %v", err, ErrRefreshTokenNotFound)
	}
}
