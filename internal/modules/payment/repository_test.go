package payment

import (
	"testing"

	"backend-template/internal/testutil"
)

func setupPaymentRepo(t *testing.T) *Repository {
	db := testutil.NewTestDB(t, &Payment{})
	return NewRepository(db)
}

func TestPaymentRepository_Create(t *testing.T) {
	repo := setupPaymentRepo(t)

	p := &Payment{
		OrderID:     1,
		Amount:      100.50,
		Status:      PaymentPending,
		MerchantOID: "SP1abc12345",
	}

	err := repo.Create(p)
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}
	if p.ID == 0 {
		t.Error("ID atanmalıydı")
	}
}

func TestPaymentRepository_FindByID(t *testing.T) {
	repo := setupPaymentRepo(t)

	p := &Payment{OrderID: 1, Amount: 100, Status: PaymentPending, MerchantOID: "SP1find"}
	repo.Create(p)

	found, err := repo.FindByID(p.ID)
	if err != nil {
		t.Fatalf("FindByID hatası: %v", err)
	}
	if found.Amount != 100 {
		t.Errorf("beklenen amount 100, gelen %f", found.Amount)
	}
}

func TestPaymentRepository_FindByID_NotFound(t *testing.T) {
	repo := setupPaymentRepo(t)

	_, err := repo.FindByID(999)
	if err == nil {
		t.Error("olmayan ödeme için hata bekleniyordu")
	}
}

func TestPaymentRepository_FindByOrderID(t *testing.T) {
	repo := setupPaymentRepo(t)

	p := &Payment{OrderID: 42, Amount: 200, Status: PaymentPending, MerchantOID: "SP42order"}
	repo.Create(p)

	found, err := repo.FindByOrderID(42)
	if err != nil {
		t.Fatalf("FindByOrderID hatası: %v", err)
	}
	if found.OrderID != 42 {
		t.Errorf("beklenen OrderID 42, gelen %d", found.OrderID)
	}
}

func TestPaymentRepository_FindByOrderID_NotFound(t *testing.T) {
	repo := setupPaymentRepo(t)

	_, err := repo.FindByOrderID(999)
	if err == nil {
		t.Error("olmayan sipariş ödemesi için hata bekleniyordu")
	}
}

func TestPaymentRepository_FindByMerchantOID(t *testing.T) {
	repo := setupPaymentRepo(t)

	p := &Payment{OrderID: 1, Amount: 150, Status: PaymentPending, MerchantOID: "SP1merchant"}
	repo.Create(p)

	found, err := repo.FindByMerchantOID("SP1merchant")
	if err != nil {
		t.Fatalf("FindByMerchantOID hatası: %v", err)
	}
	if found.MerchantOID != "SP1merchant" {
		t.Errorf("beklenen MerchantOID 'SP1merchant', gelen '%s'", found.MerchantOID)
	}
}

func TestPaymentRepository_FindByMerchantOID_NotFound(t *testing.T) {
	repo := setupPaymentRepo(t)

	_, err := repo.FindByMerchantOID("nonexistent")
	if err == nil {
		t.Error("olmayan MerchantOID için hata bekleniyordu")
	}
}

func TestPaymentRepository_Update(t *testing.T) {
	repo := setupPaymentRepo(t)

	p := &Payment{OrderID: 1, Amount: 100, Status: PaymentPending, MerchantOID: "SP1update"}
	repo.Create(p)

	p.Status = PaymentSuccess
	err := repo.Update(p)
	if err != nil {
		t.Fatalf("Update hatası: %v", err)
	}

	found, _ := repo.FindByID(p.ID)
	if found.Status != PaymentSuccess {
		t.Errorf("beklenen status SUCCESS, gelen %s", found.Status)
	}
}

func TestPaymentRepository_UpdateStatus(t *testing.T) {
	repo := setupPaymentRepo(t)

	p := &Payment{OrderID: 1, Amount: 100, Status: PaymentPending, MerchantOID: "SP1status"}
	repo.Create(p)

	err := repo.UpdateStatus(p.ID, PaymentFailed)
	if err != nil {
		t.Fatalf("UpdateStatus hatası: %v", err)
	}

	found, _ := repo.FindByID(p.ID)
	if found.Status != PaymentFailed {
		t.Errorf("beklenen status FAILED, gelen %s", found.Status)
	}
}
