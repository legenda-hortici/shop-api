package api

import (
	_ "auth-service/docs"
	"auth-service/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	swagger "github.com/swaggo/fiber-swagger"
)

type Router struct {
	Service service.Service
}

func NewRouter(r *Router, token string) *fiber.App {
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
	app.Get("/swagger/*", swagger.WrapHandler) // http://localhost:8001/swagger/index.html

	v1 := app.Group("/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.Post("/register", r.Service.Register)
			auth.Post("/login", r.Service.Login)
			auth.Post("/refresh", r.Service.Refresh)
		}
	}

	return app
}
