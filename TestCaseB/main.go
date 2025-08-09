package main

import (
	"movieapi/database"
	"movieapi/routes"
	"movieapi/database/migrations"
	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	
	database.DatabaseInit()

	migrations.Migration()

	app.Get("/", func(c *fiber.Ctx) error {
	return c.Status(200).JSON(fiber.Map{
	"message": "Hello",
	})
	})

	routes.RouteInit(app)

	app.Listen(":8080")
}