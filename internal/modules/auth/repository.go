package auth

import (
	"time"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateRefreshToken(token *RefreshToken) error {
	return r.db.Create(token).Error
}

func (r *Repository) FindRefreshToken(token string) (*RefreshToken, error) {
	var rt RefreshToken
	err := r.db.Where("token = ? AND expires_at > ?", token, time.Now()).First(&rt).Error
	return &rt, err
}

func (r *Repository) DeleteRefreshToken(token string) error {
	return r.db.Where("token = ?", token).Delete(&RefreshToken{}).Error
}

func (r *Repository) DeleteUserRefreshTokens(userID uint) error {
	return r.db.Where("user_id = ?", userID).Delete(&RefreshToken{}).Error
}

func (r *Repository) CleanExpiredTokens() error {
	return r.db.Where("expires_at < ?", time.Now()).Delete(&RefreshToken{}).Error
}
