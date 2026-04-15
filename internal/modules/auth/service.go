package auth

import (
	"time"

	"backend-template/internal/config"
	"backend-template/internal/modules/user"
	apperr "backend-template/internal/shared/errors"
	"backend-template/pkg/logger"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	authRepo *Repository
	userRepo *user.Repository
	jwtCfg   *config.JWTConfig
}

func NewService(authRepo *Repository, userRepo *user.Repository, jwtCfg *config.JWTConfig) *Service {
	return &Service{
		authRepo: authRepo,
		userRepo: userRepo,
		jwtCfg:   jwtCfg,
	}
}

func (s *Service) Register(req *user.RegisterRequest) (*user.AuthResponse, error) {
	_, err := s.userRepo.FindByEmail(req.Email)
	if err == nil {
		return nil, apperr.ErrConflict
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		logger.Error("Şifre hash hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	newUser := &user.User{
		Email:     req.Email,
		Password:  string(hashedPassword),
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		Role:      user.RoleUser,
	}

	if err := s.userRepo.Create(newUser); err != nil {
		logger.Error("Kullanıcı oluşturma hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	return s.generateAuthResponse(newUser)
}

func (s *Service) Login(req *user.LoginRequest) (*user.AuthResponse, error) {
	u, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, apperr.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		return nil, apperr.ErrInvalidCredentials
	}

	if !u.IsActive {
		return nil, apperr.ErrForbidden
	}

	return s.generateAuthResponse(u)
}

func (s *Service) RefreshToken(tokenStr string) (*user.AuthResponse, error) {
	rt, err := s.authRepo.FindRefreshToken(tokenStr)
	if err != nil {
		return nil, apperr.ErrInvalidToken
	}

	if err := s.authRepo.DeleteRefreshToken(tokenStr); err != nil {
		logger.Error("Refresh token silme hatası", "error", err)
	}

	u, err := s.userRepo.FindByID(rt.UserID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	return s.generateAuthResponse(u)
}

func (s *Service) Logout(tokenStr string) error {
	return s.authRepo.DeleteRefreshToken(tokenStr)
}

func (s *Service) generateAuthResponse(u *user.User) (*user.AuthResponse, error) {
	accessToken, err := s.generateAccessToken(u)
	if err != nil {
		return nil, apperr.ErrInternalServer
	}

	refreshToken, err := s.generateRefreshToken(u.ID)
	if err != nil {
		return nil, apperr.ErrInternalServer
	}

	return &user.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user.ToUserResponse(u),
	}, nil
}

func (s *Service) generateAccessToken(u *user.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":  u.ID,
		"role": u.Role,
		"exp":  time.Now().Add(s.jwtCfg.AccessExpiryMinutes).Unix(),
		"iat":  time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtCfg.AccessSecret))
}

func (s *Service) generateRefreshToken(userID uint) (string, error) {
	tokenStr := uuid.New().String()
	rt := &RefreshToken{
		UserID:    userID,
		Token:     tokenStr,
		ExpiresAt: time.Now().Add(s.jwtCfg.RefreshExpiryDays),
	}

	if err := s.authRepo.CreateRefreshToken(rt); err != nil {
		logger.Error("Refresh token oluşturma hatası", "error", err)
		return "", err
	}

	return tokenStr, nil
}
