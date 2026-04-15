package order

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, ctrl *Controller, authMiddleware fiber.Handler, adminMiddleware fiber.Handler) {
	orders := router.Group("/orders")

	orders.Use(authMiddleware)
	orders.Post("/", ctrl.Create)
	orders.Get("/", ctrl.GetUserOrders)
	orders.Get("/:id", ctrl.GetByID)

	admin := orders.Group("/admin")
	admin.Use(adminMiddleware)
	admin.Get("/all", ctrl.GetAllOrders)
	admin.Put("/:id/status", ctrl.UpdateStatus)
}
