package payment

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"backend-template/internal/config"
	"backend-template/internal/modules/order"
	apperr "backend-template/internal/shared/errors"
	"backend-template/pkg/logger"

	"github.com/google/uuid"
)

type Service struct {
	repo     *Repository
	orderSvc *order.Service
	payCfg   *config.PayTRConfig
}

func NewService(repo *Repository, orderSvc *order.Service, payCfg *config.PayTRConfig) *Service {
	return &Service{
		repo:     repo,
		orderSvc: orderSvc,
		payCfg:   payCfg,
	}
}

func (s *Service) InitPayment(userID uint, req *InitPaymentRequest) (*PayTRTokenResponse, error) {
	o, err := s.orderSvc.GetByID(req.OrderID, userID)
	if err != nil {
		return nil, err
	}

	if o.Status != order.StatusPending {
		return nil, apperr.New(400, "Bu sipariş için ödeme başlatılamaz")
	}

	merchantOID := fmt.Sprintf("SP%d%s", req.OrderID, uuid.New().String()[:8])

	p := &Payment{
		OrderID:     req.OrderID,
		Amount:      o.TotalAmount,
		Status:      PaymentPending,
		MerchantOID: merchantOID,
	}

	if err := s.repo.Create(p); err != nil {
		logger.Error("Ödeme kaydı oluşturma hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	token := s.generatePayTRToken(merchantOID, o.TotalAmount)

	return &PayTRTokenResponse{
		Token:     token,
		IframeURL: fmt.Sprintf("%s/odeme/guvenli/%s", s.payCfg.BaseURL, token),
	}, nil
}

func (s *Service) HandleCallback(req *PayTRCallbackRequest) error {
	if !s.verifyCallback(req) {
		logger.Warn("PayTR callback doğrulama başarısız", "merchant_oid", req.MerchantOID)
		return apperr.ErrUnauthorized
	}

	p, err := s.repo.FindByMerchantOID(req.MerchantOID)
	if err != nil {
		logger.Error("Ödeme bulunamadı", "merchant_oid", req.MerchantOID)
		return apperr.ErrNotFound
	}

	now := time.Now()
	p.TransactionDate = &now

	if req.Status == "success" {
		p.Status = PaymentSuccess
		if err := s.repo.Update(p); err != nil {
			return apperr.ErrInternalServer
		}

		if _, err := s.orderSvc.UpdateStatus(p.OrderID, order.StatusPaid); err != nil {
			logger.Error("Sipariş durumu güncelleme hatası", "error", err)
		}
	} else {
		p.Status = PaymentFailed
		if err := s.repo.Update(p); err != nil {
			return apperr.ErrInternalServer
		}

		if _, err := s.orderSvc.UpdateStatus(p.OrderID, order.StatusFailed); err != nil {
			logger.Error("Sipariş durumu güncelleme hatası", "error", err)
		}
	}

	return nil
}

func (s *Service) GetByOrderID(orderID uint) (*PaymentResponse, error) {
	p, err := s.repo.FindByOrderID(orderID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	resp := ToPaymentResponse(p)
	return &resp, nil
}

func (s *Service) generatePayTRToken(merchantOID string, amount float64) string {
	hashStr := fmt.Sprintf("%s%s%s%.0f",
		s.payCfg.MerchantID,
		merchantOID,
		s.payCfg.MerchantSalt,
		amount*100,
	)

	mac := hmac.New(sha256.New, []byte(s.payCfg.MerchantKey))
	mac.Write([]byte(hashStr))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Service) verifyCallback(req *PayTRCallbackRequest) bool {
	hashStr := fmt.Sprintf("%s%s%s%s",
		req.MerchantOID,
		s.payCfg.MerchantSalt,
		req.Status,
		req.TotalAmount,
	)

	mac := hmac.New(sha256.New, []byte(s.payCfg.MerchantKey))
	mac.Write([]byte(hashStr))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(req.Hash))
}
