package user

import (
	"testing"

	"backend-template/internal/testutil"

	"golang.org/x/crypto/bcrypt"
)

func setupUserService(t *testing.T) (*Service, *Repository) {
	db := testutil.NewTestDB(t, &User{}, &Address{})
	repo := NewRepository(db)
	svc := NewService(repo)
	return svc, repo
}

func createTestUser(t *testing.T, repo *Repository) *User {
	t.Helper()
	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	u := &User{
		Email:     "test@example.com",
		Password:  string(hashed),
		FirstName: "Ali",
		LastName:  "Veli",
		Role:      RoleUser,
		IsActive:  true,
	}
	if err := repo.Create(u); err != nil {
		t.Fatalf("test kullanıcısı oluşturulamadı: %v", err)
	}
	return u
}

func TestService_GetProfile(t *testing.T) {
	svc, repo := setupUserService(t)
	u := createTestUser(t, repo)

	resp, err := svc.GetProfile(u.ID)
	if err != nil {
		t.Fatalf("GetProfile hatası: %v", err)
	}
	if resp.Email != "test@example.com" {
		t.Errorf("beklenen email 'test@example.com', gelen '%s'", resp.Email)
	}
	if resp.FirstName != "Ali" {
		t.Errorf("beklenen firstName 'Ali', gelen '%s'", resp.FirstName)
	}
}

func TestService_GetProfile_NotFound(t *testing.T) {
	svc, _ := setupUserService(t)

	_, err := svc.GetProfile(999)
	if err == nil {
		t.Error("olmayan kullanıcı için hata bekleniyordu")
	}
}

func TestService_UpdateProfile(t *testing.T) {
	svc, repo := setupUserService(t)
	u := createTestUser(t, repo)

	resp, err := svc.UpdateProfile(u.ID, &UpdateProfileRequest{
		FirstName: "Mehmet",
		LastName:  "Yılmaz",
		Phone:     "5551234567",
	})
	if err != nil {
		t.Fatalf("UpdateProfile hatası: %v", err)
	}
	if resp.FirstName != "Mehmet" {
		t.Errorf("beklenen firstName 'Mehmet', gelen '%s'", resp.FirstName)
	}
	if resp.Phone != "5551234567" {
		t.Errorf("beklenen phone '5551234567', gelen '%s'", resp.Phone)
	}
}

func TestService_UpdateProfile_PartialUpdate(t *testing.T) {
	svc, repo := setupUserService(t)
	u := createTestUser(t, repo)

	resp, err := svc.UpdateProfile(u.ID, &UpdateProfileRequest{
		FirstName: "Ahmet",
	})
	if err != nil {
		t.Fatalf("UpdateProfile hatası: %v", err)
	}
	if resp.FirstName != "Ahmet" {
		t.Errorf("beklenen firstName 'Ahmet', gelen '%s'", resp.FirstName)
	}
	if resp.LastName != "Veli" {
		t.Errorf("lastName değişmemeliydi, beklenen 'Veli', gelen '%s'", resp.LastName)
	}
}

func TestService_UpdateProfile_NotFound(t *testing.T) {
	svc, _ := setupUserService(t)

	_, err := svc.UpdateProfile(999, &UpdateProfileRequest{FirstName: "X"})
	if err == nil {
		t.Error("olmayan kullanıcı için hata bekleniyordu")
	}
}

func TestService_ChangePassword(t *testing.T) {
	svc, repo := setupUserService(t)
	u := createTestUser(t, repo)

	err := svc.ChangePassword(u.ID, &ChangePasswordRequest{
		OldPassword: "password123",
		NewPassword: "newpassword456",
	})
	if err != nil {
		t.Fatalf("ChangePassword hatası: %v", err)
	}

	updated, _ := repo.FindByID(u.ID)
	err = bcrypt.CompareHashAndPassword([]byte(updated.Password), []byte("newpassword456"))
	if err != nil {
		t.Error("yeni şifre doğrulanamadı")
	}
}

func TestService_ChangePassword_WrongOld(t *testing.T) {
	svc, repo := setupUserService(t)
	u := createTestUser(t, repo)

	err := svc.ChangePassword(u.ID, &ChangePasswordRequest{
		OldPassword: "wrongpassword",
		NewPassword: "newpassword456",
	})
	if err == nil {
		t.Error("yanlış eski şifre için hata bekleniyordu")
	}
}

func TestService_ChangePassword_NotFound(t *testing.T) {
	svc, _ := setupUserService(t)

	err := svc.ChangePassword(999, &ChangePasswordRequest{
		OldPassword: "password123",
		NewPassword: "newpassword456",
	})
	if err == nil {
		t.Error("olmayan kullanıcı için hata bekleniyordu")
	}
}

func TestService_GetAddresses(t *testing.T) {
	svc, repo := setupUserService(t)
	u := createTestUser(t, repo)

	repo.CreateAddress(&Address{UserID: u.ID, Title: "Ev", FullAddress: "Adres 1", City: "İstanbul"})
	repo.CreateAddress(&Address{UserID: u.ID, Title: "İş", FullAddress: "Adres 2", City: "Ankara"})

	addresses, err := svc.GetAddresses(u.ID)
	if err != nil {
		t.Fatalf("GetAddresses hatası: %v", err)
	}
	if len(addresses) != 2 {
		t.Errorf("beklenen 2 adres, gelen %d", len(addresses))
	}
}

func TestService_CreateAddress(t *testing.T) {
	svc, repo := setupUserService(t)
	u := createTestUser(t, repo)

	addr, err := svc.CreateAddress(u.ID, &AddressRequest{
		Title:       "Ev",
		FullAddress: "Test Mahallesi No:1",
		City:        "İstanbul",
		District:    "Kadıköy",
	})
	if err != nil {
		t.Fatalf("CreateAddress hatası: %v", err)
	}
	if addr.Title != "Ev" {
		t.Errorf("beklenen title 'Ev', gelen '%s'", addr.Title)
	}
}

func TestService_CreateAddress_Default(t *testing.T) {
	svc, repo := setupUserService(t)
	u := createTestUser(t, repo)

	svc.CreateAddress(u.ID, &AddressRequest{Title: "Ev", FullAddress: "Adres 1", City: "İstanbul", IsDefault: true})
	svc.CreateAddress(u.ID, &AddressRequest{Title: "İş", FullAddress: "Adres 2", City: "Ankara", IsDefault: true})

	addresses, _ := svc.GetAddresses(u.ID)
	defaultCount := 0
	for _, a := range addresses {
		if a.IsDefault {
			defaultCount++
		}
	}
	if defaultCount > 1 {
		t.Errorf("en fazla 1 default adres olmalı, %d bulundu", defaultCount)
	}
}

func TestService_UpdateAddress(t *testing.T) {
	svc, repo := setupUserService(t)
	u := createTestUser(t, repo)

	addr, _ := svc.CreateAddress(u.ID, &AddressRequest{Title: "Ev", FullAddress: "Eski Adres", City: "İstanbul"})

	updated, err := svc.UpdateAddress(u.ID, addr.ID, &AddressRequest{
		Title:       "İş",
		FullAddress: "Yeni Adres",
		City:        "Ankara",
	})
	if err != nil {
		t.Fatalf("UpdateAddress hatası: %v", err)
	}
	if updated.Title != "İş" {
		t.Errorf("beklenen title 'İş', gelen '%s'", updated.Title)
	}
}

func TestService_UpdateAddress_NotFound(t *testing.T) {
	svc, repo := setupUserService(t)
	u := createTestUser(t, repo)

	_, err := svc.UpdateAddress(u.ID, 999, &AddressRequest{Title: "X", FullAddress: "Y", City: "Z"})
	if err == nil {
		t.Error("olmayan adres için hata bekleniyordu")
	}
}

func TestService_DeleteAddress(t *testing.T) {
	svc, repo := setupUserService(t)
	u := createTestUser(t, repo)

	addr, _ := svc.CreateAddress(u.ID, &AddressRequest{Title: "Sil", FullAddress: "Silinecek", City: "İstanbul"})

	err := svc.DeleteAddress(u.ID, addr.ID)
	if err != nil {
		t.Fatalf("DeleteAddress hatası: %v", err)
	}
}

func TestService_GetAllUsers(t *testing.T) {
	svc, repo := setupUserService(t)

	for i := 0; i < 3; i++ {
		repo.Create(&User{
			Email:     "all" + string(rune('a'+i)) + "@example.com",
			Password:  "hashed",
			FirstName: "User",
			LastName:  "Test",
			Role:      RoleUser,
			IsActive:  true,
		})
	}

	users, total, err := svc.GetAllUsers(0, 10)
	if err != nil {
		t.Fatalf("GetAllUsers hatası: %v", err)
	}
	if total != 3 {
		t.Errorf("beklenen total 3, gelen %d", total)
	}
	if len(users) != 3 {
		t.Errorf("beklenen 3 user, gelen %d", len(users))
	}
}

func TestToUserResponse(t *testing.T) {
	u := &User{
		ID:        1,
		Email:     "resp@example.com",
		FirstName: "Ali",
		LastName:  "Veli",
		Phone:     "555",
		Role:      RoleAdmin,
	}

	resp := ToUserResponse(u)
	if resp.ID != 1 {
		t.Errorf("beklenen ID 1, gelen %d", resp.ID)
	}
	if resp.Role != RoleAdmin {
		t.Errorf("beklenen role ADMIN, gelen %s", resp.Role)
	}
}
