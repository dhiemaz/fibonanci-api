package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

const (
	defaultAppAddr          = ":8080"
	defaultHTTPReadTimeout  = 10 * time.Second
	defaultHTTPWriteTimeout = 10 * time.Second
	defaultLogLevel         = slog.LevelInfo
)

type ServerConfig struct {
	Address          string
	HTTPReadTimeout  time.Duration
	HTTPWriteTimeout time.Duration
}

type Config struct {
	Server   ServerConfig
	LogLevel slog.Level
}

func Load() (Config, error) {
	readTimeout, err := durationEnv("HTTP_READ_TIMEOUT", defaultHTTPReadTimeout)
	if err != nil {
		return Config{}, err
	}

	writeTimeout, err := durationEnv("HTTP_WRITE_TIMEOUT", defaultHTTPWriteTimeout)
	if err != nil {
		return Config{}, err
	}

	if readTimeout <= 0 || writeTimeout <= 0 {
		return Config{}, fmt.Errorf("%s and %s must be positive durations and must be greater than zero", "HTTP_READ_TIMEOUT", "HTTP_WRITE_TIMEOUT")
	}

	logLevel, err := logLevelEnv("LOG_LEVEL", defaultLogLevel)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Server: ServerConfig{
			Address:          envOrDefault("APP_ADDR", defaultAppAddr),
			HTTPReadTimeout:  readTimeout,
			HTTPWriteTimeout: writeTimeout,
		},
		LogLevel: logLevel,
	}, nil
}

func envOrDefault(name, fallback string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}

	return value
}

func durationEnv(name string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration", name)
	}

	return parsed, nil
}

func logLevelEnv(name string, fallback slog.Level) (slog.Level, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}

	var level slog.Level
	err := level.UnmarshalText([]byte(value))
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid log level", name)
	}

	return level, nil
}
