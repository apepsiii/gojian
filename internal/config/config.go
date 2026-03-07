package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	App       AppConfig
	HTTP      HTTPConfig
	Logger    LoggerConfig
	DB        DBConfig
	Storage   StorageConfig
	Auth      AuthConfig
	Limits    LimitsConfig
	RateLimit RateLimitConfig
	CSRF      CSRFConfig
}

type AppConfig struct {
	Name string
	Env  string
}

type HTTPConfig struct {
	Address         string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	RequestTimeout  time.Duration
}

type LoggerConfig struct {
	Level string
}

type DBConfig struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	PingOnStartup   bool
}

type StorageConfig struct {
	Driver   string
	BasePath string
}

type AuthConfig struct {
	Mode             string
	AccessTokenTTL   time.Duration
	RefreshTokenTTL  time.Duration
	SessionCookieTTL time.Duration
	JWTSecret        string
}

type LimitsConfig struct {
	RequestBodyBytes int64
}

type RateLimitConfig struct {
	LoginMaxAttempts int
	LoginWindow      time.Duration
}

type CSRFConfig struct {
	// Secret digunakan sebagai HMAC key untuk signing token CSRF.
	// Minimal 32 karakter di production.
	Secret string
	// CookieName adalah nama cookie yang berisi CSRF token.
	CookieName string
	// CookiePath scope cookie, default "/".
	CookiePath string
	// CookieSecure: set true di production (HTTPS).
	CookieSecure bool
	// CookieSameSite: "strict", "lax", atau "none".
	CookieSameSite string
}

func Load() (*Config, error) {
	cfg := &Config{
		App: AppConfig{
			Name: getEnv("APP_NAME", "cbt-apep-api"),
			Env:  getEnv("APP_ENV", "development"),
		},
		HTTP: HTTPConfig{
			Address:         getEnv("HTTP_ADDRESS", ":8080"),
			ReadTimeout:     getEnvDuration("HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:    getEnvDuration("HTTP_WRITE_TIMEOUT", 15*time.Second),
			ShutdownTimeout: getEnvDuration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
			RequestTimeout:  getEnvDuration("HTTP_REQUEST_TIMEOUT", 30*time.Second),
		},
		Logger: LoggerConfig{
			Level: getEnv("LOG_LEVEL", "info"),
		},
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "127.0.0.1"),
			Port:     getEnvInt("DB_PORT", 3306),
			Name:     getEnv("DB_NAME", "cbt_apep"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", ""),
			MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 10),
			MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
			PingOnStartup:   getEnvBool("DB_PING_ON_STARTUP", false),
		},
		Storage: StorageConfig{
			Driver:   getEnv("STORAGE_DRIVER", "local"),
			BasePath: getEnv("STORAGE_BASE_PATH", "storage"),
		},
		Auth: AuthConfig{
			Mode:             getEnv("AUTH_MODE", "jwt"),
			AccessTokenTTL:   getEnvDuration("AUTH_ACCESS_TOKEN_TTL", 15*time.Minute),
			RefreshTokenTTL:  getEnvDuration("AUTH_REFRESH_TOKEN_TTL", 24*time.Hour),
			SessionCookieTTL: getEnvDuration("AUTH_SESSION_COOKIE_TTL", 24*time.Hour),
			JWTSecret:        getEnv("AUTH_JWT_SECRET", "change-me-in-production"),
		},
		Limits: LimitsConfig{
			RequestBodyBytes: getEnvInt64("REQUEST_BODY_BYTES", 2<<20),
		},
		RateLimit: RateLimitConfig{
			LoginMaxAttempts: getEnvInt("RATE_LIMIT_LOGIN_MAX_ATTEMPTS", 10),
			LoginWindow:      getEnvDuration("RATE_LIMIT_LOGIN_WINDOW", 1*time.Minute),
		},
		CSRF: CSRFConfig{
			Secret:         getEnv("CSRF_SECRET", "change-me-csrf-secret-32-chars!!"),
			CookieName:     getEnv("CSRF_COOKIE_NAME", "_csrf"),
			CookiePath:     getEnv("CSRF_COOKIE_PATH", "/"),
			CookieSecure:   getEnvBool("CSRF_COOKIE_SECURE", false),
			CookieSameSite: getEnv("CSRF_COOKIE_SAMESITE", "lax"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.App.Name == "" {
		return errors.New("APP_NAME is required")
	}
	if c.HTTP.Address == "" {
		return errors.New("HTTP_ADDRESS is required")
	}
	if c.HTTP.RequestTimeout <= 0 {
		return errors.New("HTTP_REQUEST_TIMEOUT must be greater than zero")
	}
	if c.Auth.Mode == "" {
		return errors.New("AUTH_MODE is required")
	}
	if c.Auth.Mode == "jwt" && c.Auth.JWTSecret == "" {
		return errors.New("AUTH_JWT_SECRET is required when AUTH_MODE=jwt")
	}
	if c.Auth.Mode == "jwt" && c.App.Env == "production" && c.Auth.JWTSecret == "change-me-in-production" {
		return errors.New("AUTH_JWT_SECRET must be changed from the default value in production")
	}
	if c.Auth.Mode == "jwt" && len(c.Auth.JWTSecret) < 32 && c.App.Env == "production" {
		return errors.New("AUTH_JWT_SECRET must be at least 32 characters in production")
	}
	if c.App.Env == "production" && c.CSRF.Secret == "change-me-csrf-secret-32-chars!!" {
		return errors.New("CSRF_SECRET must be changed from the default value in production")
	}
	if c.App.Env == "production" && len(c.CSRF.Secret) < 32 {
		return errors.New("CSRF_SECRET must be at least 32 characters in production")
	}
	if c.Limits.RequestBodyBytes <= 0 {
		return errors.New("REQUEST_BODY_BYTES must be greater than zero")
	}
	return nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvInt64(key string, fallback int64) int64 {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", c.User, c.Password, c.Host, c.Port, c.Name)
}
