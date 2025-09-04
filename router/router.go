package router

import (
	"fiber-journal/handler"

	"github.com/gofiber/fiber/v2"
)

func SetupRouter(app *fiber.App, h *handler.Handlers) {
	//Auth
	app.Post("/register", h.Auth.Register)
	app.Post("/login", h.Auth.Login)

	//Journal
	app.Post("/journals", h.Journal.CreateJournal)
	app.Get("/journals/user", h.Journal.FindJournalsByUser)
	app.Get("/journals/:id", h.Journal.FindJournalByID)
	app.Put("/journals/:id", h.Journal.UpdateJournal)
	app.Delete("/journals/:id", h.Journal.DeleteJournal)
}
