package product

import (
	apperr "backend-template/internal/shared/errors"
	"backend-template/internal/shared/utils"
	"backend-template/pkg/logger"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req *CreateProductRequest) (*ProductResponse, error) {
	slug := utils.Slugify(req.Name)

	p := &Product{
		Name:        req.Name,
		Slug:        slug,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CategoryID:  req.CategoryID,
		Images:      req.Images,
		IsActive:    true,
	}

	if req.IsActive != nil {
		p.IsActive = *req.IsActive
	}

	if len(req.Variants) > 0 {
		p.Variants = make([]ProductVariant, len(req.Variants))
		for i, v := range req.Variants {
			p.Variants[i] = ProductVariant{
				SKU:   v.SKU,
				Name:  v.Name,
				Price: v.Price,
				Stock: v.Stock,
			}
		}
	}

	if err := s.repo.Create(p); err != nil {
		logger.Error("Ürün oluşturma hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	resp := ToProductResponse(p)
	return &resp, nil
}

func (s *Service) GetByID(id uint) (*ProductResponse, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	resp := ToProductResponse(p)
	return &resp, nil
}

func (s *Service) GetBySlug(slug string) (*ProductResponse, error) {
	p, err := s.repo.FindBySlug(slug)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	resp := ToProductResponse(p)
	return &resp, nil
}

func (s *Service) GetAll(offset, limit int, categoryID *uint, search string) ([]ProductResponse, int64, error) {
	products, total, err := s.repo.FindAll(offset, limit, categoryID, search)
	if err != nil {
		return nil, 0, apperr.ErrInternalServer
	}

	responses := make([]ProductResponse, len(products))
	for i, p := range products {
		responses[i] = ToProductResponse(&p)
	}

	return responses, total, nil
}

func (s *Service) Update(id uint, req *UpdateProductRequest) (*ProductResponse, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	if req.Name != "" {
		p.Name = req.Name
		p.Slug = utils.Slugify(req.Name)
	}
	if req.Description != "" {
		p.Description = req.Description
	}
	if req.Price != nil {
		p.Price = *req.Price
	}
	if req.Stock != nil {
		p.Stock = *req.Stock
	}
	if req.CategoryID != nil {
		p.CategoryID = *req.CategoryID
	}
	if req.Images != "" {
		p.Images = req.Images
	}
	if req.IsActive != nil {
		p.IsActive = *req.IsActive
	}

	if err := s.repo.Update(p); err != nil {
		logger.Error("Ürün güncelleme hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	resp := ToProductResponse(p)
	return &resp, nil
}

func (s *Service) Delete(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return apperr.ErrNotFound
	}
	return s.repo.Delete(id)
}

func (s *Service) AddVariant(productID uint, req *CreateVariantRequest) (*VariantResponse, error) {
	if _, err := s.repo.FindByID(productID); err != nil {
		return nil, apperr.ErrNotFound
	}

	variant := &ProductVariant{
		ProductID: productID,
		SKU:       req.SKU,
		Name:      req.Name,
		Price:     req.Price,
		Stock:     req.Stock,
	}

	if err := s.repo.CreateVariant(variant); err != nil {
		logger.Error("Varyant oluşturma hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	return &VariantResponse{
		ID:    variant.ID,
		SKU:   variant.SKU,
		Name:  variant.Name,
		Price: variant.Price,
		Stock: variant.Stock,
	}, nil
}

func (s *Service) DeleteVariant(id uint) error {
	return s.repo.DeleteVariant(id)
}
