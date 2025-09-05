package router

import (
	"fiber-journal/handler"
	"fiber-journal/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRouter(app *fiber.App, secret []byte, h *handler.Handlers) {
	//Auth
	app.Post("/register", h.Auth.Register)
	app.Post("/login", h.Auth.Login)

	//Journal
	journal := app.Group("/api", middleware.AuthMiddleWare(secret))
	journal.Post("/journals", h.Journal.CreateJournal)
	journal.Get("/journals/user", h.Journal.FindJournalsByUser)
	journal.Get("/journals/:id", h.Journal.FindJournalByID)
	journal.Put("/journals/:id", h.Journal.UpdateJournal)
	journal.Delete("/journals/:id", h.Journal.DeleteJournal)
}
