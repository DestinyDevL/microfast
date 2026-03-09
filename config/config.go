package config

import (
	"fmt"
	"os"
	"time"

	"go.uber.org/zap"

	"github.com/888zxc/microfast/internal/logger"
)

// Config holds runtime configuration. Every field maps to an env var.
type Config struct {
	Port               string        // SERVER_PORT (default "8080")
	LimitPerSec        int           // LIMIT_PER_SEC (default 20000)
	ReadTimeout        time.Duration // READ_TIMEOUT (default 30s)
	WriteTimeout       time.Duration // WRITE_TIMEOUT (default 30s)
	IdleTimeout        time.Duration // IDLE_TIMEOUT (default 120s)
	ShutdownTimeout    time.Duration // SHUTDOWN_TIMEOUT (default 30s)
	MaxConnsPerIP      int           // MAX_CONNS_PER_IP (default 10000)
	MaxRequestsPerConn int           // MAX_REQS_PER_CONN (default 1000)
}

// LoadConfig reads env vars and returns a Config with production-ready defaults.
func LoadConfig() *Config {
	return &Config{
		Port:               getEnv("SERVER_PORT", "8080"),
		LimitPerSec:        getEnvInt("LIMIT_PER_SEC", 20000),
		ReadTimeout:        getEnvDuration("READ_TIMEOUT", 30*time.Second),
		WriteTimeout:       getEnvDuration("WRITE_TIMEOUT", 30*time.Second),
		IdleTimeout:        getEnvDuration("IDLE_TIMEOUT", 120*time.Second),
		ShutdownTimeout:    getEnvDuration("SHUTDOWN_TIMEOUT", 30*time.Second),
		MaxConnsPerIP:      getEnvInt("MAX_CONNS_PER_IP", 10000),
		MaxRequestsPerConn: getEnvInt("MAX_REQS_PER_CONN", 1000),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	var i int
	if _, err := fmt.Sscanf(v, "%d", &i); err != nil {
		logger.L().Warn("bad env var, using default",
			zap.String("key", key), zap.String("value", v),
			zap.Int("default", fallback), zap.Error(err),
		)
		return fallback
	}
	return i
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		logger.L().Warn("bad env var, using default",
			zap.String("key", key), zap.String("value", v),
			zap.String("default", fallback.String()), zap.Error(err),
		)
		return fallback
	}
	return d
}
