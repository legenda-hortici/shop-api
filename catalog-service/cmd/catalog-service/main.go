package main

import (
	"catalog-service/internal/api"
	"catalog-service/internal/config"
	"catalog-service/internal/service"
	"catalog-service/internal/storage/postgresql"
	"catalog-service/pkg/logger"
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/pkg/errors"
)

// docker exec -it shop-catalog-db-1 psql -U postgres -d catalog_db

// docker compose -f docker-compose.yml -p shop up --build

// swag init --generalInfo ./cmd/catalog-service/main.go --output ./docs

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := config.MustConfig()

	log, err := logger.NewLogger(cfg.LogLevel)
	if err != nil {
		log.Fatal(err, "failed to initialize logger")
	}

	ctx := context.Background()

	catalogRepos, err := postgresql.NewCatalogRepository(ctx, cfg.PostgreSQL)
	if err != nil {
		log.Fatal(err, "failed to initialize catalog repository")
	}

	catalogService := service.NewCatalogService(catalogRepos, log)
	if err != nil {
		log.Fatal(err, "failed to initialize catalog service")
	}

	catalogApp := api.NewCatalogRouter(&api.CatalogRouter{
		Service: catalogService,
	}, cfg.Rest.Token)

	go func() {
		log.Infof("Starting API server on %s", cfg.Rest.ListenAddress)
		if err = catalogApp.Listen(":" + cfg.Rest.ListenAddress); err != nil {
			log.Fatal(errors.Wrap(err, "error starting server"))
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Info("Shutting down server gracefully")
}
