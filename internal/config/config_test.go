package config

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("READ_TIMEOUT", "")
	t.Setenv("WRITE_TIMEOUT", "")
	t.Setenv("PROVIDER_CALL_TIMEOUT", "")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "8080", cfg.Port)
	require.Equal(t, slog.LevelInfo, cfg.LogLevel)
	require.Equal(t, "local", cfg.AppEnv)
	require.Equal(t, 10*time.Second, cfg.ReadTimeout)
	require.Equal(t, 35*time.Second, cfg.WriteTimeout)
	require.Equal(t, 30*time.Second, cfg.ProviderCallTimeout)
	require.Equal(t, int64(32768), cfg.MaxRequestBodyBytes)
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("APP_ENV", "test")
	t.Setenv("READ_TIMEOUT", "2s")
	t.Setenv("WRITE_TIMEOUT", "3s")
	t.Setenv("PROVIDER_CALL_TIMEOUT", "4s")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "1024")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "9090", cfg.Port)
	require.Equal(t, slog.LevelDebug, cfg.LogLevel)
	require.Equal(t, "test", cfg.AppEnv)
	require.Equal(t, 2*time.Second, cfg.ReadTimeout)
	require.Equal(t, 3*time.Second, cfg.WriteTimeout)
	require.Equal(t, 4*time.Second, cfg.ProviderCallTimeout)
	require.Equal(t, int64(1024), cfg.MaxRequestBodyBytes)
}

func TestLoadInvalidValues(t *testing.T) {
	t.Setenv("LOG_LEVEL", "bad")
	_, err := Load()
	require.Error(t, err)

	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("READ_TIMEOUT", "bad")
	_, err = Load()
	require.Error(t, err)

	t.Setenv("READ_TIMEOUT", "1s")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "0")
	_, err = Load()
	require.Error(t, err)
}
