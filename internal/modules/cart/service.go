package cart

import (
	"backend-template/internal/modules/product"
	apperr "backend-template/internal/shared/errors"
	"backend-template/pkg/logger"
)

type Service struct {
	repo        *Repository
	productRepo *product.Repository
}

func NewService(repo *Repository, productRepo *product.Repository) *Service {
	return &Service{
		repo:        repo,
		productRepo: productRepo,
	}
}

func (s *Service) GetCart(userID uint) (*CartResponse, error) {
	c, err := s.repo.FindOrCreateByUserID(userID)
	if err != nil {
		logger.Error("Sepet getirme hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	return s.buildCartResponse(c)
}

func (s *Service) AddItem(userID uint, req *AddItemRequest) (*CartResponse, error) {
	p, err := s.productRepo.FindByID(req.ProductID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	if p.Stock < req.Quantity {
		return nil, apperr.ErrInsufficientStock
	}

	c, err := s.repo.FindOrCreateByUserID(userID)
	if err != nil {
		return nil, apperr.ErrInternalServer
	}

	existingItem, err := s.repo.FindItem(c.ID, req.ProductID, req.VariantID)
	if err == nil {
		existingItem.Quantity += req.Quantity
		if err := s.repo.UpdateItem(existingItem); err != nil {
			return nil, apperr.ErrInternalServer
		}
	} else {
		item := &CartItem{
			CartID:    c.ID,
			ProductID: req.ProductID,
			VariantID: req.VariantID,
			Quantity:  req.Quantity,
		}
		if err := s.repo.AddItem(item); err != nil {
			return nil, apperr.ErrInternalServer
		}
	}

	return s.GetCart(userID)
}

func (s *Service) UpdateItem(userID, itemID uint, req *UpdateItemRequest) (*CartResponse, error) {
	c, err := s.repo.FindByUserID(userID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	var found bool
	for _, item := range c.Items {
		if item.ID == itemID {
			found = true
			item.Quantity = req.Quantity
			if err := s.repo.UpdateItem(&item); err != nil {
				return nil, apperr.ErrInternalServer
			}
			break
		}
	}

	if !found {
		return nil, apperr.ErrNotFound
	}

	return s.GetCart(userID)
}

func (s *Service) RemoveItem(userID, itemID uint) (*CartResponse, error) {
	c, err := s.repo.FindByUserID(userID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	if err := s.repo.DeleteItem(itemID, c.ID); err != nil {
		return nil, apperr.ErrInternalServer
	}

	return s.GetCart(userID)
}

func (s *Service) ClearCart(userID uint) error {
	c, err := s.repo.FindByUserID(userID)
	if err != nil {
		return apperr.ErrNotFound
	}
	return s.repo.ClearCart(c.ID)
}

func (s *Service) buildCartResponse(c *Cart) (*CartResponse, error) {
	items, err := s.repo.GetCartItems(c.ID)
	if err != nil {
		return nil, apperr.ErrInternalServer
	}

	resp := &CartResponse{
		ID:     c.ID,
		UserID: c.UserID,
		Items:  make([]CartItemResponse, 0, len(items)),
	}

	var totalPrice float64
	var totalItems int

	for _, item := range items {
		p, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			continue
		}

		price := p.Price
		productName := p.Name
		variantName := ""

		if item.VariantID != nil {
			v, err := s.productRepo.FindVariantByID(*item.VariantID)
			if err == nil {
				price = v.Price
				variantName = v.Name
			}
		}

		subtotal := price * float64(item.Quantity)
		totalPrice += subtotal
		totalItems += item.Quantity

		resp.Items = append(resp.Items, CartItemResponse{
			ID:          item.ID,
			ProductID:   item.ProductID,
			ProductName: productName,
			VariantID:   item.VariantID,
			VariantName: variantName,
			Price:       price,
			Quantity:    item.Quantity,
			Subtotal:    subtotal,
		})
	}

	resp.TotalPrice = totalPrice
	resp.TotalItems = totalItems

	return resp, nil
}
