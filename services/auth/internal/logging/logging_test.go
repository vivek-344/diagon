package logging

import (
	"context"
	"log/slog"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name  string
		level string
		want  slog.Level
	}{
		{"debug", "debug", slog.LevelDebug},
		{"info", "info", slog.LevelInfo},
		{"warn", "warn", slog.LevelWarn},
		{"error", "error", slog.LevelError},
		{"case insensitive", "DEBUG", slog.LevelDebug},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := New(tt.level)
			if err != nil {
				t.Fatal(err)
			}

			if !logger.Enabled(context.Background(), tt.want) {
				t.Fatalf("expected %s to be enabled", tt.level)
			}

			if _, ok := logger.Handler().(*slog.JSONHandler); !ok {
				t.Fatal("expected JSON handler")
			}
		})
	}
}

func TestNewRejectsInvalidLevel(t *testing.T) {
	if _, err := New("verbose"); err == nil {
		t.Fatal("expected invalid log level error")
	}
}
