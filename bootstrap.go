package main

import (
	"fiber-journal/config"
	"fiber-journal/database"
	"fiber-journal/handler"
	"fiber-journal/model"
	"fiber-journal/repository"
	"fiber-journal/router"
	"fiber-journal/service"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type AppDependencies struct {
	DB             *gorm.DB
	AuthHandler    *handler.AuthHandler
	JournalHandler *handler.JournalHandler
}

func Bootstrap() (*fiber.App, *config.Config, *AppDependencies) {
	conf := config.Get()

	//init Database
	db := database.GetConnection(conf.Database)
	db.AutoMigrate(&model.User{})
	db.AutoMigrate(&model.Journal{})

	//init Repository
	authRepo := repository.NewAuth(db)
	journalRepo := repository.NewJournal(db)

	//init Service
	authService := service.NewAuthService(authRepo, conf.JwtKey)
	journalService := service.NewJournalService(journalRepo)

	//init handler
	authHandler := handler.NewAuthHandler(authService)
	journalHandler := handler.NewJournalHandler(journalService, conf.JwtKey)

	//init Fiber App
	app := fiber.New()

	//setup handler
	router.SetupRouter(app, conf.JwtKey, &handler.Handlers{
		Auth:    authHandler,
		Journal: journalHandler,
	})

	return app, conf, &AppDependencies{
		DB:             db,
		AuthHandler:    authHandler,
		JournalHandler: journalHandler,
	}
}
