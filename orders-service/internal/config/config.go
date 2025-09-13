package config

import (
	"log"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type AppConfig struct {
	LogLevel   string `envconfig:"ORDERS_LOG_LEVEL" default:"info" required:"true"`
	Rest       Rest
	PostgreSQL PostgreSQL
}

type Rest struct {
	ListenAddress string        `envconfig:"ORDERS_SERVICE_PORT" required:"true"`
	ReadTimeout   time.Duration `envconfig:"ORDERS_READ_TIMEOUT" required:"true"`
	WriteTimeout  time.Duration `envconfig:"ORDERS_WRITE_TIMEOUT" required:"true"`
	IdleTimeout   time.Duration `envconfig:"ORDERS_IDLE_TIMEOUT" required:"true"`
	ServerName    string        `envconfig:"ORDERS_SERVER_NAME" required:"true"`
	Token         string        `envconfig:"ORDERS_TOKEN" required:"true"`
}

type PostgreSQL struct {
	Host                string        `envconfig:"ORDERS_DB_HOST" required:"true"`
	Port                int           `envconfig:"ORDERS_DB_PORT" required:"true"`
	Name                string        `envconfig:"ORDERS_DB_NAME" required:"true"`
	User                string        `envconfig:"ORDERS_DB_USER" required:"true"`
	Password            string        `envconfig:"ORDERS_DB_PASSWORD" required:"true"`
	SSLMode             string        `envconfig:"ORDERS_DB_SSL_MODE" default:"disable"`
	PoolMaxConns        int           `envconfig:"ORDERS_DB_POOL_MAX_CONNS" default:"5"`
	PoolMaxConnLifetime time.Duration `envconfig:"ORDERS_DB_POOL_MAX_CONN_LIFETIME" default:"180s"`
	PoolMaxConnIdleTime time.Duration `envconfig:"ORDERS_DB_POOL_MAX_CONN_IDLE_TIME" default:"100s"`
}

func MustConfig() AppConfig {
	var config AppConfig

	if err := envconfig.Process("", &config); err != nil {
		log.Fatal(err, ": failed to load configuration")
	}

	return config
}
