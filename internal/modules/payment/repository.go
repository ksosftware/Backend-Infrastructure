package payment

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(payment *Payment) error {
	return r.db.Create(payment).Error
}

func (r *Repository) FindByID(id uint) (*Payment, error) {
	var p Payment
	err := r.db.First(&p, id).Error
	return &p, err
}

func (r *Repository) FindByOrderID(orderID uint) (*Payment, error) {
	var p Payment
	err := r.db.Where("order_id = ?", orderID).First(&p).Error
	return &p, err
}

func (r *Repository) FindByMerchantOID(merchantOID string) (*Payment, error) {
	var p Payment
	err := r.db.Where("merchant_oid = ?", merchantOID).First(&p).Error
	return &p, err
}

func (r *Repository) Update(payment *Payment) error {
	return r.db.Save(payment).Error
}

func (r *Repository) UpdateStatus(id uint, status PaymentStatus) error {
	return r.db.Model(&Payment{}).Where("id = ?", id).Update("status", status).Error
}
