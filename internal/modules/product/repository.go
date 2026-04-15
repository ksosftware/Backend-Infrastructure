package product

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(product *Product) error {
	return r.db.Create(product).Error
}

func (r *Repository) FindByID(id uint) (*Product, error) {
	var p Product
	err := r.db.Preload("Variants").First(&p, id).Error
	return &p, err
}

func (r *Repository) FindBySlug(slug string) (*Product, error) {
	var p Product
	err := r.db.Preload("Variants").Where("slug = ?", slug).First(&p).Error
	return &p, err
}

func (r *Repository) FindAll(offset, limit int, categoryID *uint, search string) ([]Product, int64, error) {
	var products []Product
	var total int64

	query := r.db.Model(&Product{}).Where("is_active = ?", true)

	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}
	if search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}

	query.Count(&total)
	err := query.Preload("Variants").
		Offset(offset).Limit(limit).
		Order("created_at DESC").
		Find(&products).Error

	return products, total, err
}

func (r *Repository) Update(product *Product) error {
	return r.db.Save(product).Error
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&Product{}, id).Error
}

func (r *Repository) UpdateStock(id uint, quantity int) error {
	return r.db.Model(&Product{}).Where("id = ?", id).
		Update("stock", gorm.Expr("stock + ?", quantity)).Error
}

// Variant methods

func (r *Repository) CreateVariant(variant *ProductVariant) error {
	return r.db.Create(variant).Error
}

func (r *Repository) FindVariantByID(id uint) (*ProductVariant, error) {
	var v ProductVariant
	err := r.db.First(&v, id).Error
	return &v, err
}

func (r *Repository) UpdateVariant(variant *ProductVariant) error {
	return r.db.Save(variant).Error
}

func (r *Repository) DeleteVariant(id uint) error {
	return r.db.Delete(&ProductVariant{}, id).Error
}

func (r *Repository) UpdateVariantStock(id uint, quantity int) error {
	return r.db.Model(&ProductVariant{}).Where("id = ?", id).
		Update("stock", gorm.Expr("stock + ?", quantity)).Error
}
