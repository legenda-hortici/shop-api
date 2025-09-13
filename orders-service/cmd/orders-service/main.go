package main

import (
	"context"
	"orders-service/internal/api"
	"orders-service/internal/config"
	"orders-service/internal/service"
	"orders-service/internal/storage/postgresql"
	"orders-service/pkg/logger"
	"os"
	"os/signal"
	"syscall"
)

// docker exec -it shop-orders-db-1 psql -U postgres -d orders_db

// docker compose -f docker-compose.yml -p shop up --build

// swag init --generalInfo ./cmd/orders-service/main.go --output ./docs

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := config.MustConfig()

	log, err := logger.NewLogger(cfg.LogLevel)
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}

	ctx := context.Background()

	ordersRepo, err := postgresql.NewOrdersRepository(ctx, cfg.PostgreSQL)
	if err != nil {
		log.Fatalf("failed to create orders repository: %v", err)
	}

	ordersService := service.NewOrdersService(log, ordersRepo, cfg.Rest.Token)
	if err != nil {
		log.Fatalf("failed to create orders service: %v", err)
	}

	app := api.NewOrdersRouter(&api.OrdersRouter{
		Service: ordersService,
	}, cfg.Rest.Token)

	go func() {
		log.Infof("Starting API server on %s", cfg.Rest.ListenAddress)
		if err = app.Listen(":" + cfg.Rest.ListenAddress); err != nil {
			log.Fatalf("failed to start API server: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Infof("Shutting down API server")
}
