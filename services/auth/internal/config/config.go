package config

import "time"

type SSLMode string

const (
	SSLDisable    SSLMode = "disable"
	SSLRequire    SSLMode = "require"
	SSLVerifyCA   SSLMode = "verify-ca"
	SSLVerifyFull SSLMode = "verify-full"
)

type Environment string

const (
	EnvDevelopment Environment = "development"
	EnvStaging     Environment = "staging"
	EnvProduction  Environment = "production"
)

type Config struct {
	App       AppConfig       `mapstructure:",squash"`
	DB        DBConfig        `mapstructure:",squash"`
	JWT       JWTConfig       `mapstructure:",squash"`
	Redis     RedisConfig     `mapstructure:",squash"`
	Telemetry TelemetryConfig `mapstructure:",squash"`
}

type AppConfig struct {
	Name            string        `mapstructure:"APP_NAME"`
	Env             Environment   `mapstructure:"APP_ENV"`
	Version         string        `mapstructure:"APP_VERSION"`
	GRPCPort        int           `mapstructure:"GRPC_PORT"`
	MetricsPort     int           `mapstructure:"METRICS_PORT"`
	LogLevel        string        `mapstructure:"LOG_LEVEL"`
	ShutdownTimeout time.Duration `mapstructure:"SHUTDOWN_TIMEOUT"`
	GRPCTLSCertFile string        `mapstructure:"GRPC_TLS_CERT_FILE"`
	GRPCTLSKeyFile  string        `mapstructure:"GRPC_TLS_KEY_FILE"`
}

type DBConfig struct {
	Host       string  `mapstructure:"DB_HOST"`
	Port       int     `mapstructure:"DB_PORT"`
	User       string  `mapstructure:"DB_USER"`
	Password   string  `mapstructure:"DB_PASSWORD"`
	Name       string  `mapstructure:"DB_NAME"`
	SearchPath string  `mapstructure:"DB_SEARCH_PATH"`
	SSLMode    SSLMode `mapstructure:"DB_SSLMODE"`
}

type JWTConfig struct {
	SigningKey      string        `mapstructure:"JWT_SECRET"`
	AccessDuration  time.Duration `mapstructure:"JWT_ACCESS_DURATION"`
	RefreshDuration time.Duration `mapstructure:"JWT_REFRESH_DURATION"`
}

type RedisConfig struct {
	Address  string `mapstructure:"REDIS_ADDRESS"`
	Password string `mapstructure:"REDIS_PASSWORD"`
	DB       int    `mapstructure:"REDIS_DB"`
}

type TelemetryConfig struct {
	Enabled  bool   `mapstructure:"OTEL_ENABLED"`
	Endpoint string `mapstructure:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	Service  string `mapstructure:"OTEL_SERVICE_NAME"`
}
