package router

import (
	"github.com/gofiber/fiber/v3"

	"devops/api/v1/machine"
)

func Init(app *fiber.App) {
    api := app.Group("/api/v1")

    machine.Init(api)
}