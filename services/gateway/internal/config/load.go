package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/viper"
)

func Load() (*Config, error) {
	v := viper.New()

	configFile := os.Getenv("CONFIG_FILE")
	if configFile == "" {
		configFile = ".env"
	}

	v.SetConfigFile(configFile)
	v.SetConfigType("env")

	if err := v.ReadInConfig(); err != nil {
		var notFoundErr viper.ConfigFileNotFoundError
		if !errors.As(err, &notFoundErr) && !os.IsNotExist(err) {
			return nil, fmt.Errorf("config: read config: %w", err)
		}
	}

	setDefaults(v)

	if err := bindEnv(v); err != nil {
		return nil, err
	}

	cfg := &Config{
		App: AppConfig{
			Name:        v.GetString("APP_NAME"),
			Env:         v.GetString("APP_ENV"),
			Version:     v.GetString("APP_VERSION"),
			HTTPPort:    v.GetInt("HTTP_PORT"),
			MetricsPort: v.GetInt("METRICS_PORT"),
			LogLevel:    v.GetString("LOG_LEVEL"),
			TLSCertFile: v.GetString("HTTP_TLS_CERT_FILE"),
			TLSKeyFile:  v.GetString("HTTP_TLS_KEY_FILE"),
		},
		Auth: AuthConfig{
			GRPCAddress: v.GetString("AUTH_GRPC_ADDRESS"),
			TLSCAFile:   v.GetString("AUTH_TLS_CA_FILE"),
		},
		Telemetry: TelemetryConfig{
			Enabled:  v.GetBool("OTEL_ENABLED"),
			Endpoint: v.GetString("OTEL_EXPORTER_OTLP_ENDPOINT"),
			Service:  v.GetString("OTEL_SERVICE_NAME"),
		},
	}

	shutdownTimeout, err := time.ParseDuration(
		v.GetString("SHUTDOWN_TIMEOUT"),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"config: parse SHUTDOWN_TIMEOUT: %w",
			err,
		)
	}

	cfg.App.ShutdownTimeout = shutdownTimeout

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config: validate: %w", err)
	}

	return cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("APP_VERSION", "dev")
	v.SetDefault("HTTP_PORT", 8080)
	v.SetDefault("SHUTDOWN_TIMEOUT", "10s")
	v.SetDefault("AUTH_GRPC_ADDRESS", "localhost:50051")
	v.SetDefault("METRICS_PORT", 9092)
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("OTEL_ENABLED", false)
	v.SetDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317")
	v.SetDefault("OTEL_SERVICE_NAME", "diagon-gateway")
}

func bindEnv(v *viper.Viper) error {
	keys := []string{
		"APP_NAME",
		"APP_ENV",
		"APP_VERSION",
		"HTTP_PORT",
		"SHUTDOWN_TIMEOUT",
		"AUTH_GRPC_ADDRESS",
		"METRICS_PORT",
		"LOG_LEVEL",
		"OTEL_ENABLED",
		"OTEL_EXPORTER_OTLP_ENDPOINT",
		"OTEL_SERVICE_NAME",
		"AUTH_TLS_CA_FILE",
		"HTTP_TLS_CERT_FILE",
		"HTTP_TLS_KEY_FILE",
	}

	for _, key := range keys {
		if err := v.BindEnv(key); err != nil {
			return fmt.Errorf("config: bind %s: %w", key, err)
		}
	}

	return nil
}
