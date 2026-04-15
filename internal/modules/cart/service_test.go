package cart

import (
	"testing"

	"backend-template/internal/modules/product"
	"backend-template/internal/testutil"
)

func setupCartService(t *testing.T) (*Service, *product.Repository) {
	db := testutil.NewTestDB(t, &Cart{}, &CartItem{}, &product.Product{}, &product.ProductVariant{})
	cartRepo := NewRepository(db)
	productRepo := product.NewRepository(db)
	svc := NewService(cartRepo, productRepo)
	return svc, productRepo
}

func createTestProduct(t *testing.T, productRepo *product.Repository) *product.Product {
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

func TestCartService_GetCart_Empty(t *testing.T) {
	svc, _ := setupCartService(t)

	resp, err := svc.GetCart(1)
	if err != nil {
		t.Fatalf("GetCart hatası: %v", err)
	}
	if resp.UserID != 1 {
		t.Errorf("beklenen UserID 1, gelen %d", resp.UserID)
	}
	if len(resp.Items) != 0 {
		t.Errorf("boş sepette 0 item bekleniyor, gelen %d", len(resp.Items))
	}
	if resp.TotalPrice != 0 {
		t.Errorf("boş sepette total 0 bekleniyor, gelen %f", resp.TotalPrice)
	}
}

func TestCartService_AddItem(t *testing.T) {
	svc, productRepo := setupCartService(t)
	p := createTestProduct(t, productRepo)

	resp, err := svc.AddItem(1, &AddItemRequest{
		ProductID: p.ID,
		Quantity:  2,
	})
	if err != nil {
		t.Fatalf("AddItem hatası: %v", err)
	}
	if len(resp.Items) != 1 {
		t.Errorf("beklenen 1 item, gelen %d", len(resp.Items))
	}
	if resp.Items[0].Quantity != 2 {
		t.Errorf("beklenen quantity 2, gelen %d", resp.Items[0].Quantity)
	}
	if resp.TotalPrice != 100 {
		t.Errorf("beklenen total 100, gelen %f", resp.TotalPrice)
	}
}

func TestCartService_AddItem_IncrementExisting(t *testing.T) {
	svc, productRepo := setupCartService(t)
	p := createTestProduct(t, productRepo)

	svc.AddItem(1, &AddItemRequest{ProductID: p.ID, Quantity: 2})
	resp, err := svc.AddItem(1, &AddItemRequest{ProductID: p.ID, Quantity: 3})
	if err != nil {
		t.Fatalf("AddItem hatası: %v", err)
	}
	if len(resp.Items) != 1 {
		t.Errorf("aynı ürün birleşmeli, beklenen 1 item, gelen %d", len(resp.Items))
	}
	if resp.Items[0].Quantity != 5 {
		t.Errorf("beklenen quantity 5, gelen %d", resp.Items[0].Quantity)
	}
}

func TestCartService_AddItem_ProductNotFound(t *testing.T) {
	svc, _ := setupCartService(t)

	_, err := svc.AddItem(1, &AddItemRequest{ProductID: 999, Quantity: 1})
	if err == nil {
		t.Error("olmayan ürün için hata bekleniyordu")
	}
}

func TestCartService_AddItem_InsufficientStock(t *testing.T) {
	svc, productRepo := setupCartService(t)
	p := createTestProduct(t, productRepo)

	_, err := svc.AddItem(1, &AddItemRequest{ProductID: p.ID, Quantity: 999})
	if err == nil {
		t.Error("yetersiz stok için hata bekleniyordu")
	}
}

func TestCartService_RemoveItem(t *testing.T) {
	svc, productRepo := setupCartService(t)
	p := createTestProduct(t, productRepo)

	addResp, _ := svc.AddItem(1, &AddItemRequest{ProductID: p.ID, Quantity: 2})

	resp, err := svc.RemoveItem(1, addResp.Items[0].ID)
	if err != nil {
		t.Fatalf("RemoveItem hatası: %v", err)
	}
	if len(resp.Items) != 0 {
		t.Errorf("item kaldırıldıktan sonra 0 bekleniyor, gelen %d", len(resp.Items))
	}
}

func TestCartService_RemoveItem_CartNotFound(t *testing.T) {
	svc, _ := setupCartService(t)

	_, err := svc.RemoveItem(999, 1)
	if err == nil {
		t.Error("olmayan sepet için hata bekleniyordu")
	}
}

func TestCartService_ClearCart(t *testing.T) {
	svc, productRepo := setupCartService(t)
	p := createTestProduct(t, productRepo)

	svc.AddItem(1, &AddItemRequest{ProductID: p.ID, Quantity: 2})

	err := svc.ClearCart(1)
	if err != nil {
		t.Fatalf("ClearCart hatası: %v", err)
	}

	resp, _ := svc.GetCart(1)
	if len(resp.Items) != 0 {
		t.Errorf("sepet temizlendikten sonra 0 bekleniyor, gelen %d", len(resp.Items))
	}
}

func TestCartService_ClearCart_NoCart(t *testing.T) {
	svc, _ := setupCartService(t)

	err := svc.ClearCart(999)
	if err == nil {
		t.Error("olmayan sepet için hata bekleniyordu")
	}
}

func TestCartService_AddItem_WithVariant(t *testing.T) {
	svc, productRepo := setupCartService(t)
	p := createTestProduct(t, productRepo)

	v := &product.ProductVariant{
		ProductID: p.ID,
		SKU:       "VAR-1",
		Name:      "Kırmızı",
		Price:     60.0,
		Stock:     10,
	}
	productRepo.CreateVariant(v)

	resp, err := svc.AddItem(1, &AddItemRequest{
		ProductID: p.ID,
		VariantID: &v.ID,
		Quantity:  1,
	})
	if err != nil {
		t.Fatalf("AddItem hatası: %v", err)
	}
	if len(resp.Items) != 1 {
		t.Errorf("beklenen 1 item, gelen %d", len(resp.Items))
	}
	if resp.Items[0].VariantName != "Kırmızı" {
		t.Errorf("beklenen variant name 'Kırmızı', gelen '%s'", resp.Items[0].VariantName)
	}
	if resp.Items[0].Price != 60 {
		t.Errorf("variant fiyatı kullanılmalı, beklenen 60, gelen %f", resp.Items[0].Price)
	}
}
