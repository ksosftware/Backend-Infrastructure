package cart

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, ctrl *Controller, authMiddleware fiber.Handler) {
	carts := router.Group("/cart")

	carts.Use(authMiddleware)
	carts.Get("/", ctrl.GetCart)
	carts.Post("/items", ctrl.AddItem)
	carts.Put("/items/:id", ctrl.UpdateItem)
	carts.Delete("/items/:id", ctrl.RemoveItem)
	carts.Delete("/", ctrl.ClearCart)
}
