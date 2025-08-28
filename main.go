package main

import (
	"fiber-journal/config"
	"fiber-journal/database"
	"fiber-journal/handler"
	"fiber-journal/model"
	"fiber-journal/repository"
	"fiber-journal/service"

	"github.com/gofiber/fiber/v2"
)

func main() {
	conf := config.Get()
	db := database.GetConnection(conf.Database)
	db.AutoMigrate(&model.User{})

	authRepo := repository.NewAuth(db)
	authService := service.NewAuthService(authRepo, conf.JwtKey)
	authHandler := handler.NewAuthHandler(authService)

	app := fiber.New()
	app.Post("/register", authHandler.Register)
	app.Post("/login", authHandler.Login)

	err := app.Listen(conf.Server.Host + ":" + conf.Server.Port)

	if err != nil {
		panic(err)
	}
}
