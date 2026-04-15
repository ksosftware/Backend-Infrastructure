package product

import (
	"strconv"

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
	var req CreateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	if req.Name == "" || req.Price <= 0 || req.CategoryID == 0 {
		return response.ValidationError(c, "Zorunlu alanlar eksik")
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
		return response.ValidationError(c, "Geçersiz ürün ID")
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
	p := utils.GetPagination(c)
	search := c.Query("search")

	var categoryID *uint
	if catStr := c.Query("category_id"); catStr != "" {
		if catID, err := strconv.ParseUint(catStr, 10, 32); err == nil {
			id := uint(catID)
			categoryID = &id
		}
	}

	products, total, err := ctrl.service.GetAll(p.Offset, p.PerPage, categoryID, search)
	if err != nil {
		return response.Error(c, err)
	}

	return response.SuccessWithMeta(c, products, &response.Meta{
		Page:       p.Page,
		PerPage:    p.PerPage,
		Total:      total,
		TotalPages: utils.TotalPages(total, p.PerPage),
	})
}

func (ctrl *Controller) Update(c *fiber.Ctx) error {
	id, err := utils.GetIDParam(c)
	if err != nil {
		return response.ValidationError(c, "Geçersiz ürün ID")
	}

	var req UpdateProductRequest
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
		return response.ValidationError(c, "Geçersiz ürün ID")
	}

	if err := ctrl.service.Delete(id); err != nil {
		return response.Error(c, err)
	}

	return response.NoContent(c)
}

func (ctrl *Controller) AddVariant(c *fiber.Ctx) error {
	productID, err := utils.GetIDParam(c)
	if err != nil {
		return response.ValidationError(c, "Geçersiz ürün ID")
	}

	var req CreateVariantRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "Geçersiz istek formatı")
	}

	result, err := ctrl.service.AddVariant(productID, &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, result)
}

func (ctrl *Controller) DeleteVariant(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("variantId"), 10, 32)
	if err != nil {
		return response.ValidationError(c, "Geçersiz varyant ID")
	}

	if err := ctrl.service.DeleteVariant(uint(id)); err != nil {
		return response.Error(c, err)
	}

	return response.NoContent(c)
}
