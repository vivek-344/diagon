package repository

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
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

func TestRefreshTokenRepository_RevokeFamily(t *testing.T) {
	client := newTestRedisClient(t)
	defer client.Close()

	ctx := context.Background()
	repo := NewRefreshTokenRepository(client)
	first, second := uuid.NewString(), uuid.NewString()
	userID := "logout-user-" + uuid.NewString()

	if err := repo.Store(ctx, first, userID, time.Minute); err != nil {
		t.Fatalf("Store() error = %v", err)
	}
	if err := repo.Rotate(ctx, first, second, userID, time.Minute); err != nil {
		t.Fatalf("Rotate() error = %v", err)
	}

	if err := repo.RevokeFamily(ctx, first, userID); err != nil {
		t.Fatalf("RevokeFamily() error = %v", err)
	}
	if _, err := repo.Get(ctx, second); err != ErrRefreshTokenNotFound {
		t.Fatalf("Get(successor) error = %v, want %v", err, ErrRefreshTokenNotFound)
	}

	// Repeated logout is safe while the family marker remains within its TTL.
	if err := repo.RevokeFamily(ctx, first, userID); err != nil {
		t.Fatalf("repeated RevokeFamily() error = %v", err)
	}

	// A revoked family cannot be advanced by replaying an older token.
	if err := repo.Rotate(ctx, second, uuid.NewString(), userID, time.Minute); err != ErrRefreshTokenNotFound {
		t.Fatalf("Rotate() after logout error = %v, want %v", err, ErrRefreshTokenNotFound)
	}
}

func TestRefreshTokenRepository_RevokeFamilyRejectsDifferentUser(t *testing.T) {
	client := newTestRedisClient(t)
	defer client.Close()

	ctx := context.Background()
	repo := NewRefreshTokenRepository(client)
	jti := uuid.NewString()
	userID := "logout-owner-" + uuid.NewString()

	if err := repo.Store(ctx, jti, userID, time.Minute); err != nil {
		t.Fatalf("Store() error = %v", err)
	}
	if err := repo.RevokeFamily(ctx, jti, "different-user"); err != ErrRefreshTokenUserMismatch {
		t.Fatalf("RevokeFamily() error = %v, want %v", err, ErrRefreshTokenUserMismatch)
	}
	if _, err := repo.Get(ctx, jti); err != nil {
		t.Fatalf("active token was revoked after mismatch: %v", err)
	}
}

func TestRefreshTokenRepository_LogoutIsAtomicWithRotation(t *testing.T) {
	client := newTestRedisClient(t)
	defer client.Close()

	ctx := context.Background()
	repo := NewRefreshTokenRepository(client)
	first, second := uuid.NewString(), uuid.NewString()
	userID := "logout-race-user-" + uuid.NewString()

	if err := repo.Store(ctx, first, userID, time.Minute); err != nil {
		t.Fatalf("Store() error = %v", err)
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	var rotateErr, revokeErr error
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		rotateErr = repo.Rotate(ctx, first, second, userID, time.Minute)
	}()
	go func() {
		defer wg.Done()
		<-start
		revokeErr = repo.RevokeFamily(ctx, first, userID)
	}()
	close(start)
	wg.Wait()

	if revokeErr != nil {
		t.Fatalf("RevokeFamily() error = %v", revokeErr)
	}
	if rotateErr != nil && rotateErr != ErrRefreshTokenNotFound {
		t.Fatalf("Rotate() error = %v, want success or %v", rotateErr, ErrRefreshTokenNotFound)
	}
	if _, err := repo.Get(ctx, second); err != ErrRefreshTokenNotFound {
		t.Fatalf("successor token remains usable after concurrent logout: %v", err)
	}
	if _, err := client.Get(ctx, refreshCurrentKey(first)).Result(); err != redis.Nil {
		t.Fatalf("refresh family still has a current token after logout: %v", err)
	}
}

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
