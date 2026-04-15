package auth

import (
	"testing"
	"time"

	"backend-template/internal/testutil"
)

func setupAuthRepo(t *testing.T) *Repository {
	db := testutil.NewTestDB(t, &RefreshToken{})
	return NewRepository(db)
}

func TestAuthRepository_CreateRefreshToken(t *testing.T) {
	repo := setupAuthRepo(t)

	rt := &RefreshToken{
		UserID:    1,
		Token:     "test-token-abc",
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	err := repo.CreateRefreshToken(rt)
	if err != nil {
		t.Fatalf("CreateRefreshToken hatası: %v", err)
	}
	if rt.ID == 0 {
		t.Error("ID atanmalıydı")
	}
}

func TestAuthRepository_FindRefreshToken(t *testing.T) {
	repo := setupAuthRepo(t)

	rt := &RefreshToken{
		UserID:    1,
		Token:     "find-token-xyz",
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	repo.CreateRefreshToken(rt)

	found, err := repo.FindRefreshToken("find-token-xyz")
	if err != nil {
		t.Fatalf("FindRefreshToken hatası: %v", err)
	}
	if found.UserID != 1 {
		t.Errorf("beklenen UserID 1, gelen %d", found.UserID)
	}
}

func TestAuthRepository_FindRefreshToken_Expired(t *testing.T) {
	repo := setupAuthRepo(t)

	rt := &RefreshToken{
		UserID:    1,
		Token:     "expired-token",
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}
	repo.CreateRefreshToken(rt)

	_, err := repo.FindRefreshToken("expired-token")
	if err == nil {
		t.Error("süresi dolmuş token için hata bekleniyordu")
	}
}

func TestAuthRepository_FindRefreshToken_NotFound(t *testing.T) {
	repo := setupAuthRepo(t)

	_, err := repo.FindRefreshToken("nonexistent")
	if err == nil {
		t.Error("olmayan token için hata bekleniyordu")
	}
}

func TestAuthRepository_DeleteRefreshToken(t *testing.T) {
	repo := setupAuthRepo(t)

	rt := &RefreshToken{
		UserID:    1,
		Token:     "delete-me",
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	repo.CreateRefreshToken(rt)

	err := repo.DeleteRefreshToken("delete-me")
	if err != nil {
		t.Fatalf("DeleteRefreshToken hatası: %v", err)
	}

	_, err = repo.FindRefreshToken("delete-me")
	if err == nil {
		t.Error("silinen token için hata bekleniyordu")
	}
}

func TestAuthRepository_DeleteUserRefreshTokens(t *testing.T) {
	repo := setupAuthRepo(t)

	for i := 0; i < 3; i++ {
		repo.CreateRefreshToken(&RefreshToken{
			UserID:    42,
			Token:     "user-token-" + string(rune('a'+i)),
			ExpiresAt: time.Now().Add(24 * time.Hour),
		})
	}

	err := repo.DeleteUserRefreshTokens(42)
	if err != nil {
		t.Fatalf("DeleteUserRefreshTokens hatası: %v", err)
	}

	_, err = repo.FindRefreshToken("user-token-a")
	if err == nil {
		t.Error("silinen token-a için hata bekleniyordu")
	}
}

func TestAuthRepository_CleanExpiredTokens(t *testing.T) {
	repo := setupAuthRepo(t)

	repo.CreateRefreshToken(&RefreshToken{
		UserID:    1,
		Token:     "valid-token",
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	repo.CreateRefreshToken(&RefreshToken{
		UserID:    2,
		Token:     "expired-clean",
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	})

	err := repo.CleanExpiredTokens()
	if err != nil {
		t.Fatalf("CleanExpiredTokens hatası: %v", err)
	}

	found, err := repo.FindRefreshToken("valid-token")
	if err != nil {
		t.Error("geçerli token hala bulunmalıydı")
	}
	if found.Token != "valid-token" {
		t.Error("geçerli token silinmemeli")
	}
}
