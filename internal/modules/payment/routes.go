package payment

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, ctrl *Controller, authMiddleware fiber.Handler) {
	payments := router.Group("/payments")

	payments.Post("/callback", ctrl.Callback)

	payments.Use(authMiddleware)
	payments.Post("/init", ctrl.InitPayment)
	payments.Get("/order/:orderId", ctrl.GetByOrderID)
}
