package route

import (
	"short_link/internal/module/auth/controller"
	"short_link/internal/pkg/middleware"

	"github.com/gofiber/fiber/v3"
)

func RegisterAuthRouter(app fiber.Router) {
	authController := controller.NewAuthController()

	authRoute := app.Group("/auth", func(c fiber.Ctx) error {
		return c.Next()
	})

	authRoute.Post("/register", authController.RegisterController)
	authRoute.Post("/login", authController.LoginController)

	protected := authRoute.Group("/", middleware.JWTMiddleware())
	protected.Get("/profile", authController.GetProfileController)
}
