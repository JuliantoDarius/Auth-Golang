package main

import (
	"auth-api/configs"
	"auth-api/handlers"
	"auth-api/models"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	configs.Connection()
	configs.DB.AutoMigrate(models.User{})

	app := fiber.New()
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:3000",
		AllowMethods: "GET,POST,PUT,DELETE",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	app.Post("/", handlers.Login)
	app.Post("/register", handlers.Register)

	app.Listen(":3006")
}
