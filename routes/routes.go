package routes

import (
	"go-backend/handlers"
	"go-backend/middleware"

	"github.com/gofiber/fiber/v2"
)

// SetupRoutes registers all API routes on the Fiber app.
func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	// Auth
	auth := api.Group("/auth")
	auth.Post("/login", handlers.Login)
	auth.Post("/change-password", middleware.Protected(), handlers.ChangePassword)

	// Users (Protected-Admin)
	user := api.Group("/users", middleware.Protected(), middleware.AdminOnly)
	user.Get("/", handlers.GetAllUsers)
	user.Post("/", handlers.CreateUser)
	user.Get("/:id", handlers.GetUser)
	user.Put("/:id", handlers.UpdateUser)
	user.Delete("/:id", handlers.ArchiveUser)
	user.Post("/:id/restore", handlers.RestoreUser)
	user.Delete("/:id/permanent", handlers.PermanentDeleteUser)

	// Services (Protected) — to be implemented
	// ... (rest of the file)
}
