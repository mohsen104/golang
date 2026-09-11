// Package config provides typed, validated application configuration
// loaded from environment variables (and optional .env file) via Viper.
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Environment represents the runtime environment of the application.
type Environment string

// Environment values.
const (
	EnvDevelopment Environment = "development"
	EnvProduction  Environment = "production"
	EnvTest        Environment = "test"
)

// Config is the root typed configuration for the application.
type Config struct {
	App       AppConfig
	HTTP      HTTPConfig
	Postgres  PostgresConfig
	Redis     RedisConfig
	JWT       JWTConfig
	Auth      AuthConfig
	RateLimit RateLimitConfig
	CORS      CORSConfig
	Log       LogConfig
}

// AppConfig holds general application settings.
type AppConfig struct {
	Name        string
	Version     string
	Environment Environment
	APIVersion  string
	FrontendURL string
}

// AuthConfig holds authentication feature settings beyond JWT signing.
type AuthConfig struct {
	PasswordResetTokenTTL time.Duration
}

// HTTPConfig holds HTTP server settings.
type HTTPConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	RequestTimeout  time.Duration
	MaxBodyBytes    int64
	ShutdownTimeout time.Duration
}

// PostgresConfig holds PostgreSQL connection settings.
type PostgresConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	DBName          string
	SSLMode         string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

// DSN builds a PostgreSQL connection string from the configured values.
func (p PostgresConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		p.User, p.Password, p.Host, p.Port, p.DBName, p.SSLMode,
	)
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

// JWTConfig holds JWT authentication settings.
type JWTConfig struct {
	Secret          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	Issuer          string
}

// RateLimitConfig holds Redis-based rate limiting settings.
type RateLimitConfig struct {
	RequestsPerWindow int
	Window            time.Duration
}

// CORSConfig holds CORS settings.
type CORSConfig struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
}

// LogConfig holds structured logging settings.
type LogConfig struct {
	Level string
}

// Load reads configuration from environment variables (and .env if present)
// into a typed Config struct, applying defaults and failing fast if any
// required value is missing or invalid.
func Load() (*Config, error) {
	v := viper.New()

	v.SetConfigName(".env")
	v.SetConfigType("env")
	v.AddConfigPath(".")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	setDefaults(v)

	// .env is optional: environment variables alone must be sufficient
	// (e.g. in containers/CI where no .env file is present).
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("config: failed to read config file: %w", err)
		}
	}

	cfg := &Config{
		App: AppConfig{
			Name:        v.GetString("APP_NAME"),
			Version:     v.GetString("APP_VERSION"),
			Environment: Environment(v.GetString("APP_ENV")),
			APIVersion:  v.GetString("APP_API_VERSION"),
			FrontendURL: v.GetString("APP_FRONTEND_URL"),
		},
		HTTP: HTTPConfig{
			Port:            v.GetString("HTTP_PORT"),
			ReadTimeout:     v.GetDuration("HTTP_READ_TIMEOUT"),
			WriteTimeout:    v.GetDuration("HTTP_WRITE_TIMEOUT"),
			IdleTimeout:     v.GetDuration("HTTP_IDLE_TIMEOUT"),
			RequestTimeout:  v.GetDuration("HTTP_REQUEST_TIMEOUT"),
			MaxBodyBytes:    v.GetInt64("HTTP_MAX_BODY_BYTES"),
			ShutdownTimeout: v.GetDuration("HTTP_SHUTDOWN_TIMEOUT"),
		},
		Postgres: PostgresConfig{
			Host:            v.GetString("POSTGRES_HOST"),
			Port:            v.GetString("POSTGRES_PORT"),
			User:            v.GetString("POSTGRES_USER"),
			Password:        v.GetString("POSTGRES_PASSWORD"),
			DBName:          v.GetString("POSTGRES_DB"),
			SSLMode:         v.GetString("POSTGRES_SSL_MODE"),
			MaxConns:        v.GetInt32("POSTGRES_MAX_CONNS"),
			MinConns:        v.GetInt32("POSTGRES_MIN_CONNS"),
			MaxConnLifetime: v.GetDuration("POSTGRES_MAX_CONN_LIFETIME"),
			MaxConnIdleTime: v.GetDuration("POSTGRES_MAX_CONN_IDLE_TIME"),
		},
		Redis: RedisConfig{
			Addr:     v.GetString("REDIS_ADDR"),
			Password: v.GetString("REDIS_PASSWORD"),
			DB:       v.GetInt("REDIS_DB"),
		},
		JWT: JWTConfig{
			Secret:          v.GetString("JWT_SECRET"),
			AccessTokenTTL:  v.GetDuration("JWT_ACCESS_TOKEN_TTL"),
			RefreshTokenTTL: v.GetDuration("JWT_REFRESH_TOKEN_TTL"),
			Issuer:          v.GetString("JWT_ISSUER"),
		},
		Auth: AuthConfig{
			PasswordResetTokenTTL: v.GetDuration("PASSWORD_RESET_TOKEN_TTL"),
		},
		RateLimit: RateLimitConfig{
			RequestsPerWindow: v.GetInt("RATE_LIMIT_REQUESTS_PER_WINDOW"),
			Window:            v.GetDuration("RATE_LIMIT_WINDOW"),
		},
		CORS: CORSConfig{
			AllowedOrigins: splitCSV(v.GetString("CORS_ALLOWED_ORIGINS")),
			AllowedMethods: splitCSV(v.GetString("CORS_ALLOWED_METHODS")),
			AllowedHeaders: splitCSV(v.GetString("CORS_ALLOWED_HEADERS")),
		},
		Log: LogConfig{
			Level: v.GetString("LOG_LEVEL"),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config: validation failed: %w", err)
	}

	return cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("APP_NAME", "my-golang")
	v.SetDefault("APP_VERSION", "1.0.0")
	v.SetDefault("APP_ENV", string(EnvDevelopment))
	v.SetDefault("APP_API_VERSION", "v1")
	v.SetDefault("APP_FRONTEND_URL", "http://localhost:3000")

	v.SetDefault("HTTP_PORT", "8080")
	v.SetDefault("HTTP_READ_TIMEOUT", 10*time.Second)
	v.SetDefault("HTTP_WRITE_TIMEOUT", 10*time.Second)
	v.SetDefault("HTTP_IDLE_TIMEOUT", 60*time.Second)
	v.SetDefault("HTTP_REQUEST_TIMEOUT", 15*time.Second)
	v.SetDefault("HTTP_MAX_BODY_BYTES", 1<<20) // 1 MiB
	v.SetDefault("HTTP_SHUTDOWN_TIMEOUT", 15*time.Second)

	v.SetDefault("POSTGRES_SSL_MODE", "disable")
	v.SetDefault("POSTGRES_MAX_CONNS", 10)
	v.SetDefault("POSTGRES_MIN_CONNS", 2)
	v.SetDefault("POSTGRES_MAX_CONN_LIFETIME", time.Hour)
	v.SetDefault("POSTGRES_MAX_CONN_IDLE_TIME", 30*time.Minute)

	v.SetDefault("REDIS_DB", 0)

	v.SetDefault("JWT_ACCESS_TOKEN_TTL", 15*time.Minute)
	v.SetDefault("JWT_REFRESH_TOKEN_TTL", 30*24*time.Hour)
	v.SetDefault("JWT_ISSUER", "my-golang")

	v.SetDefault("PASSWORD_RESET_TOKEN_TTL", time.Hour)

	v.SetDefault("RATE_LIMIT_REQUESTS_PER_WINDOW", 100)
	v.SetDefault("RATE_LIMIT_WINDOW", time.Minute)

	v.SetDefault("CORS_ALLOWED_ORIGINS", "*")
	v.SetDefault("CORS_ALLOWED_METHODS", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
	v.SetDefault("CORS_ALLOWED_HEADERS", "Origin,Content-Type,Authorization")

	v.SetDefault("LOG_LEVEL", "info")
}

// validate enforces that required configuration values are present so the
// application fails fast at startup instead of failing later at runtime.
func (c *Config) validate() error {
	var missing []string

	switch c.App.Environment {
	case EnvDevelopment, EnvProduction, EnvTest:
	default:
		return fmt.Errorf("invalid APP_ENV %q: must be one of development, production, test", c.App.Environment)
	}

	if c.HTTP.Port == "" {
		missing = append(missing, "HTTP_PORT")
	}
	if c.Postgres.Host == "" {
		missing = append(missing, "POSTGRES_HOST")
	}
	if c.Postgres.Port == "" {
		missing = append(missing, "POSTGRES_PORT")
	}
	if c.Postgres.User == "" {
		missing = append(missing, "POSTGRES_USER")
	}
	if c.Postgres.DBName == "" {
		missing = append(missing, "POSTGRES_DB")
	}
	if c.Redis.Addr == "" {
		missing = append(missing, "REDIS_ADDR")
	}
	if c.JWT.Secret == "" {
		missing = append(missing, "JWT_SECRET")
	}
	if len(c.JWT.Secret) < 32 && c.App.Environment == EnvProduction {
		return fmt.Errorf("JWT_SECRET must be at least 32 characters in production")
	}
	if c.App.FrontendURL == "" {
		missing = append(missing, "APP_FRONTEND_URL")
	}
	if c.Auth.PasswordResetTokenTTL <= 0 {
		missing = append(missing, "PASSWORD_RESET_TOKEN_TTL")
	}
	if c.JWT.AccessTokenTTL <= 0 {
		missing = append(missing, "JWT_ACCESS_TOKEN_TTL")
	}
	if c.JWT.RefreshTokenTTL <= 0 {
		missing = append(missing, "JWT_REFRESH_TOKEN_TTL")
	}
	if c.RateLimit.RequestsPerWindow <= 0 {
		missing = append(missing, "RATE_LIMIT_REQUESTS_PER_WINDOW")
	}
	if c.RateLimit.Window <= 0 {
		missing = append(missing, "RATE_LIMIT_WINDOW")
	}
	if len(c.CORS.AllowedOrigins) == 0 {
		missing = append(missing, "CORS_ALLOWED_ORIGINS")
	}
	if c.Log.Level == "" {
		missing = append(missing, "LOG_LEVEL")
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required configuration: %s", strings.Join(missing, ", "))
	}

	return nil
}

// IsProduction reports whether the application is running in production.
func (c *Config) IsProduction() bool {
	return c.App.Environment == EnvProduction
}

// splitCSV splits a comma-separated string into a trimmed slice of
// non-empty values. It exists because environment-variable-sourced string
// values are not automatically split into slices by Viper.
func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}
