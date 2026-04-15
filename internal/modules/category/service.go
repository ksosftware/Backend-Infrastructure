package category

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

func (s *Service) Create(req *CreateCategoryRequest) (*CategoryResponse, error) {
	slug := utils.Slugify(req.Name)

	cat := &Category{
		Name:      req.Name,
		Slug:      slug,
		ParentID:  req.ParentID,
		SortOrder: req.SortOrder,
		IsActive:  true,
	}

	if req.IsActive != nil {
		cat.IsActive = *req.IsActive
	}

	if err := s.repo.Create(cat); err != nil {
		logger.Error("Kategori oluşturma hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	resp := ToCategoryResponse(cat)
	return &resp, nil
}

func (s *Service) GetByID(id uint) (*CategoryResponse, error) {
	cat, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	resp := ToCategoryResponse(cat)
	return &resp, nil
}

func (s *Service) GetBySlug(slug string) (*CategoryResponse, error) {
	cat, err := s.repo.FindBySlug(slug)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	resp := ToCategoryResponse(cat)
	return &resp, nil
}

func (s *Service) GetAll() ([]CategoryResponse, error) {
	categories, err := s.repo.FindAll()
	if err != nil {
		return nil, apperr.ErrInternalServer
	}

	responses := make([]CategoryResponse, len(categories))
	for i, cat := range categories {
		responses[i] = ToCategoryResponse(&cat)
	}

	return responses, nil
}

func (s *Service) Update(id uint, req *UpdateCategoryRequest) (*CategoryResponse, error) {
	cat, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	if req.Name != "" {
		cat.Name = req.Name
		cat.Slug = utils.Slugify(req.Name)
	}
	if req.ParentID != nil {
		cat.ParentID = req.ParentID
	}
	if req.IsActive != nil {
		cat.IsActive = *req.IsActive
	}
	if req.SortOrder != nil {
		cat.SortOrder = *req.SortOrder
	}

	if err := s.repo.Update(cat); err != nil {
		logger.Error("Kategori güncelleme hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	resp := ToCategoryResponse(cat)
	return &resp, nil
}

func (s *Service) Delete(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return apperr.ErrNotFound
	}
	return s.repo.Delete(id)
}
