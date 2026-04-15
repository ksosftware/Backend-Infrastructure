package auth

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, ctrl *Controller) {
	auth := router.Group("/auth")

	auth.Post("/register", ctrl.Register)
	auth.Post("/login", ctrl.Login)
	auth.Post("/refresh", ctrl.RefreshToken)
	auth.Post("/logout", ctrl.Logout)
}
