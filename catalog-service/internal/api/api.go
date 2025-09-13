package api

import (
	_ "catalog-service/docs"
	"catalog-service/internal/api/middleware"
	"catalog-service/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	swagger "github.com/swaggo/fiber-swagger"
)

type CatalogRouter struct {
	Service service.CatalogService
}

func NewCatalogRouter(r *CatalogRouter, token string) *fiber.App {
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
	app.Get("/swagger/*", swagger.WrapHandler) // http://localhost:8002/swagger/index.html

	apiGroup := app.Group("/v1")
	{
		products := apiGroup.Group("/products") // role-based access control (RBAC)
		{
			products.Post("/", middleware.JWTMiddleware(token), r.Service.CreateProduct)
			products.Get("/", r.Service.GetProducts)

			products.Get("/:id", r.Service.GetProduct)
			products.Put("/:id", middleware.JWTMiddleware(token), r.Service.UpdateProduct)
			products.Delete("/:id", middleware.JWTMiddleware(token), r.Service.DeleteProduct)
		}
	}

	return app
}
