package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/viper"
)

const (
	DefaultGRPCPort    = 50051
	DefaultMetricsPort = 9090
	DefaultDBPort      = 5432
)

func Load() (*Config, error) {
	v := viper.New()

	configFile := os.Getenv("CONFIG_FILE")
	optionalConfigFile := configFile == ""

	if optionalConfigFile {
		configFile = ".env"
	}

	v.SetConfigFile(configFile)
	v.SetConfigType("env")

	if err := v.ReadInConfig(); err != nil {
		// The default .env file is optional.
		// Explicitly configured files must exist.
		if !optionalConfigFile || !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf(
				"bootstrap: read config: %w",
				err,
			)
		}
	}

	setDefaults(v)

	if err := bindEnv(v); err != nil {
		return nil, err
	}

	var cfg Config

	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf(
			"bootstrap: unmarshal config: %w",
			err,
		)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf(
			"bootstrap: validate config: %w",
			err,
		)
	}

	return &cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("APP_ENV", EnvDevelopment)
	v.SetDefault("APP_VERSION", "dev")
	v.SetDefault("GRPC_PORT", DefaultGRPCPort)
	v.SetDefault("METRICS_PORT", DefaultMetricsPort)
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("SHUTDOWN_TIMEOUT", "10s")

	v.SetDefault("DB_PORT", DefaultDBPort)
	v.SetDefault("DB_SSLMODE", SSLDisable)

	v.SetDefault("JWT_ACCESS_DURATION", "15m")
	v.SetDefault("JWT_REFRESH_DURATION", "168h")

	v.SetDefault("REDIS_ADDRESS", "localhost:6379")
	v.SetDefault("REDIS_DB", 0)

	v.SetDefault("OTEL_ENABLED", false)
	v.SetDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317")
	v.SetDefault("OTEL_SERVICE_NAME", "diagon-auth")
}

func bindEnv(v *viper.Viper) error {
	keys := []string{
		"APP_NAME",
		"APP_ENV",
		"APP_VERSION",
		"GRPC_PORT",
		"METRICS_PORT",
		"LOG_LEVEL",
		"SHUTDOWN_TIMEOUT",
		"GRPC_TLS_CERT_FILE",
		"GRPC_TLS_KEY_FILE",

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
		if err := v.BindEnv(key); err != nil {
			return fmt.Errorf("bootstrap: bind env %s: %w", key, err)
		}
	}

	return nil
}
