package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/GowriChandanaPB/go-user-api/internal/handler"
	"github.com/GowriChandanaPB/go-user-api/internal/service"
)

func SetupUserRoutes(app *fiber.App, userService *service.UserService) {
	h := handler.NewUserHandler(userService)

	app.Post("/users", h.CreateUser)
	app.Get("/users/:id", h.GetUser)
	app.Get("/users", h.ListUsers)
	app.Put("/users/:id", h.UpdateUser)
	app.Delete("/users/:id", h.DeleteUser)
}
