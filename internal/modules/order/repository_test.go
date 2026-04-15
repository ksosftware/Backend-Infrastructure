package order

import (
	"testing"

	"backend-template/internal/testutil"
)

func setupOrderRepo(t *testing.T) *Repository {
	db := testutil.NewTestDB(t, &Order{}, &OrderItem{})
	return NewRepository(db)
}

func TestOrderRepository_Create(t *testing.T) {
	repo := setupOrderRepo(t)

	o := &Order{
		UserID:      1,
		Status:      StatusPending,
		TotalAmount: 150,
		AddressID:   1,
		Items: []OrderItem{
			{ProductID: 1, Name: "Ürün A", Price: 50, Quantity: 2},
			{ProductID: 2, Name: "Ürün B", Price: 50, Quantity: 1},
		},
	}

	err := repo.Create(o)
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}
	if o.ID == 0 {
		t.Error("order ID atanmalıydı")
	}
}

func TestOrderRepository_FindByID(t *testing.T) {
	repo := setupOrderRepo(t)

	o := &Order{UserID: 1, Status: StatusPending, TotalAmount: 100, AddressID: 1,
		Items: []OrderItem{{ProductID: 1, Name: "Ürün", Price: 100, Quantity: 1}}}
	repo.Create(o)

	found, err := repo.FindByID(o.ID)
	if err != nil {
		t.Fatalf("FindByID hatası: %v", err)
	}
	if found.TotalAmount != 100 {
		t.Errorf("beklenen total 100, gelen %f", found.TotalAmount)
	}
	if len(found.Items) != 1 {
		t.Errorf("beklenen 1 item, gelen %d", len(found.Items))
	}
}

func TestOrderRepository_FindByID_NotFound(t *testing.T) {
	repo := setupOrderRepo(t)

	_, err := repo.FindByID(999)
	if err == nil {
		t.Error("olmayan sipariş için hata bekleniyordu")
	}
}

func TestOrderRepository_FindByUserID(t *testing.T) {
	repo := setupOrderRepo(t)

	for i := 0; i < 3; i++ {
		repo.Create(&Order{UserID: 1, Status: StatusPending, TotalAmount: 50, AddressID: 1})
	}
	repo.Create(&Order{UserID: 2, Status: StatusPending, TotalAmount: 50, AddressID: 1})

	orders, total, err := repo.FindByUserID(1, 0, 10)
	if err != nil {
		t.Fatalf("FindByUserID hatası: %v", err)
	}
	if total != 3 {
		t.Errorf("beklenen total 3, gelen %d", total)
	}
	if len(orders) != 3 {
		t.Errorf("beklenen 3, gelen %d", len(orders))
	}
}

func TestOrderRepository_FindAll(t *testing.T) {
	repo := setupOrderRepo(t)

	repo.Create(&Order{UserID: 1, Status: StatusPending, TotalAmount: 50, AddressID: 1})
	repo.Create(&Order{UserID: 1, Status: StatusPaid, TotalAmount: 100, AddressID: 1})
	repo.Create(&Order{UserID: 2, Status: StatusPending, TotalAmount: 75, AddressID: 1})

	orders, total, err := repo.FindAll(0, 10, nil)
	if err != nil {
		t.Fatalf("FindAll hatası: %v", err)
	}
	if total != 3 {
		t.Errorf("beklenen total 3, gelen %d", total)
	}
	if len(orders) != 3 {
		t.Errorf("beklenen 3, gelen %d", len(orders))
	}
}

func TestOrderRepository_FindAll_WithStatusFilter(t *testing.T) {
	repo := setupOrderRepo(t)

	repo.Create(&Order{UserID: 1, Status: StatusPending, TotalAmount: 50, AddressID: 1})
	repo.Create(&Order{UserID: 1, Status: StatusPaid, TotalAmount: 100, AddressID: 1})

	status := StatusPaid
	orders, total, _ := repo.FindAll(0, 10, &status)
	if total != 1 {
		t.Errorf("beklenen total 1, gelen %d", total)
	}
	if len(orders) != 1 {
		t.Errorf("beklenen 1, gelen %d", len(orders))
	}
}

func TestOrderRepository_UpdateStatus(t *testing.T) {
	repo := setupOrderRepo(t)

	o := &Order{UserID: 1, Status: StatusPending, TotalAmount: 100, AddressID: 1}
	repo.Create(o)

	err := repo.UpdateStatus(o.ID, StatusPaid)
	if err != nil {
		t.Fatalf("UpdateStatus hatası: %v", err)
	}

	found, _ := repo.FindByID(o.ID)
	if found.Status != StatusPaid {
		t.Errorf("beklenen status PAID, gelen %s", found.Status)
	}
}

func TestOrderRepository_Update(t *testing.T) {
	repo := setupOrderRepo(t)

	o := &Order{UserID: 1, Status: StatusPending, TotalAmount: 100, AddressID: 1, Note: "Eski not"}
	repo.Create(o)

	o.Note = "Yeni not"
	err := repo.Update(o)
	if err != nil {
		t.Fatalf("Update hatası: %v", err)
	}

	found, _ := repo.FindByID(o.ID)
	if found.Note != "Yeni not" {
		t.Errorf("beklenen 'Yeni not', gelen '%s'", found.Note)
	}
}

func TestOrderRepository_FindByUserID_Pagination(t *testing.T) {
	repo := setupOrderRepo(t)

	for i := 0; i < 5; i++ {
		repo.Create(&Order{UserID: 1, Status: StatusPending, TotalAmount: 50, AddressID: 1})
	}

	orders, total, _ := repo.FindByUserID(1, 0, 2)
	if total != 5 {
		t.Errorf("beklenen total 5, gelen %d", total)
	}
	if len(orders) != 2 {
		t.Errorf("beklenen 2, gelen %d", len(orders))
	}
}
