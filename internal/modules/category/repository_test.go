package category

import (
	"testing"

	"backend-template/internal/testutil"
)

func setupCategoryRepo(t *testing.T) *Repository {
	db := testutil.NewTestDB(t, &Category{})
	return NewRepository(db)
}

func TestCategoryRepository_Create(t *testing.T) {
	repo := setupCategoryRepo(t)

	cat := &Category{Name: "Elektronik", Slug: "elektronik", IsActive: true}
	err := repo.Create(cat)
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}
	if cat.ID == 0 {
		t.Error("ID atanmalıydı")
	}
}

func TestCategoryRepository_FindByID(t *testing.T) {
	repo := setupCategoryRepo(t)

	cat := &Category{Name: "Giyim", Slug: "giyim", IsActive: true}
	repo.Create(cat)

	found, err := repo.FindByID(cat.ID)
	if err != nil {
		t.Fatalf("FindByID hatası: %v", err)
	}
	if found.Name != "Giyim" {
		t.Errorf("beklenen 'Giyim', gelen '%s'", found.Name)
	}
}

func TestCategoryRepository_FindByID_NotFound(t *testing.T) {
	repo := setupCategoryRepo(t)

	_, err := repo.FindByID(999)
	if err == nil {
		t.Error("olmayan ID için hata bekleniyordu")
	}
}

func TestCategoryRepository_FindBySlug(t *testing.T) {
	repo := setupCategoryRepo(t)

	cat := &Category{Name: "Ayakkabı", Slug: "ayakkabi", IsActive: true}
	repo.Create(cat)

	found, err := repo.FindBySlug("ayakkabi")
	if err != nil {
		t.Fatalf("FindBySlug hatası: %v", err)
	}
	if found.Name != "Ayakkabı" {
		t.Errorf("beklenen 'Ayakkabı', gelen '%s'", found.Name)
	}
}

func TestCategoryRepository_FindBySlug_NotFound(t *testing.T) {
	repo := setupCategoryRepo(t)

	_, err := repo.FindBySlug("nonexistent")
	if err == nil {
		t.Error("olmayan slug için hata bekleniyordu")
	}
}

func TestCategoryRepository_FindAll(t *testing.T) {
	repo := setupCategoryRepo(t)

	repo.Create(&Category{Name: "A", Slug: "a", IsActive: true, SortOrder: 2})
	repo.Create(&Category{Name: "B", Slug: "b", IsActive: true, SortOrder: 1})

	categories, err := repo.FindAll()
	if err != nil {
		t.Fatalf("FindAll hatası: %v", err)
	}
	if len(categories) != 2 {
		t.Errorf("beklenen 2 kategori, gelen %d", len(categories))
	}
	if categories[0].Name != "B" {
		t.Errorf("sort_order sırasına göre B önce gelmeli, gelen '%s'", categories[0].Name)
	}
}

func TestCategoryRepository_FindAll_WithChildren(t *testing.T) {
	repo := setupCategoryRepo(t)

	parent := &Category{Name: "Parent", Slug: "parent", IsActive: true}
	repo.Create(parent)

	child := &Category{Name: "Child", Slug: "child", ParentID: &parent.ID, IsActive: true}
	repo.Create(child)

	categories, _ := repo.FindAll()
	if len(categories) != 1 {
		t.Errorf("sadece parent kategoriler gelmeli, gelen %d", len(categories))
	}
	if len(categories[0].Children) != 1 {
		t.Errorf("1 child bekleniyor, gelen %d", len(categories[0].Children))
	}
}

func TestCategoryRepository_Update(t *testing.T) {
	repo := setupCategoryRepo(t)

	cat := &Category{Name: "Eski", Slug: "eski", IsActive: true}
	repo.Create(cat)

	cat.Name = "Yeni"
	cat.Slug = "yeni"
	err := repo.Update(cat)
	if err != nil {
		t.Fatalf("Update hatası: %v", err)
	}

	found, _ := repo.FindByID(cat.ID)
	if found.Name != "Yeni" {
		t.Errorf("beklenen 'Yeni', gelen '%s'", found.Name)
	}
}

func TestCategoryRepository_Delete(t *testing.T) {
	repo := setupCategoryRepo(t)

	cat := &Category{Name: "Sil", Slug: "sil", IsActive: true}
	repo.Create(cat)

	err := repo.Delete(cat.ID)
	if err != nil {
		t.Fatalf("Delete hatası: %v", err)
	}

	_, err = repo.FindByID(cat.ID)
	if err == nil {
		t.Error("silinen kategori için hata bekleniyordu")
	}
}

func TestCategoryRepository_ExistsBySlug(t *testing.T) {
	repo := setupCategoryRepo(t)

	repo.Create(&Category{Name: "Var", Slug: "var-olan", IsActive: true})

	exists, err := repo.ExistsBySlug("var-olan")
	if err != nil {
		t.Fatalf("ExistsBySlug hatası: %v", err)
	}
	if !exists {
		t.Error("slug mevcut olmalıydı")
	}
}

func TestCategoryRepository_ExistsBySlug_NotExists(t *testing.T) {
	repo := setupCategoryRepo(t)

	exists, err := repo.ExistsBySlug("yok")
	if err != nil {
		t.Fatalf("ExistsBySlug hatası: %v", err)
	}
	if exists {
		t.Error("slug mevcut olmamalıydı")
	}
}
