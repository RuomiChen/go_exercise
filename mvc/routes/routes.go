package routes

import (
	"mvc/internal/user"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Register(app *fiber.App, db *gorm.DB) {
	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	api := app.Group("/api")
	userGroup := api.Group("/users")
	userGroup.Get("/", userHandler.GetUsers)
	userGroup.Post("/", userHandler.CreateUser)
}
