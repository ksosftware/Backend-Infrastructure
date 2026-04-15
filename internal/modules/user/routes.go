package user

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, ctrl *Controller, authMiddleware fiber.Handler, adminMiddleware fiber.Handler) {
	users := router.Group("/users")

	users.Use(authMiddleware)
	users.Get("/me", ctrl.GetProfile)
	users.Put("/me", ctrl.UpdateProfile)
	users.Put("/me/password", ctrl.ChangePassword)

	users.Get("/addresses", ctrl.GetAddresses)
	users.Post("/addresses", ctrl.CreateAddress)
	users.Put("/addresses/:id", ctrl.UpdateAddress)
	users.Delete("/addresses/:id", ctrl.DeleteAddress)

	admin := users.Group("/admin")
	admin.Use(adminMiddleware)
	admin.Get("/", ctrl.GetAllUsers)
}
