package auth

import (
	"testing"
	"time"

	"backend-template/internal/config"
	"backend-template/internal/modules/user"
	"backend-template/internal/testutil"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func setupAuthService(t *testing.T) (*Service, *user.Repository, *gorm.DB) {
	db := testutil.NewTestDB(t, &user.User{}, &user.Address{}, &RefreshToken{})
	authRepo := NewRepository(db)
	userRepo := user.NewRepository(db)

	jwtCfg := &config.JWTConfig{
		AccessSecret:        "test-access-secret",
		RefreshSecret:       "test-refresh-secret",
		AccessExpiryMinutes: 15 * time.Minute,
		RefreshExpiryDays:   7 * 24 * time.Hour,
	}

	svc := NewService(authRepo, userRepo, jwtCfg)
	return svc, userRepo, db
}

func createAuthTestUser(t *testing.T, userRepo *user.Repository) *user.User {
	t.Helper()
	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	u := &user.User{
		Email:     "auth@example.com",
		Password:  string(hashed),
		FirstName: "Auth",
		LastName:  "User",
		Role:      user.RoleUser,
		IsActive:  true,
	}
	if err := userRepo.Create(u); err != nil {
		t.Fatalf("test kullanıcısı oluşturulamadı: %v", err)
	}
	return u
}

func TestAuthService_Register(t *testing.T) {
	svc, _, _ := setupAuthService(t)

	resp, err := svc.Register(&user.RegisterRequest{
		Email:     "new@example.com",
		Password:  "password123",
		FirstName: "Yeni",
		LastName:  "Kullanıcı",
	})
	if err != nil {
		t.Fatalf("Register hatası: %v", err)
	}
	if resp.AccessToken == "" {
		t.Error("AccessToken boş olmamalı")
	}
	if resp.RefreshToken == "" {
		t.Error("RefreshToken boş olmamalı")
	}
	if resp.User.Email != "new@example.com" {
		t.Errorf("beklenen email 'new@example.com', gelen '%s'", resp.User.Email)
	}
}

func TestAuthService_Register_DuplicateEmail(t *testing.T) {
	svc, userRepo, _ := setupAuthService(t)
	createAuthTestUser(t, userRepo)

	_, err := svc.Register(&user.RegisterRequest{
		Email:     "auth@example.com",
		Password:  "password123",
		FirstName: "Dup",
		LastName:  "User",
	})
	if err == nil {
		t.Error("aynı email ile kayıt için hata bekleniyordu")
	}
}

func TestAuthService_Login(t *testing.T) {
	svc, userRepo, _ := setupAuthService(t)
	createAuthTestUser(t, userRepo)

	resp, err := svc.Login(&user.LoginRequest{
		Email:    "auth@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Login hatası: %v", err)
	}
	if resp.AccessToken == "" {
		t.Error("AccessToken boş olmamalı")
	}
	if resp.User.Email != "auth@example.com" {
		t.Errorf("beklenen email 'auth@example.com', gelen '%s'", resp.User.Email)
	}
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	svc, userRepo, _ := setupAuthService(t)
	createAuthTestUser(t, userRepo)

	_, err := svc.Login(&user.LoginRequest{
		Email:    "auth@example.com",
		Password: "wrongpassword",
	})
	if err == nil {
		t.Error("yanlış şifre için hata bekleniyordu")
	}
}

func TestAuthService_Login_NonexistentUser(t *testing.T) {
	svc, _, _ := setupAuthService(t)

	_, err := svc.Login(&user.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "password123",
	})
	if err == nil {
		t.Error("olmayan kullanıcı için hata bekleniyordu")
	}
}

func TestAuthService_Login_InactiveUser(t *testing.T) {
	svc, userRepo, db := setupAuthService(t)
	u := createAuthTestUser(t, userRepo)

	db.Model(&user.User{}).Where("id = ?", u.ID).Update("is_active", false)

	_, err := svc.Login(&user.LoginRequest{
		Email:    "auth@example.com",
		Password: "password123",
	})
	if err == nil {
		t.Error("pasif kullanıcı için hata bekleniyordu")
	}
}

func TestAuthService_RefreshToken(t *testing.T) {
	svc, userRepo, _ := setupAuthService(t)
	createAuthTestUser(t, userRepo)

	loginResp, _ := svc.Login(&user.LoginRequest{
		Email:    "auth@example.com",
		Password: "password123",
	})

	resp, err := svc.RefreshToken(loginResp.RefreshToken)
	if err != nil {
		t.Fatalf("RefreshToken hatası: %v", err)
	}
	if resp.AccessToken == "" {
		t.Error("yeni AccessToken boş olmamalı")
	}
	if resp.RefreshToken == loginResp.RefreshToken {
		t.Error("yeni RefreshToken eski ile aynı olmamalı")
	}
}

func TestAuthService_RefreshToken_Invalid(t *testing.T) {
	svc, _, _ := setupAuthService(t)

	_, err := svc.RefreshToken("invalid-refresh-token")
	if err == nil {
		t.Error("geçersiz refresh token için hata bekleniyordu")
	}
}

func TestAuthService_Logout(t *testing.T) {
	svc, userRepo, _ := setupAuthService(t)
	createAuthTestUser(t, userRepo)

	loginResp, _ := svc.Login(&user.LoginRequest{
		Email:    "auth@example.com",
		Password: "password123",
	})

	err := svc.Logout(loginResp.RefreshToken)
	if err != nil {
		t.Fatalf("Logout hatası: %v", err)
	}

	_, err = svc.RefreshToken(loginResp.RefreshToken)
	if err == nil {
		t.Error("çıkış sonrası refresh token geçersiz olmalı")
	}
}
