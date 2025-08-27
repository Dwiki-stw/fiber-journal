package main

import (
	"fiber-journal/config"
	"fiber-journal/database"
	"fiber-journal/model"

	"github.com/gofiber/fiber/v2"
)

func main() {
	conf := config.Get()
	db := database.GetConnection(conf.Database)

	db.AutoMigrate(&model.User{})

	app := fiber.New()
	err := app.Listen(conf.Server.Host + ":" + conf.Server.Port)

	if err != nil {
		panic(err)
	}
}
