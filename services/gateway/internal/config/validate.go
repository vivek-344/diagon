package config

import (
	"fmt"
	"strings"
)

func (c Config) Validate() error {
	if err := c.App.validate(); err != nil {
		return err
	}

	if err := c.Auth.validate(); err != nil {
		return err
	}

	return nil
}

func (a AppConfig) validate() error {
	if strings.TrimSpace(a.Name) == "" {
		return fmt.Errorf("config: APP_NAME is required")
	}

	if !isValidPort(a.HTTPPort) {
		return fmt.Errorf(
			"config: invalid HTTP_PORT: %d",
			a.HTTPPort,
		)
	}

	if a.ShutdownTimeout <= 0 {
		return fmt.Errorf(
			"config: invalid SHUTDOWN_TIMEOUT: %v",
			a.ShutdownTimeout,
		)
	}

	if !isValidPort(a.MetricsPort) {
		return fmt.Errorf(
			"config: invalid METRICS_PORT: %d",
			a.MetricsPort,
		)
	}

	switch strings.ToLower(a.LogLevel) {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf(
			"config: invalid LOG_LEVEL: %q",
			a.LogLevel,
		)
	}

	if (a.TLSCertFile == "") != (a.TLSKeyFile == "") {
		return fmt.Errorf(
			"config: HTTP_TLS_CERT_FILE and HTTP_TLS_KEY_FILE must be set together",
		)
	}

	return nil
}

func (a AuthConfig) validate() error {
	if strings.TrimSpace(a.GRPCAddress) == "" {
		return fmt.Errorf(
			"config: AUTH_GRPC_ADDRESS is required",
		)
	}

	return nil
}

func isValidPort(port int) bool {
	return port >= 1 && port <= 65535
}
