package order

import (
	"backend-template/internal/shared/response"
	"backend-template/internal/shared/utils"

	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func (ctrl *Controller) Create(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)

	var req CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	if req.AddressID == 0 {
		return response.ValidationError(c, "Teslimat adresi zorunludur")
	}

	result, err := ctrl.service.Create(uint(userID), &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, result)
}

func (ctrl *Controller) GetByID(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)
	id, err := utils.GetIDParam(c)
	if err != nil {
		return response.ValidationError(c, "Geçersiz sipariş ID")
	}

	result, err := ctrl.service.GetByID(id, uint(userID))
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) GetUserOrders(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)
	p := utils.GetPagination(c)

	orders, total, err := ctrl.service.GetUserOrders(uint(userID), p.Offset, p.PerPage)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, orders, &response.Meta{
		Page:       p.Page,
		PerPage:    p.PerPage,
		Total:      total,
		TotalPages: utils.TotalPages(total, p.PerPage),
	})
}

func (ctrl *Controller) GetAllOrders(c *fiber.Ctx) error {
	p := utils.GetPagination(c)

	var status *OrderStatus
	if s := c.Query("status"); s != "" {
		st := OrderStatus(s)
		status = &st
	}

	orders, total, err := ctrl.service.GetAllOrders(p.Offset, p.PerPage, status)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, orders, &response.Meta{
		Page:       p.Page,
		PerPage:    p.PerPage,
		Total:      total,
		TotalPages: utils.TotalPages(total, p.PerPage),
	})
}

func (ctrl *Controller) UpdateStatus(c *fiber.Ctx) error {
	id, err := utils.GetIDParam(c)
	if err != nil {
		return response.ValidationError(c, "Geçersiz sipariş ID")
	}

	var req UpdateOrderStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	result, err := ctrl.service.UpdateStatus(id, req.Status)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}
