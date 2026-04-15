package user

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

func (ctrl *Controller) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)

	result, err := ctrl.service.GetProfile(uint(userID))
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) UpdateProfile(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)

	var req UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	result, err := ctrl.service.UpdateProfile(uint(userID), &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) ChangePassword(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)

	var req ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	if err := ctrl.service.ChangePassword(uint(userID), &req); err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMessage(c, "Şifre başarıyla güncellendi", nil)
}

// Address handlers

func (ctrl *Controller) GetAddresses(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)

	addresses, err := ctrl.service.GetAddresses(uint(userID))
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, addresses)
}

func (ctrl *Controller) CreateAddress(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)

	var req AddressRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	address, err := ctrl.service.CreateAddress(uint(userID), &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, address)
}

func (ctrl *Controller) UpdateAddress(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)
	addressID, err := utils.GetIDParam(c)
	if err != nil {
		return response.ValidationError(c, "Geçersiz adres ID")
	}

	var req AddressRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	address, err := ctrl.service.UpdateAddress(uint(userID), addressID, &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, address)
}

func (ctrl *Controller) DeleteAddress(c *fiber.Ctx) error {
	userID := c.Locals("userID").(float64)
	addressID, err := utils.GetIDParam(c)
	if err != nil {
		return response.ValidationError(c, "Geçersiz adres ID")
	}

	if err := ctrl.service.DeleteAddress(uint(userID), addressID); err != nil {
		return response.Error(c, err)
	}

	return response.NoContent(c)
}

// Admin handlers

func (ctrl *Controller) GetAllUsers(c *fiber.Ctx) error {
	p := utils.GetPagination(c)

	users, total, err := ctrl.service.GetAllUsers(p.Offset, p.PerPage)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, users, &response.Meta{
		Page:       p.Page,
		PerPage:    p.PerPage,
		Total:      total,
		TotalPages: utils.TotalPages(total, p.PerPage),
	})
}
