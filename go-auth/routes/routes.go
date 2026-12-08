package routes

import (
	"go-auth/handlers"
	"go-auth/middleware"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App) {
	auth := app.Group("/auth")

	auth.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "go-auth"})
	})

	auth.Post("/register", handlers.Register)
	auth.Post("/login", handlers.Login)
	auth.Post("/logout", handlers.Logout)
	auth.Post("/forgot-password", handlers.ForgotPassword)
	auth.Post("/reset-password", handlers.ResetPassword)
	auth.Post("/change-password", handlers.ChangePassword)
	auth.Get("/verify-email", handlers.VerifyEmail)

	auth.Get("/profile",
		middleware.Protected(),
		func(c *fiber.Ctx) error {
			return c.JSON(fiber.Map{
				"message": "Authenticated user",
			})
		},
	)
}
