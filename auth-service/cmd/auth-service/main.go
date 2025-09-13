package main

import (
	"auth-service/internal/api"
	"auth-service/internal/config"
	serviceInstance "auth-service/internal/service"
	"auth-service/internal/storage/postgresql"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"auth-service/pkg/jwt"

	"github.com/pkg/errors"

	customLogger "auth-service/pkg/logger"
)

// docker exec -it shop-auth-db-1 psql -U postgres -d auth_db

// docker compose -f docker-compose.yml -p shop up --build

// swag init --generalInfo ./cmd/catalog-service/main.go --output ./docs

func main() {

	cfg := config.MustConfig()

	// Инициализация логгера
	logger, err := customLogger.NewLogger(cfg.LogLevel)
	if err != nil {
		log.Fatal(errors.Wrap(err, "error initializing logger"))
	}

	ctx := context.Background()

	repository, err := postgresql.NewRepository(ctx, cfg.PostgreSQL)
	if err != nil {
		log.Fatal(errors.Wrap(err, "error initializing repository"))
	}

	jwtManager := jwt.NewJWT(cfg.Rest.Token, cfg.Rest.TokenTTL)

	service := serviceInstance.NewService(logger, repository, jwtManager)

	app := api.NewRouter(&api.Router{
		Service: service,
	}, cfg.Rest.Token)

	go func() {
		logger.Infof("Starting API server on %s", cfg.Rest.ListenAddress)
		if err := app.Listen(":" + cfg.Rest.ListenAddress); err != nil {
			log.Fatal(errors.Wrap(err, "error starting server"))
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("Shutting down server gracefully")
}
