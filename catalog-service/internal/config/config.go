package config

import (
	"log"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type AppConfig struct {
	LogLevel   string `envconfig:"CATALOG_LOG_LEVEL" default:"info" required:"true"`
	Rest       Rest
	PostgreSQL PostgreSQL
}

type Rest struct {
	ListenAddress string        `envconfig:"CATALOG_SERVICE_PORT" required:"true"`
	ReadTimeout   time.Duration `envconfig:"CATALOG_READ_TIMEOUT" required:"true"`
	WriteTimeout  time.Duration `envconfig:"CATALOG_WRITE_TIMEOUT" required:"true"`
	IdleTimeout   time.Duration `envconfig:"CATALOG_IDLE_TIMEOUT" required:"true"`
	ServerName    string        `envconfig:"CATALOG_SERVER_NAME" required:"true"`
	Token         string        `envconfig:"CATALOG_TOKEN" required:"true"`
}

type PostgreSQL struct {
	Host                string        `envconfig:"CATALOG_DB_HOST" required:"true"`
	Port                int           `envconfig:"CATALOG_DB_PORT" required:"true"`
	Name                string        `envconfig:"CATALOG_DB_NAME" required:"true"`
	User                string        `envconfig:"CATALOG_DB_USER" required:"true"`
	Password            string        `envconfig:"CATALOG_DB_PASSWORD" required:"true"`
	SSLMode             string        `envconfig:"CATALOG_DB_SSL_MODE" default:"disable"`
	PoolMaxConns        int           `envconfig:"CATALOG_DB_POOL_MAX_CONNS" default:"5"`
	PoolMaxConnLifetime time.Duration `envconfig:"CATALOG_DB_POOL_MAX_CONN_LIFETIME" default:"180s"`
	PoolMaxConnIdleTime time.Duration `envconfig:"CATALOG_DB_POOL_MAX_CONN_IDLE_TIME" default:"100s"`
}

func MustConfig() AppConfig {
	var config AppConfig

	if err := envconfig.Process("", &config); err != nil {
		log.Fatal(err, ": failed to load configuration")
	}

	return config
}
