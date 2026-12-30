package database

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/vivek-344/diagon/services/auth/internal/config"
)

func TestNewRedis(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		server := miniredis.RunT(t)

		client, err := NewRedis(config.RedisConfig{
			Address: server.Addr(),
			DB:      0,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		defer client.Close()

		if err := client.Ping(t.Context()).Err(); err != nil {
			t.Fatalf("redis ping failed: %v", err)
		}
	})

	t.Run("connection failure", func(t *testing.T) {
		client, err := NewRedis(config.RedisConfig{
			Address: "127.0.0.1:1",
		})

		if err == nil {
			t.Fatal("expected connection error")
		}
		if client != nil {
			t.Fatal("expected nil client")
		}
	})
}
