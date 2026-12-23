package config_test

import (
	"log/slog"
	"testing"
	"time"

	"example.com/order-service/internal/config"

	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	t.Setenv("POSTGRES_USER", "test")
	t.Setenv("POSTGRES_PASSWORD", "test")
	t.Setenv("POSTGRES_DB", "test")
	t.Setenv("POSTGRES_PORT", "5544")

	for _, tc := range []struct {
		file  string
		level slog.Level
	}{
		{"local", slog.LevelDebug},
		{"dev", slog.LevelInfo},
	} {
		t.Setenv("CONFIG_PATH", "../../configs/"+tc.file+".yaml")

		cfg, err := config.Load()
		require.NoError(t, err)
		require.Equal(t, tc.level, cfg.LogLevel)
		require.Equal(t, uint16(5544), cfg.Postgres.Port)
		require.Positive(t, cfg.Postgres.QueryTimeout/time.Millisecond)
	}

	t.Setenv("POSTGRES_PORT", "0")

	_, err := config.Load()
	require.Error(t, err)
}
