package category

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, ctrl *Controller, authMiddleware fiber.Handler, adminMiddleware fiber.Handler) {
	categories := router.Group("/categories")

	categories.Get("/", ctrl.GetAll)
	categories.Get("/:id", ctrl.GetByID)
	categories.Get("/slug/:slug", ctrl.GetBySlug)

	admin := categories.Group("")
	admin.Use(authMiddleware, adminMiddleware)
	admin.Post("/", ctrl.Create)
	admin.Put("/:id", ctrl.Update)
	admin.Delete("/:id", ctrl.Delete)
}
