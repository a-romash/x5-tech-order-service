package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

var errInvalid = errors.New("invalid configuration")

func Load() (Config, error) {
	err := godotenv.Load()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		path = "configs/local.yaml"
	}

	var cfg Config

	err = cleanenv.ReadConfig(path, &cfg)
	if err != nil {
		return Config{}, fmt.Errorf("load %s: %w", path, err)
	}

	return cfg, cfg.validate()
}

func (c Config) validate() error {
	if c.HTTP.Address == "" || c.GRPCAddress == "" || c.AdminAddress == "" {
		return fmt.Errorf("%w: missing server address", errInvalid)
	}

	if min(c.HTTP.ReadTimeout, c.HTTP.WriteTimeout, c.HTTP.IdleTimeout, c.ShutdownTimeout) <= 0 {
		return fmt.Errorf("%w: server timeouts must be positive", errInvalid)
	}

	if c.Worker.Count <= 0 || c.Worker.QueueSize <= 0 {
		return fmt.Errorf("%w: worker count and queue size must be positive", errInvalid)
	}

	return c.Postgres.validate()
}

func (pg Postgres) validate() error {
	if pg.Host == "" || pg.Port == 0 || pg.User == "" || pg.Password == "" || pg.Database == "" {
		return fmt.Errorf("%w: missing postgres connection settings", errInvalid)
	}

	if pg.MaxConns <= 0 || pg.MinConns < 0 || pg.MinConns > pg.MaxConns {
		return fmt.Errorf("%w: invalid postgres pool size", errInvalid)
	}

	if min(pg.ConnectTimeout, pg.QueryTimeout) <= 0 {
		return fmt.Errorf("%w: postgres timeouts must be positive", errInvalid)
	}

	return nil
}
