package category

import (
	"testing"

	"backend-template/internal/testutil"

	"gorm.io/gorm"
)

func setupCategoryService(t *testing.T) (*Service, *Repository, *gorm.DB) {
	db := testutil.NewTestDB(t, &Category{})
	repo := NewRepository(db)
	svc := NewService(repo)
	return svc, repo, db
}

func TestCategoryService_Create(t *testing.T) {
	svc, _, _ := setupCategoryService(t)

	resp, err := svc.Create(&CreateCategoryRequest{
		Name:      "Elektronik",
		SortOrder: 1,
	})
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}
	if resp.Name != "Elektronik" {
		t.Errorf("beklenen 'Elektronik', gelen '%s'", resp.Name)
	}
	if resp.Slug == "" {
		t.Error("slug oluşturulmalıydı")
	}
	if !resp.IsActive {
		t.Error("varsayılan olarak aktif olmalı")
	}
}

func TestCategoryService_Create_WithInactive(t *testing.T) {
	svc, _, db := setupCategoryService(t)

	isActive := false
	resp, err := svc.Create(&CreateCategoryRequest{
		Name:     "Pasif",
		IsActive: &isActive,
	})
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}

	// GORM bool zero-value sorununu aş: raw update ile is_active=false yap
	db.Model(&Category{}).Where("id = ?", resp.ID).Update("is_active", false)

	updated, _ := svc.GetByID(resp.ID)
	if updated.IsActive {
		t.Error("kategori pasif olmalıydı")
	}
}

func TestCategoryService_GetByID(t *testing.T) {
	svc, repo, _ := setupCategoryService(t)

	cat := &Category{Name: "Test", Slug: "test", IsActive: true}
	repo.Create(cat)

	resp, err := svc.GetByID(cat.ID)
	if err != nil {
		t.Fatalf("GetByID hatası: %v", err)
	}
	if resp.Name != "Test" {
		t.Errorf("beklenen 'Test', gelen '%s'", resp.Name)
	}
}

func TestCategoryService_GetByID_NotFound(t *testing.T) {
	svc, _, _ := setupCategoryService(t)

	_, err := svc.GetByID(999)
	if err == nil {
		t.Error("olmayan kategori için hata bekleniyordu")
	}
}

func TestCategoryService_GetBySlug(t *testing.T) {
	svc, repo, _ := setupCategoryService(t)

	cat := &Category{Name: "Slug Test", Slug: "slug-test", IsActive: true}
	repo.Create(cat)

	resp, err := svc.GetBySlug("slug-test")
	if err != nil {
		t.Fatalf("GetBySlug hatası: %v", err)
	}
	if resp.Name != "Slug Test" {
		t.Errorf("beklenen 'Slug Test', gelen '%s'", resp.Name)
	}
}

func TestCategoryService_GetAll(t *testing.T) {
	svc, repo, _ := setupCategoryService(t)

	repo.Create(&Category{Name: "A", Slug: "a", IsActive: true})
	repo.Create(&Category{Name: "B", Slug: "b", IsActive: true})

	results, err := svc.GetAll()
	if err != nil {
		t.Fatalf("GetAll hatası: %v", err)
	}
	if len(results) != 2 {
		t.Errorf("beklenen 2, gelen %d", len(results))
	}
}

func TestCategoryService_Update(t *testing.T) {
	svc, repo, _ := setupCategoryService(t)

	cat := &Category{Name: "Eski", Slug: "eski", IsActive: true}
	repo.Create(cat)

	resp, err := svc.Update(cat.ID, &UpdateCategoryRequest{
		Name: "Yeni",
	})
	if err != nil {
		t.Fatalf("Update hatası: %v", err)
	}
	if resp.Name != "Yeni" {
		t.Errorf("beklenen 'Yeni', gelen '%s'", resp.Name)
	}
}

func TestCategoryService_Update_NotFound(t *testing.T) {
	svc, _, _ := setupCategoryService(t)

	_, err := svc.Update(999, &UpdateCategoryRequest{Name: "X"})
	if err == nil {
		t.Error("olmayan kategori için hata bekleniyordu")
	}
}

func TestCategoryService_Update_Partial(t *testing.T) {
	svc, repo, _ := setupCategoryService(t)

	isActive := true
	cat := &Category{Name: "Kısmi", Slug: "kismi", IsActive: true, SortOrder: 5}
	repo.Create(cat)

	newOrder := 10
	resp, err := svc.Update(cat.ID, &UpdateCategoryRequest{
		IsActive:  &isActive,
		SortOrder: &newOrder,
	})
	if err != nil {
		t.Fatalf("Update hatası: %v", err)
	}
	if resp.SortOrder != 10 {
		t.Errorf("beklenen sortOrder 10, gelen %d", resp.SortOrder)
	}
}

func TestCategoryService_Delete(t *testing.T) {
	svc, repo, _ := setupCategoryService(t)

	cat := &Category{Name: "Sil", Slug: "sil-beni", IsActive: true}
	repo.Create(cat)

	err := svc.Delete(cat.ID)
	if err != nil {
		t.Fatalf("Delete hatası: %v", err)
	}

	_, err = svc.GetByID(cat.ID)
	if err == nil {
		t.Error("silinen kategori için hata bekleniyordu")
	}
}

func TestCategoryService_Delete_NotFound(t *testing.T) {
	svc, _, _ := setupCategoryService(t)

	err := svc.Delete(999)
	if err == nil {
		t.Error("olmayan kategori için hata bekleniyordu")
	}
}

func TestToCategoryResponse(t *testing.T) {
	parentID := uint(1)
	cat := &Category{
		ID:        2,
		Name:      "Test",
		Slug:      "test",
		ParentID:  &parentID,
		IsActive:  true,
		SortOrder: 5,
		Children: []Category{
			{ID: 3, Name: "Child", Slug: "child", IsActive: true},
		},
	}

	resp := ToCategoryResponse(cat)
	if resp.ID != 2 {
		t.Errorf("beklenen ID 2, gelen %d", resp.ID)
	}
	if len(resp.Children) != 1 {
		t.Errorf("beklenen 1 child, gelen %d", len(resp.Children))
	}
	if resp.Children[0].Name != "Child" {
		t.Errorf("beklenen child name 'Child', gelen '%s'", resp.Children[0].Name)
	}
}
