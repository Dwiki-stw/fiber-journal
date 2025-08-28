package router

import (
	"fiber-journal/handler"

	"github.com/gofiber/fiber/v2"
)

func SetupRouter(app *fiber.App, h *handler.Handlers) {
	app.Post("/register", h.Auth.Register)
	app.Post("/login", h.Auth.Login)
}
