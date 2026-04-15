package user

import (
	"testing"

	"backend-template/internal/testutil"
)

func setupUserRepo(t *testing.T) *Repository {
	db := testutil.NewTestDB(t, &User{}, &Address{})
	return NewRepository(db)
}

func TestUserRepository_Create(t *testing.T) {
	repo := setupUserRepo(t)

	u := &User{
		Email:     "test@example.com",
		Password:  "hashed",
		FirstName: "Ali",
		LastName:  "Veli",
		Role:      RoleUser,
		IsActive:  true,
	}

	err := repo.Create(u)
	if err != nil {
		t.Fatalf("Create hatası: %v", err)
	}
	if u.ID == 0 {
		t.Error("Create sonrası ID atanmalıydı")
	}
}

func TestUserRepository_FindByID(t *testing.T) {
	repo := setupUserRepo(t)

	u := &User{Email: "test@example.com", Password: "hashed", FirstName: "Ali", LastName: "Veli", Role: RoleUser, IsActive: true}
	repo.Create(u)

	found, err := repo.FindByID(u.ID)
	if err != nil {
		t.Fatalf("FindByID hatası: %v", err)
	}
	if found.Email != "test@example.com" {
		t.Errorf("beklenen email 'test@example.com', gelen '%s'", found.Email)
	}
}

func TestUserRepository_FindByID_NotFound(t *testing.T) {
	repo := setupUserRepo(t)

	_, err := repo.FindByID(999)
	if err == nil {
		t.Error("olmayan ID için hata bekleniyordu")
	}
}

func TestUserRepository_FindByEmail(t *testing.T) {
	repo := setupUserRepo(t)

	u := &User{Email: "find@example.com", Password: "hashed", FirstName: "Ali", LastName: "Veli", Role: RoleUser, IsActive: true}
	repo.Create(u)

	found, err := repo.FindByEmail("find@example.com")
	if err != nil {
		t.Fatalf("FindByEmail hatası: %v", err)
	}
	if found.ID != u.ID {
		t.Errorf("beklenen ID %d, gelen %d", u.ID, found.ID)
	}
}

func TestUserRepository_FindByEmail_NotFound(t *testing.T) {
	repo := setupUserRepo(t)

	_, err := repo.FindByEmail("yok@example.com")
	if err == nil {
		t.Error("olmayan email için hata bekleniyordu")
	}
}

func TestUserRepository_Update(t *testing.T) {
	repo := setupUserRepo(t)

	u := &User{Email: "update@example.com", Password: "hashed", FirstName: "Ali", LastName: "Veli", Role: RoleUser, IsActive: true}
	repo.Create(u)

	u.FirstName = "Mehmet"
	err := repo.Update(u)
	if err != nil {
		t.Fatalf("Update hatası: %v", err)
	}

	found, _ := repo.FindByID(u.ID)
	if found.FirstName != "Mehmet" {
		t.Errorf("beklenen firstName 'Mehmet', gelen '%s'", found.FirstName)
	}
}

func TestUserRepository_Delete(t *testing.T) {
	repo := setupUserRepo(t)

	u := &User{Email: "delete@example.com", Password: "hashed", FirstName: "Ali", LastName: "Veli", Role: RoleUser, IsActive: true}
	repo.Create(u)

	err := repo.Delete(u.ID)
	if err != nil {
		t.Fatalf("Delete hatası: %v", err)
	}

	_, err = repo.FindByID(u.ID)
	if err == nil {
		t.Error("silinen kayıt için hata bekleniyordu")
	}
}

func TestUserRepository_FindAll(t *testing.T) {
	repo := setupUserRepo(t)

	for i := 0; i < 5; i++ {
		repo.Create(&User{
			Email:     "user" + string(rune('0'+i)) + "@example.com",
			Password:  "hashed",
			FirstName: "User",
			LastName:  "Test",
			Role:      RoleUser,
			IsActive:  true,
		})
	}

	users, total, err := repo.FindAll(0, 10)
	if err != nil {
		t.Fatalf("FindAll hatası: %v", err)
	}
	if total != 5 {
		t.Errorf("beklenen total 5, gelen %d", total)
	}
	if len(users) != 5 {
		t.Errorf("beklenen 5 user, gelen %d", len(users))
	}
}

func TestUserRepository_FindAll_WithPagination(t *testing.T) {
	repo := setupUserRepo(t)

	for i := 0; i < 5; i++ {
		repo.Create(&User{
			Email:     "page" + string(rune('0'+i)) + "@example.com",
			Password:  "hashed",
			FirstName: "User",
			LastName:  "Test",
			Role:      RoleUser,
			IsActive:  true,
		})
	}

	users, total, err := repo.FindAll(0, 2)
	if err != nil {
		t.Fatalf("FindAll hatası: %v", err)
	}
	if total != 5 {
		t.Errorf("beklenen total 5, gelen %d", total)
	}
	if len(users) != 2 {
		t.Errorf("beklenen 2 user, gelen %d", len(users))
	}
}

func TestUserRepository_CreateAddress(t *testing.T) {
	repo := setupUserRepo(t)

	u := &User{Email: "addr@example.com", Password: "hashed", FirstName: "Ali", LastName: "Veli", Role: RoleUser, IsActive: true}
	repo.Create(u)

	addr := &Address{
		UserID:      u.ID,
		Title:       "Ev",
		FullAddress: "Test Mahallesi",
		City:        "İstanbul",
	}

	err := repo.CreateAddress(addr)
	if err != nil {
		t.Fatalf("CreateAddress hatası: %v", err)
	}
	if addr.ID == 0 {
		t.Error("adres ID atanmalıydı")
	}
}

func TestUserRepository_FindAddressesByUserID(t *testing.T) {
	repo := setupUserRepo(t)

	u := &User{Email: "multi@example.com", Password: "hashed", FirstName: "Ali", LastName: "Veli", Role: RoleUser, IsActive: true}
	repo.Create(u)

	repo.CreateAddress(&Address{UserID: u.ID, Title: "Ev", FullAddress: "Adres 1", City: "İstanbul"})
	repo.CreateAddress(&Address{UserID: u.ID, Title: "İş", FullAddress: "Adres 2", City: "Ankara"})

	addresses, err := repo.FindAddressesByUserID(u.ID)
	if err != nil {
		t.Fatalf("FindAddressesByUserID hatası: %v", err)
	}
	if len(addresses) != 2 {
		t.Errorf("beklenen 2 adres, gelen %d", len(addresses))
	}
}

func TestUserRepository_FindAddressByID(t *testing.T) {
	repo := setupUserRepo(t)

	u := &User{Email: "findaddr@example.com", Password: "hashed", FirstName: "Ali", LastName: "Veli", Role: RoleUser, IsActive: true}
	repo.Create(u)

	addr := &Address{UserID: u.ID, Title: "Ev", FullAddress: "Test", City: "İstanbul"}
	repo.CreateAddress(addr)

	found, err := repo.FindAddressByID(addr.ID, u.ID)
	if err != nil {
		t.Fatalf("FindAddressByID hatası: %v", err)
	}
	if found.Title != "Ev" {
		t.Errorf("beklenen title 'Ev', gelen '%s'", found.Title)
	}
}

func TestUserRepository_UpdateAddress(t *testing.T) {
	repo := setupUserRepo(t)

	u := &User{Email: "upaddr@example.com", Password: "hashed", FirstName: "Ali", LastName: "Veli", Role: RoleUser, IsActive: true}
	repo.Create(u)

	addr := &Address{UserID: u.ID, Title: "Ev", FullAddress: "Test", City: "İstanbul"}
	repo.CreateAddress(addr)

	addr.Title = "İş"
	err := repo.UpdateAddress(addr)
	if err != nil {
		t.Fatalf("UpdateAddress hatası: %v", err)
	}

	found, _ := repo.FindAddressByID(addr.ID, u.ID)
	if found.Title != "İş" {
		t.Errorf("beklenen title 'İş', gelen '%s'", found.Title)
	}
}

func TestUserRepository_DeleteAddress(t *testing.T) {
	repo := setupUserRepo(t)

	u := &User{Email: "deladdr@example.com", Password: "hashed", FirstName: "Ali", LastName: "Veli", Role: RoleUser, IsActive: true}
	repo.Create(u)

	addr := &Address{UserID: u.ID, Title: "Ev", FullAddress: "Test", City: "İstanbul"}
	repo.CreateAddress(addr)

	err := repo.DeleteAddress(addr.ID, u.ID)
	if err != nil {
		t.Fatalf("DeleteAddress hatası: %v", err)
	}

	_, err = repo.FindAddressByID(addr.ID, u.ID)
	if err == nil {
		t.Error("silinen adres için hata bekleniyordu")
	}
}

func TestUserRepository_ResetDefaultAddresses(t *testing.T) {
	repo := setupUserRepo(t)

	u := &User{Email: "reset@example.com", Password: "hashed", FirstName: "Ali", LastName: "Veli", Role: RoleUser, IsActive: true}
	repo.Create(u)

	repo.CreateAddress(&Address{UserID: u.ID, Title: "Ev", FullAddress: "Test", City: "İstanbul", IsDefault: true})
	repo.CreateAddress(&Address{UserID: u.ID, Title: "İş", FullAddress: "Test2", City: "Ankara", IsDefault: true})

	err := repo.ResetDefaultAddresses(u.ID)
	if err != nil {
		t.Fatalf("ResetDefaultAddresses hatası: %v", err)
	}

	addresses, _ := repo.FindAddressesByUserID(u.ID)
	for _, a := range addresses {
		if a.IsDefault {
			t.Error("tüm adresler default olmaktan çıkmalıydı")
		}
	}
}
