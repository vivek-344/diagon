package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func clearConfigEnvironment(t *testing.T) {
	t.Helper()

	keys := []string{
		"CONFIG_FILE",
		"APP_NAME",
		"APP_ENV",
		"APP_VERSION",
		"LOG_LEVEL",
		"GRPC_PORT",
		"METRICS_PORT",
		"SHUTDOWN_TIMEOUT",
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_SEARCH_PATH",
		"DB_SSLMODE",
		"JWT_SECRET",
		"JWT_ACCESS_DURATION",
		"JWT_REFRESH_DURATION",
		"REDIS_ADDRESS",
		"REDIS_PASSWORD",
		"REDIS_DB",
		"OTEL_ENABLED",
		"OTEL_EXPORTER_OTLP_ENDPOINT",
		"OTEL_SERVICE_NAME",
	}

	for _, key := range keys {
		t.Setenv(key, "")
	}
}

func setRequiredConfigEnvironment(t *testing.T) {
	t.Helper()

	values := map[string]string{
		"APP_NAME":       "auth-service",
		"DB_HOST":        "localhost",
		"DB_USER":        "postgres",
		"DB_PASSWORD":    "password",
		"DB_NAME":        "diagon",
		"DB_SEARCH_PATH": "auth",
		"JWT_SECRET":     "12345678901234567890123456789012",
	}

	for key, value := range values {
		t.Setenv(key, value)
	}
}

func TestLoad_Defaults(t *testing.T) {
	clearConfigEnvironment(t)
	setRequiredConfigEnvironment(t)

	t.Chdir(t.TempDir())

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}

	if cfg.App.Name != "auth-service" {
		t.Errorf("unexpected app name: %q", cfg.App.Name)
	}

	if cfg.App.Env != EnvDevelopment {
		t.Errorf("expected development environment, got %q", cfg.App.Env)
	}

	if cfg.App.Version != "dev" {
		t.Errorf("expected version dev, got %q", cfg.App.Version)
	}

	if cfg.App.GRPCPort != DefaultGRPCPort {
		t.Errorf("unexpected gRPC port: %d", cfg.App.GRPCPort)
	}

	if cfg.App.MetricsPort != DefaultMetricsPort {
		t.Errorf("unexpected metrics port: %d", cfg.App.MetricsPort)
	}

	if cfg.App.LogLevel != "info" {
		t.Errorf("unexpected log level: %q", cfg.App.LogLevel)
	}

	if cfg.App.ShutdownTimeout != 10*time.Second {
		t.Errorf("unexpected shutdown timeout: %v", cfg.App.ShutdownTimeout)
	}

	if cfg.DB.Port != DefaultDBPort {
		t.Errorf("unexpected DB port: %d", cfg.DB.Port)
	}

	if cfg.DB.SSLMode != SSLDisable {
		t.Errorf("unexpected SSL mode: %q", cfg.DB.SSLMode)
	}

	if cfg.JWT.AccessDuration != 15*time.Minute {
		t.Errorf("unexpected access duration: %v", cfg.JWT.AccessDuration)
	}

	if cfg.JWT.RefreshDuration != 168*time.Hour {
		t.Errorf("unexpected refresh duration: %v", cfg.JWT.RefreshDuration)
	}

	if cfg.Redis.Address != "localhost:6379" {
		t.Errorf("unexpected Redis address: %q", cfg.Redis.Address)
	}

	if cfg.Redis.DB != 0 {
		t.Errorf("unexpected Redis DB: %d", cfg.Redis.DB)
	}

	if cfg.Telemetry.Enabled {
		t.Error("expected telemetry to be disabled by default")
	}

	if cfg.Telemetry.Endpoint != "localhost:4317" {
		t.Errorf("unexpected telemetry endpoint: %q", cfg.Telemetry.Endpoint)
	}

	if cfg.Telemetry.Service != "diagon-auth" {
		t.Errorf("unexpected telemetry service: %q", cfg.Telemetry.Service)
	}
}

func TestLoad_LogLevelEnvironment(t *testing.T) {
	clearConfigEnvironment(t)
	setRequiredConfigEnvironment(t)

	t.Chdir(t.TempDir())

	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}

	if cfg.App.LogLevel != "debug" {
		t.Errorf("expected debug log level, got %q", cfg.App.LogLevel)
	}
}

func TestLoad_UnsupportedLogLevel(t *testing.T) {
	clearConfigEnvironment(t)
	setRequiredConfigEnvironment(t)

	t.Chdir(t.TempDir())

	t.Setenv("LOG_LEVEL", "verbose")

	_, err := Load()
	if err == nil {
		t.Fatal("expected unsupported log level error")
	}

	if !strings.Contains(err.Error(), "invalid LOG_LEVEL") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestLoad_ReadsConfigFile(t *testing.T) {
	clearConfigEnvironment(t)

	configContent := `
			APP_NAME=auth-service
			APP_ENV=staging
			APP_VERSION=1.0.0
			GRPC_PORT=50052
			METRICS_PORT=9091
			LOG_LEVEL=warn
			SHUTDOWN_TIMEOUT=20s

			DB_HOST=postgres
			DB_PORT=5433
			DB_USER=diagon
			DB_PASSWORD=secret
			DB_NAME=diagon
			DB_SEARCH_PATH=auth
			DB_SSLMODE=require

			JWT_SECRET=12345678901234567890123456789012
			JWT_ACCESS_DURATION=20m
			JWT_REFRESH_DURATION=72h

			REDIS_ADDRESS=redis:6379
			REDIS_PASSWORD=redis-secret
			REDIS_DB=2

			OTEL_ENABLED=true
			OTEL_EXPORTER_OTLP_ENDPOINT=jaeger:4317
			OTEL_SERVICE_NAME=diagon-auth-test
		`

	configPath := filepath.Join(t.TempDir(), ".env")

	if err := os.WriteFile(
		configPath,
		[]byte(configContent),
		0600,
	); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	t.Setenv("CONFIG_FILE", configPath)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}

	if cfg.App.Env != EnvStaging {
		t.Errorf("expected staging environment, got %q", cfg.App.Env)
	}

	if cfg.App.Version != "1.0.0" {
		t.Errorf("unexpected app version: %q", cfg.App.Version)
	}

	if cfg.App.GRPCPort != 50052 {
		t.Errorf("unexpected gRPC port: %d", cfg.App.GRPCPort)
	}

	if cfg.App.LogLevel != "warn" {
		t.Errorf("expected warn log level, got %q", cfg.App.LogLevel)
	}

	if cfg.DB.Host != "postgres" {
		t.Errorf("unexpected DB host: %q", cfg.DB.Host)
	}

	if cfg.DB.Port != 5433 {
		t.Errorf("unexpected DB port: %d", cfg.DB.Port)
	}

	if cfg.DB.SSLMode != SSLRequire {
		t.Errorf("unexpected SSL mode: %q", cfg.DB.SSLMode)
	}

	if cfg.JWT.AccessDuration != 20*time.Minute {
		t.Errorf("unexpected access duration: %v", cfg.JWT.AccessDuration)
	}

	if cfg.JWT.RefreshDuration != 72*time.Hour {
		t.Errorf("unexpected refresh duration: %v", cfg.JWT.RefreshDuration)
	}

	if cfg.Redis.Address != "redis:6379" {
		t.Errorf("unexpected Redis address: %q", cfg.Redis.Address)
	}

	if cfg.Redis.Password != "redis-secret" {
		t.Errorf("unexpected Redis password")
	}

	if cfg.Redis.DB != 2 {
		t.Errorf("unexpected Redis DB: %d", cfg.Redis.DB)
	}

	if !cfg.Telemetry.Enabled {
		t.Error("expected telemetry to be enabled")
	}

	if cfg.Telemetry.Endpoint != "jaeger:4317" {
		t.Errorf("unexpected telemetry endpoint: %q", cfg.Telemetry.Endpoint)
	}

	if cfg.Telemetry.Service != "diagon-auth-test" {
		t.Errorf("unexpected telemetry service: %q", cfg.Telemetry.Service)
	}
}

func TestLoad_EnvironmentOverridesConfigFile(t *testing.T) {
	clearConfigEnvironment(t)

	configPath := filepath.Join(t.TempDir(), ".env")

	content := `
			APP_NAME=file-auth
			APP_ENV=development
			DB_HOST=localhost
			DB_USER=postgres
			DB_PASSWORD=password
			DB_NAME=diagon
			DB_SEARCH_PATH=auth
			JWT_SECRET=12345678901234567890123456789012
		`

	if err := os.WriteFile(
		configPath,
		[]byte(content),
		0600,
	); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	t.Setenv("CONFIG_FILE", configPath)
	t.Setenv("APP_NAME", "environment-auth")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}

	if cfg.App.Name != "environment-auth" {
		t.Errorf(
			"expected environment value to override file, got %q",
			cfg.App.Name,
		)
	}
}

func TestLoad_InvalidConfigFile(t *testing.T) {
	clearConfigEnvironment(t)

	configPath := filepath.Join(t.TempDir(), ".env")

	if err := os.WriteFile(
		configPath,
		[]byte("this is not valid env syntax\n"),
		0600,
	); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	t.Setenv("CONFIG_FILE", configPath)

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for invalid config file")
	}

	if !strings.Contains(err.Error(), "bootstrap: read config") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestLoad_InvalidConfiguration(t *testing.T) {
	clearConfigEnvironment(t)
	setRequiredConfigEnvironment(t)

	t.Setenv(
		"CONFIG_FILE",
		filepath.Join(t.TempDir(), "missing.env"),
	)

	t.Setenv("GRPC_PORT", "invalid")

	_, err := Load()
	if err == nil {
		t.Fatal("expected validation or unmarshal error")
	}
}

func TestLoad_ExplicitConfigFileMissing(t *testing.T) {
	clearConfigEnvironment(t)
	t.Setenv(
		"CONFIG_FILE",
		filepath.Join(t.TempDir(), "missing.env"),
	)

	_, err := Load()
	if err == nil {
		t.Fatal("expected missing explicit config file error")
	}
	if !strings.Contains(err.Error(), "bootstrap: read config") {
		t.Fatalf("unexpected error: %v", err)
	}
}
