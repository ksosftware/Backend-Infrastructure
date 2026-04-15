package payment

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"testing"

	"backend-template/internal/config"
	"backend-template/internal/modules/cart"
	"backend-template/internal/modules/order"
	"backend-template/internal/modules/product"
	"backend-template/internal/testutil"
)

func setupPaymentService(t *testing.T) (*Service, *order.Service, *cart.Service, *product.Repository) {
	db := testutil.NewTestDB(t,
		&Payment{},
		&order.Order{}, &order.OrderItem{},
		&cart.Cart{}, &cart.CartItem{},
		&product.Product{}, &product.ProductVariant{},
	)

	paymentRepo := NewRepository(db)
	orderRepo := order.NewRepository(db)
	cartRepo := cart.NewRepository(db)
	productRepo := product.NewRepository(db)
	cartSvc := cart.NewService(cartRepo, productRepo)
	orderSvc := order.NewService(orderRepo, cartSvc, productRepo)

	payCfg := &config.PayTRConfig{
		MerchantID:   "TEST_MERCHANT",
		MerchantKey:  "TEST_KEY",
		MerchantSalt: "TEST_SALT",
		BaseURL:      "https://www.paytr.com",
	}

	svc := NewService(paymentRepo, orderSvc, payCfg)
	return svc, orderSvc, cartSvc, productRepo
}

func createPaymentTestOrder(t *testing.T, orderSvc *order.Service, cartSvc *cart.Service, productRepo *product.Repository) *order.OrderResponse {
	t.Helper()
	p := &product.Product{
		Name:       "Ödeme Ürün",
		Slug:       "odeme-urun",
		Price:      100.0,
		Stock:      20,
		CategoryID: 1,
		IsActive:   true,
	}
	productRepo.Create(p)

	cartSvc.AddItem(1, &cart.AddItemRequest{ProductID: p.ID, Quantity: 2})
	resp, err := orderSvc.Create(1, &order.CreateOrderRequest{AddressID: 1})
	if err != nil {
		t.Fatalf("test siparişi oluşturulamadı: %v", err)
	}
	return resp
}

func TestPaymentService_InitPayment(t *testing.T) {
	svc, orderSvc, cartSvc, productRepo := setupPaymentService(t)
	orderResp := createPaymentTestOrder(t, orderSvc, cartSvc, productRepo)

	resp, err := svc.InitPayment(1, &InitPaymentRequest{OrderID: orderResp.ID})
	if err != nil {
		t.Fatalf("InitPayment hatası: %v", err)
	}
	if resp.Token == "" {
		t.Error("token boş olmamalı")
	}
	if resp.IframeURL == "" {
		t.Error("iframe URL boş olmamalı")
	}
}

func TestPaymentService_InitPayment_OrderNotFound(t *testing.T) {
	svc, _, _, _ := setupPaymentService(t)

	_, err := svc.InitPayment(1, &InitPaymentRequest{OrderID: 999})
	if err == nil {
		t.Error("olmayan sipariş için hata bekleniyordu")
	}
}

func TestPaymentService_InitPayment_NotPending(t *testing.T) {
	svc, orderSvc, cartSvc, productRepo := setupPaymentService(t)
	orderResp := createPaymentTestOrder(t, orderSvc, cartSvc, productRepo)

	orderSvc.UpdateStatus(orderResp.ID, order.StatusPaid)

	_, err := svc.InitPayment(1, &InitPaymentRequest{OrderID: orderResp.ID})
	if err == nil {
		t.Error("ödenen sipariş için tekrar ödeme hatası bekleniyordu")
	}
}

func TestPaymentService_HandleCallback_Success(t *testing.T) {
	svc, orderSvc, cartSvc, productRepo := setupPaymentService(t)
	orderResp := createPaymentTestOrder(t, orderSvc, cartSvc, productRepo)

	initResp, _ := svc.InitPayment(1, &InitPaymentRequest{OrderID: orderResp.ID})
	_ = initResp

	p, _ := svc.repo.FindByOrderID(orderResp.ID)

	hash := generateTestHash(svc.payCfg.MerchantKey, p.MerchantOID, svc.payCfg.MerchantSalt, "success", fmt.Sprintf("%.0f", p.Amount*100))

	err := svc.HandleCallback(&PayTRCallbackRequest{
		MerchantOID: p.MerchantOID,
		Status:      "success",
		TotalAmount: fmt.Sprintf("%.0f", p.Amount*100),
		Hash:        hash,
	})
	if err != nil {
		t.Fatalf("HandleCallback hatası: %v", err)
	}

	updated, _ := svc.repo.FindByID(p.ID)
	if updated.Status != PaymentSuccess {
		t.Errorf("beklenen status SUCCESS, gelen %s", updated.Status)
	}
}

func TestPaymentService_HandleCallback_Failed(t *testing.T) {
	svc, orderSvc, cartSvc, productRepo := setupPaymentService(t)
	orderResp := createPaymentTestOrder(t, orderSvc, cartSvc, productRepo)

	svc.InitPayment(1, &InitPaymentRequest{OrderID: orderResp.ID})
	p, _ := svc.repo.FindByOrderID(orderResp.ID)

	hash := generateTestHash(svc.payCfg.MerchantKey, p.MerchantOID, svc.payCfg.MerchantSalt, "failed", fmt.Sprintf("%.0f", p.Amount*100))

	err := svc.HandleCallback(&PayTRCallbackRequest{
		MerchantOID: p.MerchantOID,
		Status:      "failed",
		TotalAmount: fmt.Sprintf("%.0f", p.Amount*100),
		Hash:        hash,
	})
	if err != nil {
		t.Fatalf("HandleCallback hatası: %v", err)
	}

	updated, _ := svc.repo.FindByID(p.ID)
	if updated.Status != PaymentFailed {
		t.Errorf("beklenen status FAILED, gelen %s", updated.Status)
	}
}

func TestPaymentService_HandleCallback_InvalidHash(t *testing.T) {
	svc, orderSvc, cartSvc, productRepo := setupPaymentService(t)
	orderResp := createPaymentTestOrder(t, orderSvc, cartSvc, productRepo)

	svc.InitPayment(1, &InitPaymentRequest{OrderID: orderResp.ID})
	p, _ := svc.repo.FindByOrderID(orderResp.ID)

	err := svc.HandleCallback(&PayTRCallbackRequest{
		MerchantOID: p.MerchantOID,
		Status:      "success",
		TotalAmount: fmt.Sprintf("%.0f", p.Amount*100),
		Hash:        "invalid-hash",
	})
	if err == nil {
		t.Error("geçersiz hash için hata bekleniyordu")
	}
}

func TestPaymentService_GetByOrderID(t *testing.T) {
	svc, orderSvc, cartSvc, productRepo := setupPaymentService(t)
	orderResp := createPaymentTestOrder(t, orderSvc, cartSvc, productRepo)

	svc.InitPayment(1, &InitPaymentRequest{OrderID: orderResp.ID})

	resp, err := svc.GetByOrderID(orderResp.ID)
	if err != nil {
		t.Fatalf("GetByOrderID hatası: %v", err)
	}
	if resp.OrderID != orderResp.ID {
		t.Errorf("beklenen OrderID %d, gelen %d", orderResp.ID, resp.OrderID)
	}
}

func TestPaymentService_GetByOrderID_NotFound(t *testing.T) {
	svc, _, _, _ := setupPaymentService(t)

	_, err := svc.GetByOrderID(999)
	if err == nil {
		t.Error("olmayan ödeme için hata bekleniyordu")
	}
}

func TestToPaymentResponse(t *testing.T) {
	p := &Payment{
		ID:          1,
		OrderID:     1,
		Amount:      100.50,
		Status:      PaymentSuccess,
		MerchantOID: "SP1test",
	}

	resp := ToPaymentResponse(p)
	if resp.ID != 1 {
		t.Errorf("beklenen ID 1, gelen %d", resp.ID)
	}
	if resp.Amount != 100.50 {
		t.Errorf("beklenen amount 100.50, gelen %f", resp.Amount)
	}
}

func TestPaymentService_GeneratePayTRToken(t *testing.T) {
	svc, _, _, _ := setupPaymentService(t)
	token := svc.generatePayTRToken("SP1test", 100.0)
	if token == "" {
		t.Error("token boş olmamalı")
	}
}

func TestPaymentService_VerifyCallback(t *testing.T) {
	svc, _, _, _ := setupPaymentService(t)

	merchantOID := "SP1verify"
	status := "success"
	totalAmount := "10000"

	hash := generateTestHash(svc.payCfg.MerchantKey, merchantOID, svc.payCfg.MerchantSalt, status, totalAmount)

	valid := svc.verifyCallback(&PayTRCallbackRequest{
		MerchantOID: merchantOID,
		Status:      status,
		TotalAmount: totalAmount,
		Hash:        hash,
	})
	if !valid {
		t.Error("geçerli hash doğrulanmalıydı")
	}
}

func TestPaymentService_VerifyCallback_Invalid(t *testing.T) {
	svc, _, _, _ := setupPaymentService(t)

	valid := svc.verifyCallback(&PayTRCallbackRequest{
		MerchantOID: "SP1test",
		Status:      "success",
		TotalAmount: "10000",
		Hash:        "definitely-wrong",
	})
	if valid {
		t.Error("geçersiz hash reddedilmeliydi")
	}
}

func generateTestHash(merchantKey, merchantOID, merchantSalt, status, totalAmount string) string {
	hashStr := fmt.Sprintf("%s%s%s%s", merchantOID, merchantSalt, status, totalAmount)
	mac := hmac.New(sha256.New, []byte(merchantKey))
	mac.Write([]byte(hashStr))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
