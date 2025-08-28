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
	DB          *gorm.DB
	AuthHandler *handler.AuthHandler
}

func Bootstrap() (*fiber.App, *config.Config, *AppDependencies) {
	conf := config.Get()

	//init Database
	db := database.GetConnection(conf.Database)
	db.AutoMigrate(&model.User{})

	//init Repository
	authRepo := repository.NewAuth(db)

	//init Service
	authService := service.NewAuthService(authRepo, conf.JwtKey)

	//init handler
	authHandler := handler.NewAuthHandler(authService)

	//init Fiber App
	app := fiber.New()

	//setup handler
	router.SetupRouter(app, &handler.Handlers{
		Auth: authHandler,
	})

	return app, conf, &AppDependencies{
		DB:          db,
		AuthHandler: authHandler,
	}
}
