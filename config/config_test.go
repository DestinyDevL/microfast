package config

import (
	"testing"
	"time"

	"github.com/888zxc/microfast/internal/logger"
)

func init() {
	logger.InitLogger()
}

func TestLoadConfig_Defaults(t *testing.T) {
	// Ensure no environment variables interfere.
	for _, k := range []string{
		"SERVER_PORT", "LIMIT_PER_SEC",
		"READ_TIMEOUT", "WRITE_TIMEOUT",
		"IDLE_TIMEOUT", "SHUTDOWN_TIMEOUT",
		"MAX_CONNS_PER_IP", "MAX_REQS_PER_CONN",
	} {
		t.Setenv(k, "")
	}

	cfg := LoadConfig()

	if cfg.Port != "8080" {
		t.Errorf("expected Port=8080, got %q", cfg.Port)
	}
	if cfg.LimitPerSec != 20000 {
		t.Errorf("expected LimitPerSec=20000, got %d", cfg.LimitPerSec)
	}
	if cfg.ReadTimeout != 30*time.Second {
		t.Errorf("expected ReadTimeout=30s, got %v", cfg.ReadTimeout)
	}
	if cfg.WriteTimeout != 30*time.Second {
		t.Errorf("expected WriteTimeout=30s, got %v", cfg.WriteTimeout)
	}
	if cfg.IdleTimeout != 120*time.Second {
		t.Errorf("expected IdleTimeout=120s, got %v", cfg.IdleTimeout)
	}
	if cfg.ShutdownTimeout != 30*time.Second {
		t.Errorf("expected ShutdownTimeout=30s, got %v", cfg.ShutdownTimeout)
	}
	if cfg.MaxConnsPerIP != 10000 {
		t.Errorf("expected MaxConnsPerIP=10000, got %d", cfg.MaxConnsPerIP)
	}
	if cfg.MaxRequestsPerConn != 1000 {
		t.Errorf("expected MaxRequestsPerConn=1000, got %d", cfg.MaxRequestsPerConn)
	}
}

func TestLoadConfig_EnvOverride(t *testing.T) {
	t.Setenv("SERVER_PORT", "9090")
	t.Setenv("LIMIT_PER_SEC", "5000")
	t.Setenv("READ_TIMEOUT", "10s")
	t.Setenv("WRITE_TIMEOUT", "15s")
	t.Setenv("IDLE_TIMEOUT", "60s")
	t.Setenv("SHUTDOWN_TIMEOUT", "10s")
	t.Setenv("MAX_CONNS_PER_IP", "500")
	t.Setenv("MAX_REQS_PER_CONN", "200")

	cfg := LoadConfig()

	if cfg.Port != "9090" {
		t.Errorf("expected Port=9090, got %q", cfg.Port)
	}
	if cfg.LimitPerSec != 5000 {
		t.Errorf("expected LimitPerSec=5000, got %d", cfg.LimitPerSec)
	}
	if cfg.ReadTimeout != 10*time.Second {
		t.Errorf("expected ReadTimeout=10s, got %v", cfg.ReadTimeout)
	}
	if cfg.WriteTimeout != 15*time.Second {
		t.Errorf("expected WriteTimeout=15s, got %v", cfg.WriteTimeout)
	}
	if cfg.IdleTimeout != 60*time.Second {
		t.Errorf("expected IdleTimeout=60s, got %v", cfg.IdleTimeout)
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Errorf("expected ShutdownTimeout=10s, got %v", cfg.ShutdownTimeout)
	}
	if cfg.MaxConnsPerIP != 500 {
		t.Errorf("expected MaxConnsPerIP=500, got %d", cfg.MaxConnsPerIP)
	}
	if cfg.MaxRequestsPerConn != 200 {
		t.Errorf("expected MaxRequestsPerConn=200, got %d", cfg.MaxRequestsPerConn)
	}
}

func TestLoadConfig_InvalidEnvFallsBackToDefault(t *testing.T) {
	t.Setenv("LIMIT_PER_SEC", "not-a-number")
	t.Setenv("READ_TIMEOUT", "not-a-duration")

	cfg := LoadConfig()

	if cfg.LimitPerSec != 20000 {
		t.Errorf("expected fallback LimitPerSec=20000, got %d", cfg.LimitPerSec)
	}
	if cfg.ReadTimeout != 30*time.Second {
		t.Errorf("expected fallback ReadTimeout=30s, got %v", cfg.ReadTimeout)
	}
}
