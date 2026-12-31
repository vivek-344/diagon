package config

import "time"

type Config struct {
	App       AppConfig
	Auth      AuthConfig
	Telemetry TelemetryConfig
}

type AppConfig struct {
	Name            string
	Env             string
	Version         string
	HTTPPort        int
	MetricsPort     int
	LogLevel        string
	ShutdownTimeout time.Duration
	TLSCertFile     string
	TLSKeyFile      string
}

type AuthConfig struct {
	GRPCAddress string
	TLSCAFile   string
}

type TelemetryConfig struct {
	Enabled  bool
	Endpoint string
	Service  string
}
