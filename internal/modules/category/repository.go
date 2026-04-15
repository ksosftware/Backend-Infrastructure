package category

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(category *Category) error {
	return r.db.Create(category).Error
}

func (r *Repository) FindByID(id uint) (*Category, error) {
	var cat Category
	err := r.db.Preload("Children").First(&cat, id).Error
	return &cat, err
}

func (r *Repository) FindBySlug(slug string) (*Category, error) {
	var cat Category
	err := r.db.Preload("Children").Where("slug = ?", slug).First(&cat).Error
	return &cat, err
}

func (r *Repository) FindAll() ([]Category, error) {
	var categories []Category
	err := r.db.Where("parent_id IS NULL").
		Preload("Children").
		Order("sort_order ASC").
		Find(&categories).Error
	return categories, err
}

func (r *Repository) Update(category *Category) error {
	return r.db.Save(category).Error
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&Category{}, id).Error
}

func (r *Repository) ExistsBySlug(slug string) (bool, error) {
	var count int64
	err := r.db.Model(&Category{}).Where("slug = ?", slug).Count(&count).Error
	return count > 0, err
}
