package user

import (
	apperr "backend-template/internal/shared/errors"
	"backend-template/pkg/logger"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetProfile(userID uint) (*UserResponse, error) {
	u, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	resp := ToUserResponse(u)
	return &resp, nil
}

func (s *Service) UpdateProfile(userID uint, req *UpdateProfileRequest) (*UserResponse, error) {
	u, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	if req.FirstName != "" {
		u.FirstName = req.FirstName
	}
	if req.LastName != "" {
		u.LastName = req.LastName
	}
	if req.Phone != "" {
		u.Phone = req.Phone
	}

	if err := s.repo.Update(u); err != nil {
		logger.Error("Profil güncelleme hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	resp := ToUserResponse(u)
	return &resp, nil
}

func (s *Service) ChangePassword(userID uint, req *ChangePasswordRequest) error {
	u, err := s.repo.FindByID(userID)
	if err != nil {
		return apperr.ErrNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.OldPassword)); err != nil {
		return apperr.ErrInvalidCredentials
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return apperr.ErrInternalServer
	}

	u.Password = string(hashedPassword)
	if err := s.repo.Update(u); err != nil {
		logger.Error("Şifre güncelleme hatası", "error", err)
		return apperr.ErrInternalServer
	}

	return nil
}

// Address methods

func (s *Service) GetAddresses(userID uint) ([]Address, error) {
	return s.repo.FindAddressesByUserID(userID)
}

func (s *Service) CreateAddress(userID uint, req *AddressRequest) (*Address, error) {
	if req.IsDefault {
		_ = s.repo.ResetDefaultAddresses(userID)
	}

	address := &Address{
		UserID:      userID,
		Title:       req.Title,
		FullAddress: req.FullAddress,
		City:        req.City,
		District:    req.District,
		ZipCode:     req.ZipCode,
		Phone:       req.Phone,
		IsDefault:   req.IsDefault,
	}

	if err := s.repo.CreateAddress(address); err != nil {
		logger.Error("Adres oluşturma hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	return address, nil
}

func (s *Service) UpdateAddress(userID, addressID uint, req *AddressRequest) (*Address, error) {
	address, err := s.repo.FindAddressByID(addressID, userID)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	if req.IsDefault {
		_ = s.repo.ResetDefaultAddresses(userID)
	}

	address.Title = req.Title
	address.FullAddress = req.FullAddress
	address.City = req.City
	address.District = req.District
	address.ZipCode = req.ZipCode
	address.Phone = req.Phone
	address.IsDefault = req.IsDefault

	if err := s.repo.UpdateAddress(address); err != nil {
		logger.Error("Adres güncelleme hatası", "error", err)
		return nil, apperr.ErrInternalServer
	}

	return address, nil
}

func (s *Service) DeleteAddress(userID, addressID uint) error {
	return s.repo.DeleteAddress(addressID, userID)
}

// Admin methods

func (s *Service) GetAllUsers(offset, limit int) ([]UserResponse, int64, error) {
	users, total, err := s.repo.FindAll(offset, limit)
	if err != nil {
		return nil, 0, apperr.ErrInternalServer
	}

	responses := make([]UserResponse, len(users))
	for i, u := range users {
		responses[i] = ToUserResponse(&u)
	}

	return responses, total, nil
}
