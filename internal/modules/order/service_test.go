package order

import (
	"testing"

	"backend-template/internal/modules/cart"
	"backend-template/internal/modules/product"
	"backend-template/internal/testutil"
)

func setupOrderService(t *testing.T) (*Service, *cart.Service, *product.Repository) {
	db := testutil.NewTestDB(t,
		&Order{}, &OrderItem{},
		&cart.Cart{}, &cart.CartItem{},
		&product.Product{}, &product.ProductVariant{},
	)
	orderRepo := NewRepository(db)
	cartRepo := cart.NewRepository(db)
	productRepo := product.NewRepository(db)
	cartSvc := cart.NewService(cartRepo, productRepo)
	svc := NewService(orderRepo, cartSvc, productRepo)
	return svc, cartSvc, productRepo
}

func createOrderTestProduct(t *testing.T, productRepo *product.Repository) *product.Product {
	t.Helper()
	p := &product.Product{
		Name:       "Test Ürün",
		Slug:       "test-urun",
		Price:      50.0,
		Stock:      20,
		CategoryID: 1,
		IsActive:   true,
	}
	if err := productRepo.Create(p); err != nil {
		t.Fatalf("test ürünü oluşturulamadı: %v", err)
	}
	return p
}

func TestOrderService_Create(t *testing.T) {
	svc, cartSvc, productRepo := setupOrderService(t)
	p := createOrderTestProduct(t, productRepo)

	cartSvc.AddItem(1, &cart.AddItemRequest{ProductID: p.ID, Quantity: 2})

	resp, err := svc.Create(1, &CreateOrderRequest{AddressID: 1, Note: "Test sipariş"})
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}
	if resp.Status != StatusPending {
		t.Errorf("beklenen status PENDING, gelen %s", resp.Status)
	}
	if resp.TotalAmount != 100 {
		t.Errorf("beklenen total 100, gelen %f", resp.TotalAmount)
	}
	if len(resp.Items) != 1 {
		t.Errorf("beklenen 1 item, gelen %d", len(resp.Items))
	}

	updated, _ := productRepo.FindByID(p.ID)
	if updated.Stock != 18 {
		t.Errorf("stok düşmeli, beklenen 18, gelen %d", updated.Stock)
	}

	cartResp, _ := cartSvc.GetCart(1)
	if len(cartResp.Items) != 0 {
		t.Error("sipariş sonrası sepet temizlenmeliydi")
	}
}

func TestOrderService_Create_EmptyCart(t *testing.T) {
	svc, _, _ := setupOrderService(t)

	_, err := svc.Create(1, &CreateOrderRequest{AddressID: 1})
	if err == nil {
		t.Error("boş sepet ile sipariş için hata bekleniyordu")
	}
}

func TestOrderService_GetByID(t *testing.T) {
	svc, cartSvc, productRepo := setupOrderService(t)
	p := createOrderTestProduct(t, productRepo)

	cartSvc.AddItem(1, &cart.AddItemRequest{ProductID: p.ID, Quantity: 1})
	createResp, _ := svc.Create(1, &CreateOrderRequest{AddressID: 1})

	resp, err := svc.GetByID(createResp.ID, 1)
	if err != nil {
		t.Fatalf("GetByID hatası: %v", err)
	}
	if resp.ID != createResp.ID {
		t.Errorf("beklenen ID %d, gelen %d", createResp.ID, resp.ID)
	}
}

func TestOrderService_GetByID_WrongUser(t *testing.T) {
	svc, cartSvc, productRepo := setupOrderService(t)
	p := createOrderTestProduct(t, productRepo)

	cartSvc.AddItem(1, &cart.AddItemRequest{ProductID: p.ID, Quantity: 1})
	createResp, _ := svc.Create(1, &CreateOrderRequest{AddressID: 1})

	_, err := svc.GetByID(createResp.ID, 999)
	if err == nil {
		t.Error("başka kullanıcının siparişi için hata bekleniyordu")
	}
}

func TestOrderService_GetByID_NotFound(t *testing.T) {
	svc, _, _ := setupOrderService(t)

	_, err := svc.GetByID(999, 1)
	if err == nil {
		t.Error("olmayan sipariş için hata bekleniyordu")
	}
}

func TestOrderService_GetUserOrders(t *testing.T) {
	svc, cartSvc, productRepo := setupOrderService(t)

	for i := 0; i < 3; i++ {
		p := &product.Product{
			Name:       "Ürün" + string(rune('A'+i)),
			Slug:       "urun-" + string(rune('a'+i)),
			Price:      float64(50 + i*10),
			Stock:      20,
			CategoryID: 1,
			IsActive:   true,
		}
		productRepo.Create(p)
		cartSvc.AddItem(1, &cart.AddItemRequest{ProductID: p.ID, Quantity: 1})
		svc.Create(1, &CreateOrderRequest{AddressID: 1})
	}

	orders, total, err := svc.GetUserOrders(1, 0, 10)
	if err != nil {
		t.Fatalf("GetUserOrders hatası: %v", err)
	}
	if total != 3 {
		t.Errorf("beklenen total 3, gelen %d", total)
	}
	if len(orders) != 3 {
		t.Errorf("beklenen 3, gelen %d", len(orders))
	}
}

func TestOrderService_GetAllOrders(t *testing.T) {
	svc, cartSvc, productRepo := setupOrderService(t)
	p := createOrderTestProduct(t, productRepo)

	cartSvc.AddItem(1, &cart.AddItemRequest{ProductID: p.ID, Quantity: 1})
	svc.Create(1, &CreateOrderRequest{AddressID: 1})

	p2 := &product.Product{Name: "Ürün B", Slug: "urun-b", Price: 30, Stock: 10, CategoryID: 1, IsActive: true}
	productRepo.Create(p2)
	cartSvc.AddItem(2, &cart.AddItemRequest{ProductID: p2.ID, Quantity: 1})
	svc.Create(2, &CreateOrderRequest{AddressID: 2})

	orders, total, err := svc.GetAllOrders(0, 10, nil)
	if err != nil {
		t.Fatalf("GetAllOrders hatası: %v", err)
	}
	if total != 2 {
		t.Errorf("beklenen total 2, gelen %d", total)
	}
	if len(orders) != 2 {
		t.Errorf("beklenen 2, gelen %d", len(orders))
	}
}

func TestOrderService_UpdateStatus(t *testing.T) {
	svc, cartSvc, productRepo := setupOrderService(t)
	p := createOrderTestProduct(t, productRepo)

	cartSvc.AddItem(1, &cart.AddItemRequest{ProductID: p.ID, Quantity: 2})
	createResp, _ := svc.Create(1, &CreateOrderRequest{AddressID: 1})

	resp, err := svc.UpdateStatus(createResp.ID, StatusPaid)
	if err != nil {
		t.Fatalf("UpdateStatus hatası: %v", err)
	}
	if resp.Status != StatusPaid {
		t.Errorf("beklenen status PAID, gelen %s", resp.Status)
	}
}

func TestOrderService_UpdateStatus_Cancel_RestoresStock(t *testing.T) {
	svc, cartSvc, productRepo := setupOrderService(t)
	p := createOrderTestProduct(t, productRepo)

	cartSvc.AddItem(1, &cart.AddItemRequest{ProductID: p.ID, Quantity: 5})
	createResp, _ := svc.Create(1, &CreateOrderRequest{AddressID: 1})

	afterOrder, _ := productRepo.FindByID(p.ID)
	if afterOrder.Stock != 15 {
		t.Errorf("sipariş sonrası stok 15 olmalı, gelen %d", afterOrder.Stock)
	}

	_, err := svc.UpdateStatus(createResp.ID, StatusCancelled)
	if err != nil {
		t.Fatalf("UpdateStatus hatası: %v", err)
	}

	restored, _ := productRepo.FindByID(p.ID)
	if restored.Stock != 20 {
		t.Errorf("iptal sonrası stok 20 olmalı, gelen %d", restored.Stock)
	}
}

func TestOrderService_UpdateStatus_NotFound(t *testing.T) {
	svc, _, _ := setupOrderService(t)

	_, err := svc.UpdateStatus(999, StatusPaid)
	if err == nil {
		t.Error("olmayan sipariş için hata bekleniyordu")
	}
}

func TestToOrderResponse(t *testing.T) {
	o := &Order{
		ID:          1,
		UserID:      1,
		Status:      StatusPending,
		TotalAmount: 150,
		AddressID:   1,
		Note:        "Test",
		Items: []OrderItem{
			{ID: 1, ProductID: 1, Name: "Ürün", Price: 50, Quantity: 3},
		},
	}

	resp := ToOrderResponse(o)
	if resp.ID != 1 {
		t.Errorf("beklenen ID 1, gelen %d", resp.ID)
	}
	if len(resp.Items) != 1 {
		t.Errorf("beklenen 1 item, gelen %d", len(resp.Items))
	}
	if resp.Items[0].Subtotal != 150 {
		t.Errorf("beklenen subtotal 150, gelen %f", resp.Items[0].Subtotal)
	}
}
