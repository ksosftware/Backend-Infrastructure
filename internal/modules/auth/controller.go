package auth

import (
	"backend-template/internal/modules/user"
	"backend-template/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func (ctrl *Controller) Register(c *fiber.Ctx) error {
	var req user.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	if req.Email == "" || req.Password == "" || req.FirstName == "" || req.LastName == "" {
		return response.ValidationError(c, "Zorunlu alanlar eksik")
	}

	result, err := ctrl.service.Register(&req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, result)
}

func (ctrl *Controller) Login(c *fiber.Ctx) error {
	var req user.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	if req.Email == "" || req.Password == "" {
		return response.ValidationError(c, "E-posta ve şifre zorunludur")
	}

	result, err := ctrl.service.Login(&req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) RefreshToken(c *fiber.Ctx) error {
	var req user.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	result, err := ctrl.service.RefreshToken(req.RefreshToken)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) Logout(c *fiber.Ctx) error {
	var req user.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	if err := ctrl.service.Logout(req.RefreshToken); err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMessage(c, "Çıkış yapıldı", nil)
}
