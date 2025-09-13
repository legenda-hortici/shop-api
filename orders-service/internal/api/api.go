package api

import (
	_ "orders-service/docs"
	"orders-service/internal/api/middleware"
	"orders-service/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	swagger "github.com/swaggo/fiber-swagger"
)

const (
	ordersEndpoint = "/orders"
)

type OrdersRouter struct {
	Service service.OrdersService
}

func NewOrdersRouter(r *OrdersRouter, token string) *fiber.App {
	app := fiber.New()

	// Настройка CORS (разрешенные методы, заголовки, авторизация)
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:3000",
		AllowMethods:     "GET, POST, PUT, DELETE",
		AllowHeaders:     "Accept, Authorization, Content-Type, X-CSRF-Token, X-REQUEST-SomeID",
		ExposeHeaders:    "Link",
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Роут для Swagger UI
	app.Get("/swagger/*", swagger.WrapHandler) // http://localhost:8003/swagger/index.html

	v1 := app.Group("/v1")
	{
		orders := v1.Group(ordersEndpoint, middleware.JWTMiddleware(token))
		{
			orders.Post("/", r.Service.CreateOrder)
			orders.Post("/:id", r.Service.AddItemToOrder)
			orders.Delete("/:orderId/items/:itemId", r.Service.DeleteItemFromOrder)
			orders.Delete("/:orderId", r.Service.ClearOrder)
		}
	}

	return app
}
