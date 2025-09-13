package config

import (
	"log"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type AppConfig struct {
	LogLevel   string `envconfig:"LOG_LEVEL" default:"info" required:"true"`
	Rest       Rest
	PostgreSQL PostgreSQL
}

type Rest struct {
	ListenAddress string        `envconfig:"AUTH_SERVICE_PORT" required:"true"`
	ReadTimeout   time.Duration `envconfig:"READ_TIMEOUT" required:"true"`
	WriteTimeout  time.Duration `envconfig:"WRITE_TIMEOUT" required:"true"`
	IdleTimeout   time.Duration `envconfig:"IDLE_TIMEOUT" required:"true"`
	ServerName    string        `envconfig:"SERVER_NAME" required:"true"`
	Token         string        `envconfig:"TOKEN" required:"true"`
	TokenTTL      time.Duration `envconfig:"TOKEN_TTL" required:"true"`
}

type PostgreSQL struct {
	Host                string        `envconfig:"DB_HOST" required:"true"`
	Port                int           `envconfig:"DB_PORT" required:"true"`
	Name                string        `envconfig:"DB_NAME" required:"true"`
	User                string        `envconfig:"DB_USER" required:"true"`
	Password            string        `envconfig:"DB_PASSWORD" required:"true"`
	SSLMode             string        `envconfig:"DB_SSL_MODE" default:"disable"`
	PoolMaxConns        int           `envconfig:"DB_POOL_MAX_CONNS" default:"5"`
	PoolMaxConnLifetime time.Duration `envconfig:"DB_POOL_MAX_CONN_LIFETIME" default:"180s"`
	PoolMaxConnIdleTime time.Duration `envconfig:"DB_POOL_MAX_CONN_IDLE_TIME" default:"100s"`
}

func MustConfig() AppConfig {
	var config AppConfig

	if err := envconfig.Process("", &config); err != nil {
		log.Fatal(err, ": failed to load configuration")
	}

	return config
}
