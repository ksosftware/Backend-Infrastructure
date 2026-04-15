package order

import (
	"backend-template/internal/modules/cart"
	"backend-template/internal/modules/product"
	apperr "backend-template/internal/shared/errors"
	"backend-template/pkg/logger"
)

type Service struct {
	repo        *Repository
	cartService *cart.Service
	productRepo *product.Repository
}

func NewService(repo *Repository, cartService *cart.Service, productRepo *product.Repository) *Service {
	return &Service{
		repo:        repo,
		cartService: cartService,
		productRepo: productRepo,
	}
}

func (s *Service) Create(userID uint, req *CreateOrderRequest) (*OrderResponse, error) {
	cartResp, err := s.cartService.GetCart(userID)
	if err != nil {
		return nil, err
	}

	if len(cartResp.Items) == 0 {
		return nil, apperr.New(400, "Sepet boş")
	}

	orderItems := make([]OrderItem, len(cartResp.Items))
	for i, item := range cartResp.Items {
		p, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			return nil, apperr.ErrNotFound
		}

		if p.Stock < item.Quantity {
			return nil, apperr.New(400, item.ProductName+" için yeterli stok yok")
		}

		orderItems[i] = OrderItem{
			ProductID: item.ProductID,
			VariantID: item.VariantID,
			Name:      item.ProductName,
			Price:     item.Price,
			Quantity:  item.Quantity,
		}
	}

	o := &Order{
		UserID:      userID,
		Status:      StatusPending,
		TotalAmount: cartResp.TotalPrice,
		AddressID:   req.AddressID,
		Note:        req.Note,
		Items:       orderItems,
	}

	if err := s.repo.Create(o); err != nil {
		logger.Error("Sipariş oluşturma hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	for _, item := range cartResp.Items {
		if item.VariantID != nil {
			_ = s.productRepo.UpdateVariantStock(*item.VariantID, -item.Quantity)
		} else {
			_ = s.productRepo.UpdateStock(item.ProductID, -item.Quantity)
		}
	}

	if err := s.cartService.ClearCart(userID); err != nil {
		logger.Warn("Sepet temizleme hatası", "error", err)
	}

	resp := ToOrderResponse(o)
	return &resp, nil
}

func (s *Service) GetByID(id, userID uint) (*OrderResponse, error) {
	o, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	if o.UserID != userID {
		return nil, apperr.ErrForbidden
	}

	resp := ToOrderResponse(o)
	return &resp, nil
}

func (s *Service) GetUserOrders(userID uint, offset, limit int) ([]OrderResponse, int64, error) {
	orders, total, err := s.repo.FindByUserID(userID, offset, limit)
	if err != nil {
		return nil, 0, apperr.ErrInternalServer
	}

	responses := make([]OrderResponse, len(orders))
	for i, o := range orders {
		responses[i] = ToOrderResponse(&o)
	}

	return responses, total, nil
}

func (s *Service) GetAllOrders(offset, limit int, status *OrderStatus) ([]OrderResponse, int64, error) {
	orders, total, err := s.repo.FindAll(offset, limit, status)
	if err != nil {
		return nil, 0, apperr.ErrInternalServer
	}

	responses := make([]OrderResponse, len(orders))
	for i, o := range orders {
		responses[i] = ToOrderResponse(&o)
	}

	return responses, total, nil
}

func (s *Service) UpdateStatus(id uint, status OrderStatus) (*OrderResponse, error) {
	o, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	o.Status = status
	if err := s.repo.Update(o); err != nil {
		logger.Error("Sipariş durumu güncelleme hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	if status == StatusCancelled {
		for _, item := range o.Items {
			if item.VariantID != nil {
				_ = s.productRepo.UpdateVariantStock(*item.VariantID, item.Quantity)
			} else {
				_ = s.productRepo.UpdateStock(item.ProductID, item.Quantity)
			}
		}
	}

	resp := ToOrderResponse(o)
	return &resp, nil
}
