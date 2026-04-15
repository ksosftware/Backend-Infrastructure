package order

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(order *Order) error {
	return r.db.Create(order).Error
}

func (r *Repository) FindByID(id uint) (*Order, error) {
	var o Order
	err := r.db.Preload("Items").First(&o, id).Error
	return &o, err
}

func (r *Repository) FindByUserID(userID uint, offset, limit int) ([]Order, int64, error) {
	var orders []Order
	var total int64

	r.db.Model(&Order{}).Where("user_id = ?", userID).Count(&total)
	err := r.db.Where("user_id = ?", userID).
		Preload("Items").
		Offset(offset).Limit(limit).
		Order("created_at DESC").
		Find(&orders).Error

	return orders, total, err
}

func (r *Repository) FindAll(offset, limit int, status *OrderStatus) ([]Order, int64, error) {
	var orders []Order
	var total int64

	query := r.db.Model(&Order{})
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	query.Count(&total)
	err := query.Preload("Items").
		Offset(offset).Limit(limit).
		Order("created_at DESC").
		Find(&orders).Error

	return orders, total, err
}

func (r *Repository) UpdateStatus(id uint, status OrderStatus) error {
	return r.db.Model(&Order{}).Where("id = ?", id).Update("status", status).Error
}

func (r *Repository) Update(order *Order) error {
	return r.db.Save(order).Error
}
