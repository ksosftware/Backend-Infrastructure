package cart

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

func (ctrl *Controller) GetCart(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)

	result, err := ctrl.service.GetCart(uint(userID))
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) AddItem(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)

	var req AddItemRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	if req.ProductID == 0 || req.Quantity < 1 {
		return response.ValidationError(c, "Ürün ID ve miktar zorunludur")
	}

	result, err := ctrl.service.AddItem(uint(userID), &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) UpdateItem(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)
	itemID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.ValidationError(c, "Geçersiz öğe ID")
	}

	var req UpdateItemRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	result, err := ctrl.service.UpdateItem(uint(userID), uint(itemID), &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) RemoveItem(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)
	itemID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.ValidationError(c, "Geçersiz öğe ID")
	}

	result, err := ctrl.service.RemoveItem(uint(userID), uint(itemID))
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) ClearCart(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)

	if err := ctrl.service.ClearCart(uint(userID)); err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMessage(c, "Sepet temizlendi", nil)
}
