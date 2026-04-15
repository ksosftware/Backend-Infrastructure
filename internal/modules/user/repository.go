package user

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(user *User) error {
	return r.db.Create(user).Error
}

func (r *Repository) FindByID(id uint) (*User, error) {
	var user User
	err := r.db.First(&user, id).Error
	return &user, err
}

func (r *Repository) FindByEmail(email string) (*User, error) {
	var user User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *Repository) Update(user *User) error {
	return r.db.Save(user).Error
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&User{}, id).Error
}

func (r *Repository) FindAll(offset, limit int) ([]User, int64, error) {
	var users []User
	var total int64

	r.db.Model(&User{}).Count(&total)
	err := r.db.Offset(offset).Limit(limit).Find(&users).Error

	return users, total, err
}

// Address methods

func (r *Repository) CreateAddress(address *Address) error {
	return r.db.Create(address).Error
}

func (r *Repository) FindAddressesByUserID(userID uint) ([]Address, error) {
	var addresses []Address
	err := r.db.Where("user_id = ?", userID).Find(&addresses).Error
	return addresses, err
}

func (r *Repository) FindAddressByID(id, userID uint) (*Address, error) {
	var address Address
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&address).Error
	return &address, err
}

func (r *Repository) UpdateAddress(address *Address) error {
	return r.db.Save(address).Error
}

func (r *Repository) DeleteAddress(id, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&Address{}).Error
}

func (r *Repository) ResetDefaultAddresses(userID uint) error {
	return r.db.Model(&Address{}).Where("user_id = ?", userID).Update("is_default", false).Error
}
