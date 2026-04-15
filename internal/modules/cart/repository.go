package cart

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindOrCreateByUserID(userID uint) (*Cart, error) {
	var c Cart
	err := r.db.Where("user_id = ?", userID).
		Preload("Items").
		FirstOrCreate(&c, Cart{UserID: userID}).Error
	return &c, err
}

func (r *Repository) FindByUserID(userID uint) (*Cart, error) {
	var c Cart
	err := r.db.Where("user_id = ?", userID).
		Preload("Items").
		First(&c).Error
	return &c, err
}

func (r *Repository) AddItem(item *CartItem) error {
	return r.db.Create(item).Error
}

func (r *Repository) FindItem(cartID, productID uint, variantID *uint) (*CartItem, error) {
	var item CartItem
	query := r.db.Where("cart_id = ? AND product_id = ?", cartID, productID)
	if variantID != nil {
		query = query.Where("variant_id = ?", *variantID)
	} else {
		query = query.Where("variant_id IS NULL")
	}
	err := query.First(&item).Error
	return &item, err
}

func (r *Repository) UpdateItem(item *CartItem) error {
	return r.db.Save(item).Error
}

func (r *Repository) DeleteItem(id, cartID uint) error {
	return r.db.Where("id = ? AND cart_id = ?", id, cartID).Delete(&CartItem{}).Error
}

func (r *Repository) ClearCart(cartID uint) error {
	return r.db.Where("cart_id = ?", cartID).Delete(&CartItem{}).Error
}

func (r *Repository) GetCartItems(cartID uint) ([]CartItem, error) {
	var items []CartItem
	err := r.db.Where("cart_id = ?", cartID).Find(&items).Error
	return items, err
}
