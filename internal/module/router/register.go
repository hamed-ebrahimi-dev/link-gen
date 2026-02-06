package router

import (
	"short_link/internal/module/auth/route"

	"github.com/gofiber/fiber/v3"
)

func RegisterRouter(app *fiber.App) {
	api := app.Group("/api")
	v1 := api.Group("/v1")
	route.RegisterAuthRouter(v1)
}
