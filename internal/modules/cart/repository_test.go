package cart

import (
	"testing"

	"backend-template/internal/testutil"
)

func setupCartRepo(t *testing.T) *Repository {
	db := testutil.NewTestDB(t, &Cart{}, &CartItem{})
	return NewRepository(db)
}

func TestCartRepository_FindOrCreateByUserID_Create(t *testing.T) {
	repo := setupCartRepo(t)

	c, err := repo.FindOrCreateByUserID(1)
	if err != nil {
		t.Fatalf("FindOrCreateByUserID hatası: %v", err)
	}
	if c.ID == 0 {
		t.Error("cart ID atanmalıydı")
	}
	if c.UserID != 1 {
		t.Errorf("beklenen UserID 1, gelen %d", c.UserID)
	}
}

func TestCartRepository_FindOrCreateByUserID_Existing(t *testing.T) {
	repo := setupCartRepo(t)

	first, _ := repo.FindOrCreateByUserID(1)
	second, _ := repo.FindOrCreateByUserID(1)

	if first.ID != second.ID {
		t.Errorf("aynı kullanıcı için aynı sepet dönmeli, first=%d second=%d", first.ID, second.ID)
	}
}

func TestCartRepository_FindByUserID(t *testing.T) {
	repo := setupCartRepo(t)

	repo.FindOrCreateByUserID(1)

	c, err := repo.FindByUserID(1)
	if err != nil {
		t.Fatalf("FindByUserID hatası: %v", err)
	}
	if c.UserID != 1 {
		t.Errorf("beklenen UserID 1, gelen %d", c.UserID)
	}
}

func TestCartRepository_FindByUserID_NotFound(t *testing.T) {
	repo := setupCartRepo(t)

	_, err := repo.FindByUserID(999)
	if err == nil {
		t.Error("olmayan sepet için hata bekleniyordu")
	}
}

func TestCartRepository_AddItem(t *testing.T) {
	repo := setupCartRepo(t)

	c, _ := repo.FindOrCreateByUserID(1)

	item := &CartItem{CartID: c.ID, ProductID: 10, Quantity: 2}
	err := repo.AddItem(item)
	if err != nil {
		t.Fatalf("AddItem hatası: %v", err)
	}
	if item.ID == 0 {
		t.Error("item ID atanmalıydı")
	}
}

func TestCartRepository_FindItem(t *testing.T) {
	repo := setupCartRepo(t)

	c, _ := repo.FindOrCreateByUserID(1)
	repo.AddItem(&CartItem{CartID: c.ID, ProductID: 10, Quantity: 1})

	item, err := repo.FindItem(c.ID, 10, nil)
	if err != nil {
		t.Fatalf("FindItem hatası: %v", err)
	}
	if item.ProductID != 10 {
		t.Errorf("beklenen ProductID 10, gelen %d", item.ProductID)
	}
}

func TestCartRepository_FindItem_WithVariant(t *testing.T) {
	repo := setupCartRepo(t)

	c, _ := repo.FindOrCreateByUserID(1)
	variantID := uint(5)
	repo.AddItem(&CartItem{CartID: c.ID, ProductID: 10, VariantID: &variantID, Quantity: 1})

	item, err := repo.FindItem(c.ID, 10, &variantID)
	if err != nil {
		t.Fatalf("FindItem hatası: %v", err)
	}
	if item.VariantID == nil || *item.VariantID != 5 {
		t.Error("beklenen VariantID 5")
	}
}

func TestCartRepository_UpdateItem(t *testing.T) {
	repo := setupCartRepo(t)

	c, _ := repo.FindOrCreateByUserID(1)
	item := &CartItem{CartID: c.ID, ProductID: 10, Quantity: 1}
	repo.AddItem(item)

	item.Quantity = 5
	err := repo.UpdateItem(item)
	if err != nil {
		t.Fatalf("UpdateItem hatası: %v", err)
	}

	found, _ := repo.FindItem(c.ID, 10, nil)
	if found.Quantity != 5 {
		t.Errorf("beklenen quantity 5, gelen %d", found.Quantity)
	}
}

func TestCartRepository_DeleteItem(t *testing.T) {
	repo := setupCartRepo(t)

	c, _ := repo.FindOrCreateByUserID(1)
	item := &CartItem{CartID: c.ID, ProductID: 10, Quantity: 1}
	repo.AddItem(item)

	err := repo.DeleteItem(item.ID, c.ID)
	if err != nil {
		t.Fatalf("DeleteItem hatası: %v", err)
	}

	_, err = repo.FindItem(c.ID, 10, nil)
	if err == nil {
		t.Error("silinen item için hata bekleniyordu")
	}
}

func TestCartRepository_ClearCart(t *testing.T) {
	repo := setupCartRepo(t)

	c, _ := repo.FindOrCreateByUserID(1)
	repo.AddItem(&CartItem{CartID: c.ID, ProductID: 10, Quantity: 1})
	repo.AddItem(&CartItem{CartID: c.ID, ProductID: 20, Quantity: 2})

	err := repo.ClearCart(c.ID)
	if err != nil {
		t.Fatalf("ClearCart hatası: %v", err)
	}

	items, _ := repo.GetCartItems(c.ID)
	if len(items) != 0 {
		t.Errorf("sepet boş olmalıydı, %d item var", len(items))
	}
}

func TestCartRepository_GetCartItems(t *testing.T) {
	repo := setupCartRepo(t)

	c, _ := repo.FindOrCreateByUserID(1)
	repo.AddItem(&CartItem{CartID: c.ID, ProductID: 10, Quantity: 1})
	repo.AddItem(&CartItem{CartID: c.ID, ProductID: 20, Quantity: 3})

	items, err := repo.GetCartItems(c.ID)
	if err != nil {
		t.Fatalf("GetCartItems hatası: %v", err)
	}
	if len(items) != 2 {
		t.Errorf("beklenen 2 item, gelen %d", len(items))
	}
}
