package product

import (
	"testing"

	"backend-template/internal/testutil"
)

func setupProductRepo(t *testing.T) *Repository {
	db := testutil.NewTestDB(t, &Product{}, &ProductVariant{})
	return NewRepository(db)
}

func TestProductRepository_Create(t *testing.T) {
	repo := setupProductRepo(t)

	p := &Product{
		Name:       "Test Ürün",
		Slug:       "test-urun",
		Price:      99.90,
		Stock:      10,
		CategoryID: 1,
		IsActive:   true,
	}
	err := repo.Create(p)
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}
	if p.ID == 0 {
		t.Error("ID atanmalıydı")
	}
}

func TestProductRepository_Create_WithVariants(t *testing.T) {
	repo := setupProductRepo(t)

	p := &Product{
		Name:       "Varyantlı",
		Slug:       "varyantli",
		Price:      100,
		Stock:      20,
		CategoryID: 1,
		IsActive:   true,
		Variants: []ProductVariant{
			{SKU: "VAR-1", Name: "Kırmızı", Price: 100, Stock: 10},
			{SKU: "VAR-2", Name: "Mavi", Price: 110, Stock: 10},
		},
	}
	err := repo.Create(p)
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}
	if len(p.Variants) != 2 {
		t.Errorf("beklenen 2 varyant, gelen %d", len(p.Variants))
	}
}

func TestProductRepository_FindByID(t *testing.T) {
	repo := setupProductRepo(t)

	p := &Product{Name: "Bul", Slug: "bul", Price: 50, Stock: 5, CategoryID: 1, IsActive: true}
	repo.Create(p)

	found, err := repo.FindByID(p.ID)
	if err != nil {
		t.Fatalf("FindByID hatası: %v", err)
	}
	if found.Name != "Bul" {
		t.Errorf("beklenen 'Bul', gelen '%s'", found.Name)
	}
}

func TestProductRepository_FindBySlug(t *testing.T) {
	repo := setupProductRepo(t)

	p := &Product{Name: "Slug Ürün", Slug: "slug-urun", Price: 50, Stock: 5, CategoryID: 1, IsActive: true}
	repo.Create(p)

	found, err := repo.FindBySlug("slug-urun")
	if err != nil {
		t.Fatalf("FindBySlug hatası: %v", err)
	}
	if found.Name != "Slug Ürün" {
		t.Errorf("beklenen 'Slug Ürün', gelen '%s'", found.Name)
	}
}

func TestProductRepository_FindAll(t *testing.T) {
	repo := setupProductRepo(t)

	repo.Create(&Product{Name: "Ürün A", Slug: "urun-a", Price: 10, Stock: 5, CategoryID: 1, IsActive: true})
	repo.Create(&Product{Name: "Ürün B", Slug: "urun-b", Price: 20, Stock: 5, CategoryID: 1, IsActive: true})

	products, total, err := repo.FindAll(0, 10, nil, "")
	if err != nil {
		t.Fatalf("FindAll hatası: %v", err)
	}
	if total != 2 {
		t.Errorf("beklenen total 2, gelen %d", total)
	}
	if len(products) != 2 {
		t.Errorf("beklenen 2, gelen %d", len(products))
	}
}

func TestProductRepository_FindAll_WithCategoryFilter(t *testing.T) {
	repo := setupProductRepo(t)

	repo.Create(&Product{Name: "Cat1", Slug: "cat1", Price: 10, Stock: 5, CategoryID: 1, IsActive: true})
	repo.Create(&Product{Name: "Cat2", Slug: "cat2", Price: 20, Stock: 5, CategoryID: 2, IsActive: true})

	catID := uint(1)
	products, total, _ := repo.FindAll(0, 10, &catID, "")
	if total != 1 {
		t.Errorf("beklenen total 1, gelen %d", total)
	}
	if len(products) != 1 {
		t.Errorf("beklenen 1, gelen %d", len(products))
	}
}

func TestProductRepository_Update(t *testing.T) {
	repo := setupProductRepo(t)

	p := &Product{Name: "Eski Ürün", Slug: "eski", Price: 50, Stock: 5, CategoryID: 1, IsActive: true}
	repo.Create(p)

	p.Name = "Yeni Ürün"
	p.Price = 75
	err := repo.Update(p)
	if err != nil {
		t.Fatalf("Update hatası: %v", err)
	}

	found, _ := repo.FindByID(p.ID)
	if found.Name != "Yeni Ürün" {
		t.Errorf("beklenen 'Yeni Ürün', gelen '%s'", found.Name)
	}
	if found.Price != 75 {
		t.Errorf("beklenen price 75, gelen %f", found.Price)
	}
}

func TestProductRepository_Delete(t *testing.T) {
	repo := setupProductRepo(t)

	p := &Product{Name: "Sil", Slug: "sil", Price: 50, Stock: 5, CategoryID: 1, IsActive: true}
	repo.Create(p)

	err := repo.Delete(p.ID)
	if err != nil {
		t.Fatalf("Delete hatası: %v", err)
	}

	_, err = repo.FindByID(p.ID)
	if err == nil {
		t.Error("silinen ürün için hata bekleniyordu")
	}
}

func TestProductRepository_UpdateStock(t *testing.T) {
	repo := setupProductRepo(t)

	p := &Product{Name: "Stok", Slug: "stok", Price: 50, Stock: 10, CategoryID: 1, IsActive: true}
	repo.Create(p)

	err := repo.UpdateStock(p.ID, -3)
	if err != nil {
		t.Fatalf("UpdateStock hatası: %v", err)
	}

	found, _ := repo.FindByID(p.ID)
	if found.Stock != 7 {
		t.Errorf("beklenen stock 7, gelen %d", found.Stock)
	}
}

func TestProductRepository_CreateVariant(t *testing.T) {
	repo := setupProductRepo(t)

	p := &Product{Name: "VarProd", Slug: "varprod", Price: 100, Stock: 10, CategoryID: 1, IsActive: true}
	repo.Create(p)

	v := &ProductVariant{ProductID: p.ID, SKU: "SKU-1", Name: "Large", Price: 120, Stock: 5}
	err := repo.CreateVariant(v)
	if err != nil {
		t.Fatalf("CreateVariant hatası: %v", err)
	}
	if v.ID == 0 {
		t.Error("variant ID atanmalıydı")
	}
}

func TestProductRepository_FindVariantByID(t *testing.T) {
	repo := setupProductRepo(t)

	p := &Product{Name: "VProd", Slug: "vprod", Price: 100, Stock: 10, CategoryID: 1, IsActive: true}
	repo.Create(p)

	v := &ProductVariant{ProductID: p.ID, SKU: "SKU-F", Name: "Small", Price: 90, Stock: 5}
	repo.CreateVariant(v)

	found, err := repo.FindVariantByID(v.ID)
	if err != nil {
		t.Fatalf("FindVariantByID hatası: %v", err)
	}
	if found.SKU != "SKU-F" {
		t.Errorf("beklenen SKU 'SKU-F', gelen '%s'", found.SKU)
	}
}

func TestProductRepository_DeleteVariant(t *testing.T) {
	repo := setupProductRepo(t)

	p := &Product{Name: "DVProd", Slug: "dvprod", Price: 100, Stock: 10, CategoryID: 1, IsActive: true}
	repo.Create(p)

	v := &ProductVariant{ProductID: p.ID, SKU: "SKU-D", Name: "XL", Price: 130, Stock: 5}
	repo.CreateVariant(v)

	err := repo.DeleteVariant(v.ID)
	if err != nil {
		t.Fatalf("DeleteVariant hatası: %v", err)
	}

	_, err = repo.FindVariantByID(v.ID)
	if err == nil {
		t.Error("silinen varyant için hata bekleniyordu")
	}
}

func TestProductRepository_UpdateVariantStock(t *testing.T) {
	repo := setupProductRepo(t)

	p := &Product{Name: "VSProd", Slug: "vsprod", Price: 100, Stock: 10, CategoryID: 1, IsActive: true}
	repo.Create(p)

	v := &ProductVariant{ProductID: p.ID, SKU: "SKU-S", Name: "M", Price: 100, Stock: 10}
	repo.CreateVariant(v)

	err := repo.UpdateVariantStock(v.ID, -2)
	if err != nil {
		t.Fatalf("UpdateVariantStock hatası: %v", err)
	}

	found, _ := repo.FindVariantByID(v.ID)
	if found.Stock != 8 {
		t.Errorf("beklenen stock 8, gelen %d", found.Stock)
	}
}
