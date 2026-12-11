package config

import (
	"testing"
	"time"
)

func setTestEnv(t *testing.T) {

	t.Helper()
	t.Setenv("APP_ADDR", "")
	t.Setenv("HTTP_READ_TIMEOUT", "")
	t.Setenv("HTTP_WRITE_TIMEOUT", "")
	t.Setenv("LOG_LEVEL", "")
}

func TestLoad_DefaultConfig(t *testing.T) {
	setTestEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if cfg.Server.Address != defaultAppAddr {
		t.Errorf("Expected default address %s, got %s", defaultAppAddr, cfg.Server.Address)
	}

	if cfg.Server.HTTPReadTimeout != defaultHTTPReadTimeout {
		t.Errorf("Expected default HTTP read timeout %d, got %d", defaultHTTPReadTimeout, cfg.Server.HTTPReadTimeout)
	}

	if cfg.Server.HTTPWriteTimeout != defaultHTTPWriteTimeout {
		t.Errorf("Expected default HTTP write timeout %d, got %d", defaultHTTPWriteTimeout, cfg.Server.HTTPWriteTimeout)
	}

	if cfg.LogLevel != defaultLogLevel {
		t.Errorf("Expected default log level %s, got %s", defaultLogLevel, cfg.LogLevel)
	}
}

func TestLoad_CustomConfig(t *testing.T) {
	setTestEnv(t)

	t.Setenv("APP_ADDR", ":8081")
	t.Setenv("HTTP_READ_TIMEOUT", "15s")
	t.Setenv("HTTP_WRITE_TIMEOUT", "20s")
	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if cfg.Server.Address != ":8081" {
		t.Errorf("Expected default address :8081, got %s", cfg.Server.Address)
	}

	if cfg.Server.HTTPReadTimeout != 15*time.Second {
		t.Errorf("Expected default HTTP read timeout 15s, got %d", cfg.Server.HTTPReadTimeout)
	}

	if cfg.Server.HTTPWriteTimeout != 20*time.Second {
		t.Errorf("Expected default HTTP write timeout 20s, got %d", cfg.Server.HTTPWriteTimeout)
	}

	if cfg.LogLevel.String() != "DEBUG" {
		t.Errorf("Expected log level DEBUG, got %s", cfg.LogLevel)
	}

}

func TestLoad_InvalidReadTimeout(t *testing.T) {
	setTestEnv(t)
	t.Setenv("HTTP_READ_TIMEOUT", "invalid")
	_, err := Load()
	if err == nil {
		t.Fatalf("Expected error loading config with invalid read timeout")
	}
}

func TestLoad_InvalidWriteTimeout(t *testing.T) {
	setTestEnv(t)
	t.Setenv("HTTP_WRITE_TIMEOUT", "invalid")
	_, err := Load()
	if err == nil {
		t.Fatalf("Expected error loading config with invalid write timeout")
	}
}

func TestLoad_NonPositiveTimeout(t *testing.T) {
	tests := []struct {
		name         string
		readTimeout  string
		writeTimeout string
	}{
		{
			name:         "zero read timeout",
			readTimeout:  "0s",
			writeTimeout: "10s",
		},
		{
			name:         "negative read timeout",
			readTimeout:  "-5s",
			writeTimeout: "10s",
		},
		{
			name:         "zero write timeout",
			readTimeout:  "10s",
			writeTimeout: "0s",
		},
		{
			name:         "negative write timeout",
			readTimeout:  "10s",
			writeTimeout: "-5s",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setTestEnv(t)

			t.Setenv("HTTP_READ_TIMEOUT", tt.readTimeout)
			t.Setenv("HTTP_WRITE_TIMEOUT", tt.writeTimeout)

			_, err := Load()

			if err == nil {
				t.Fatal("Expected error for non-positive timeout")
			}
		})
	}
}

func TestLoad_InvalidLogLevel(t *testing.T) {
	setTestEnv(t)
	t.Setenv("LOG_LEVEL", "invalid")
	_, err := Load()
	if err == nil {
		t.Fatalf("Expected error loading config with invalid log level")
	}
}
