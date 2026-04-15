package product

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, ctrl *Controller, authMiddleware fiber.Handler, adminMiddleware fiber.Handler) {
	products := router.Group("/products")

	products.Get("/", ctrl.GetAll)
	products.Get("/:id", ctrl.GetByID)
	products.Get("/slug/:slug", ctrl.GetBySlug)

	admin := products.Group("")
	admin.Use(authMiddleware, adminMiddleware)
	admin.Post("/", ctrl.Create)
	admin.Put("/:id", ctrl.Update)
	admin.Delete("/:id", ctrl.Delete)
	admin.Post("/:id/variants", ctrl.AddVariant)
	admin.Delete("/:id/variants/:variantId", ctrl.DeleteVariant)
}
