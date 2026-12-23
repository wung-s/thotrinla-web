package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

const (
	modeProd    = "prod"
	modeLocal   = "local"
	defaultPort = "8080"
)

type config struct {
	mode     string
	port     string
	apiKey   string
	logLevel slog.Level
	// otlpEnabled is whether logs and traces are exported. the OTEL SDK reads the endpoint, and
	// the rest of its OTEL_* settings, from the environment itself
	otlpEnabled bool
}

// loadConfig reads the config from the environment, after loading a .env file outside production
func loadConfig() (config, error) {
	mode := cmp.Or(os.Getenv("MODE"), modeLocal)
	if mode != modeProd {
		if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return config{}, fmt.Errorf("load .env: %w", err)
		}
	}

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		return config{}, errors.New("API_KEY is not set")
	}

	return config{
		mode:        mode,
		port:        cmp.Or(os.Getenv("PORT"), defaultPort),
		apiKey:      apiKey,
		logLevel:    parseLogLevel(os.Getenv("LOG_LEVEL")),
		otlpEnabled: os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "",
	}, nil
}

// parseLogLevel maps the LOG_LEVEL setting to its slog level; anything unknown is info, so a typo
// never turns on debug logging in production
func parseLogLevel(v string) slog.Level {
	switch v {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
