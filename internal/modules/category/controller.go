package category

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
	var req CreateCategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	if req.Name == "" {
		return response.ValidationError(c, "Kategori adı zorunludur")
	}

	result, err := ctrl.service.Create(&req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, result)
}

func (ctrl *Controller) GetByID(c *fiber.Ctx) error {
	id, err := utils.GetIDParam(c)
	if err != nil {
		return response.ValidationError(c, "Geçersiz kategori ID")
	}

	result, err := ctrl.service.GetByID(id)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) GetBySlug(c *fiber.Ctx) error {
	slug := c.Params("slug")

	result, err := ctrl.service.GetBySlug(slug)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) GetAll(c *fiber.Ctx) error {
	results, err := ctrl.service.GetAll()
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, results)
}

func (ctrl *Controller) Update(c *fiber.Ctx) error {
	id, err := utils.GetIDParam(c)
	if err != nil {
		return response.ValidationError(c, "Geçersiz kategori ID")
	}

	var req UpdateCategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	result, err := ctrl.service.Update(id, &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Success(c, result)
}

func (ctrl *Controller) Delete(c *fiber.Ctx) error {
	id, err := utils.GetIDParam(c)
	if err != nil {
		return response.ValidationError(c, "Geçersiz kategori ID")
	}

	if err := ctrl.service.Delete(id); err != nil {
		return response.Error(c, err)
	}

	return response.NoContent(c)
}
