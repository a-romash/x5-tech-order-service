package config

import (
	"log/slog"
	"time"
)

type Config struct {
	LogLevel        slog.Level    `yaml:"log_level"`
	HTTP            HTTP          `yaml:"http"`
	GRPCAddress     string        `yaml:"grpc_address"`
	AdminAddress    string        `yaml:"admin_address"`
	Postgres        Postgres      `yaml:"postgres"`
	Worker          Worker        `yaml:"worker"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

type HTTP struct {
	Address      string        `yaml:"address" env:"HTTP_ADDR"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
}

type Postgres struct {
	Host           string        `yaml:"host" env:"POSTGRES_HOST"`
	Port           uint16        `yaml:"port" env:"POSTGRES_PORT"`
	User           string        `yaml:"-" env:"POSTGRES_USER" env-required:"true"`
	Password       string        `yaml:"-" env:"POSTGRES_PASSWORD" env-required:"true"`
	Database       string        `yaml:"-" env:"POSTGRES_DB" env-required:"true"`
	MaxConns       int32         `yaml:"max_conns"`
	MinConns       int32         `yaml:"min_conns"`
	ConnectTimeout time.Duration `yaml:"connect_timeout"`
	QueryTimeout   time.Duration `yaml:"query_timeout"`
}

type Worker struct {
	Count     int `yaml:"count"`
	QueueSize int `yaml:"queue_size"`
}
