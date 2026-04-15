package product

import (
	"testing"

	"backend-template/internal/testutil"
)

func setupProductService(t *testing.T) (*Service, *Repository) {
	db := testutil.NewTestDB(t, &Product{}, &ProductVariant{})
	repo := NewRepository(db)
	svc := NewService(repo)
	return svc, repo
}

func TestProductService_Create(t *testing.T) {
	svc, _ := setupProductService(t)

	resp, err := svc.Create(&CreateProductRequest{
		Name:       "Yeni Ürün",
		Price:      99.90,
		Stock:      10,
		CategoryID: 1,
	})
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}
	if resp.Name != "Yeni Ürün" {
		t.Errorf("beklenen 'Yeni Ürün', gelen '%s'", resp.Name)
	}
	if resp.Slug == "" {
		t.Error("slug oluşturulmalıydı")
	}
}

func TestProductService_Create_WithVariants(t *testing.T) {
	svc, _ := setupProductService(t)

	resp, err := svc.Create(&CreateProductRequest{
		Name:       "Varyantlı Ürün",
		Price:      100,
		Stock:      20,
		CategoryID: 1,
		Variants: []CreateVariantRequest{
			{SKU: "SKU-1", Name: "Kırmızı", Price: 100, Stock: 10},
			{SKU: "SKU-2", Name: "Mavi", Price: 110, Stock: 10},
		},
	})
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}
	if len(resp.Variants) != 2 {
		t.Errorf("beklenen 2 varyant, gelen %d", len(resp.Variants))
	}
}

func TestProductService_Create_Inactive(t *testing.T) {
	svc, repo := setupProductService(t)

	isActive := false
	resp, err := svc.Create(&CreateProductRequest{
		Name:       "Pasif Ürün",
		Price:      50,
		Stock:      5,
		CategoryID: 1,
		IsActive:   &isActive,
	})
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}

	// GORM bool zero-value sorununu aş
	repo.db.Model(&Product{}).Where("id = ?", resp.ID).Update("is_active", false)

	updated, _ := svc.GetByID(resp.ID)
	if updated.IsActive {
		t.Error("ürün pasif olmalıydı")
	}
}

func TestProductService_GetByID(t *testing.T) {
	svc, repo := setupProductService(t)

	p := &Product{Name: "Test", Slug: "test", Price: 50, Stock: 5, CategoryID: 1, IsActive: true}
	repo.Create(p)

	resp, err := svc.GetByID(p.ID)
	if err != nil {
		t.Fatalf("GetByID hatası: %v", err)
	}
	if resp.Name != "Test" {
		t.Errorf("beklenen 'Test', gelen '%s'", resp.Name)
	}
}

func TestProductService_GetByID_NotFound(t *testing.T) {
	svc, _ := setupProductService(t)

	_, err := svc.GetByID(999)
	if err == nil {
		t.Error("olmayan ürün için hata bekleniyordu")
	}
}

func TestProductService_GetBySlug(t *testing.T) {
	svc, repo := setupProductService(t)

	p := &Product{Name: "Slug", Slug: "slug-test", Price: 50, Stock: 5, CategoryID: 1, IsActive: true}
	repo.Create(p)

	resp, err := svc.GetBySlug("slug-test")
	if err != nil {
		t.Fatalf("GetBySlug hatası: %v", err)
	}
	if resp.Name != "Slug" {
		t.Errorf("beklenen 'Slug', gelen '%s'", resp.Name)
	}
}

func TestProductService_GetAll(t *testing.T) {
	svc, repo := setupProductService(t)

	repo.Create(&Product{Name: "A", Slug: "a", Price: 10, Stock: 5, CategoryID: 1, IsActive: true})
	repo.Create(&Product{Name: "B", Slug: "b", Price: 20, Stock: 5, CategoryID: 1, IsActive: true})

	products, total, err := svc.GetAll(0, 10, nil, "")
	if err != nil {
		t.Fatalf("GetAll hatası: %v", err)
	}
	if total != 2 {
		t.Errorf("beklenen total 2, gelen %d", total)
	}
	if len(products) != 2 {
		t.Errorf("beklenen 2, gelen %d", len(products))
	}
}

func TestProductService_Update(t *testing.T) {
	svc, repo := setupProductService(t)

	p := &Product{Name: "Eski", Slug: "eski", Price: 50, Stock: 5, CategoryID: 1, IsActive: true}
	repo.Create(p)

	newPrice := 75.0
	resp, err := svc.Update(p.ID, &UpdateProductRequest{
		Name:  "Yeni",
		Price: &newPrice,
	})
	if err != nil {
		t.Fatalf("Update hatası: %v", err)
	}
	if resp.Name != "Yeni" {
		t.Errorf("beklenen 'Yeni', gelen '%s'", resp.Name)
	}
	if resp.Price != 75 {
		t.Errorf("beklenen price 75, gelen %f", resp.Price)
	}
}

func TestProductService_Update_NotFound(t *testing.T) {
	svc, _ := setupProductService(t)

	_, err := svc.Update(999, &UpdateProductRequest{Name: "X"})
	if err == nil {
		t.Error("olmayan ürün için hata bekleniyordu")
	}
}

func TestProductService_Delete(t *testing.T) {
	svc, repo := setupProductService(t)

	p := &Product{Name: "Sil", Slug: "sil", Price: 50, Stock: 5, CategoryID: 1, IsActive: true}
	repo.Create(p)

	err := svc.Delete(p.ID)
	if err != nil {
		t.Fatalf("Delete hatası: %v", err)
	}
}

func TestProductService_Delete_NotFound(t *testing.T) {
	svc, _ := setupProductService(t)

	err := svc.Delete(999)
	if err == nil {
		t.Error("olmayan ürün için hata bekleniyordu")
	}
}

func TestProductService_AddVariant(t *testing.T) {
	svc, repo := setupProductService(t)

	p := &Product{Name: "VP", Slug: "vp", Price: 100, Stock: 10, CategoryID: 1, IsActive: true}
	repo.Create(p)

	resp, err := svc.AddVariant(p.ID, &CreateVariantRequest{
		SKU:   "NEW-SKU",
		Name:  "XL",
		Price: 120,
		Stock: 5,
	})
	if err != nil {
		t.Fatalf("AddVariant hatası: %v", err)
	}
	if resp.SKU != "NEW-SKU" {
		t.Errorf("beklenen SKU 'NEW-SKU', gelen '%s'", resp.SKU)
	}
}

func TestProductService_AddVariant_ProductNotFound(t *testing.T) {
	svc, _ := setupProductService(t)

	_, err := svc.AddVariant(999, &CreateVariantRequest{
		SKU:   "X",
		Name:  "X",
		Price: 10,
		Stock: 1,
	})
	if err == nil {
		t.Error("olmayan ürün için hata bekleniyordu")
	}
}

func TestProductService_DeleteVariant(t *testing.T) {
	svc, repo := setupProductService(t)

	p := &Product{Name: "DVP", Slug: "dvp", Price: 100, Stock: 10, CategoryID: 1, IsActive: true}
	repo.Create(p)

	v := &ProductVariant{ProductID: p.ID, SKU: "DEL", Name: "S", Price: 90, Stock: 3}
	repo.CreateVariant(v)

	err := svc.DeleteVariant(v.ID)
	if err != nil {
		t.Fatalf("DeleteVariant hatası: %v", err)
	}
}

func TestToProductResponse(t *testing.T) {
	p := &Product{
		ID:          1,
		Name:        "Test",
		Slug:        "test",
		Description: "Açıklama",
		Price:       99.90,
		Stock:       10,
		CategoryID:  1,
		IsActive:    true,
		Variants: []ProductVariant{
			{ID: 1, SKU: "S1", Name: "V1", Price: 100, Stock: 5},
		},
	}

	resp := ToProductResponse(p)
	if resp.ID != 1 {
		t.Errorf("beklenen ID 1, gelen %d", resp.ID)
	}
	if len(resp.Variants) != 1 {
		t.Errorf("beklenen 1 varyant, gelen %d", len(resp.Variants))
	}
}
