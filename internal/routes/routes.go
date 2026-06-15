package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/Prayas-35/AgeLens/internal/handler"
	"github.com/Prayas-35/AgeLens/internal/middleware"
)

// SetupRoutes registers API routes with handlers and attaches custom middleware
func SetupRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	// Register global middlewares
	app.Use(middleware.RequestIDAndLoggerMiddleware())

	// User CRUD endpoints
	app.Post("/users", userHandler.Create)
	app.Get("/users/:id", userHandler.GetByID)
	app.Put("/users/:id", userHandler.Update)
	app.Delete("/users/:id", userHandler.Delete)
	app.Get("/users", userHandler.List)
}
