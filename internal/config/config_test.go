package config

import (
	"testing"
	"time"
)

func TestValidateFailsWhenRequestTimeoutIsInvalid(t *testing.T) {
	cfg := &Config{
		App:  AppConfig{Name: "test-app"},
		HTTP: HTTPConfig{Address: ":8080", RequestTimeout: 0},
		Auth: AuthConfig{Mode: "jwt", JWTSecret: "test-secret"},
		Limits: LimitsConfig{RequestBodyBytes: 1024},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for invalid request timeout")
	}
}

func TestValidateSucceedsWithMinimalValidConfig(t *testing.T) {
	cfg := &Config{
		App:  AppConfig{Name: "test-app"},
		HTTP: HTTPConfig{Address: ":8080", RequestTimeout: 30 * time.Second},
		Auth: AuthConfig{Mode: "jwt", JWTSecret: "test-secret"},
		Limits: LimitsConfig{RequestBodyBytes: 1024},
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
}