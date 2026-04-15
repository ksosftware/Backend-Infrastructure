package payment

import (
	"strconv"

	"backend-template/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func (ctrl *Controller) InitPayment(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)

	var req InitPaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	if req.OrderID == 0 {
		return response.ValidationError(c, "Sipariş ID zorunludur")
	}

	result, err := ctrl.service.InitPayment(uint(userID), &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) Callback(c *fiber.Ctx) error {
	var req PayTRCallbackRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("FAIL")
	}

	if err := ctrl.service.HandleCallback(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("FAIL")
	}

	return c.SendString("OK")
}

func (ctrl *Controller) GetByOrderID(c *fiber.Ctx) error {
	orderID, err := strconv.ParseUint(c.Params("orderId"), 10, 32)
	if err != nil {
		return response.ValidationError(c, "Geçersiz sipariş ID")
	}

	result, err := ctrl.service.GetByOrderID(uint(orderID))
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}
