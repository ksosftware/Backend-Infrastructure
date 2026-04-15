package product

type CreateProductRequest struct {
	Name        string                  `json:"name" validate:"required"`
	Description string                  `json:"description"`
	Price       float64                 `json:"price" validate:"required,gt=0"`
	Stock       int                     `json:"stock" validate:"min=0"`
	CategoryID  uint                    `json:"category_id" validate:"required"`
	Images      string                  `json:"images"`
	IsActive    *bool                   `json:"is_active"`
	Variants    []CreateVariantRequest  `json:"variants"`
}

type UpdateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       *float64 `json:"price"`
	Stock       *int    `json:"stock"`
	CategoryID  *uint   `json:"category_id"`
	Images      string  `json:"images"`
	IsActive    *bool   `json:"is_active"`
}

type CreateVariantRequest struct {
	SKU   string  `json:"sku" validate:"required"`
	Name  string  `json:"name" validate:"required"`
	Price float64 `json:"price" validate:"required,gt=0"`
	Stock int     `json:"stock" validate:"min=0"`
}

type ProductResponse struct {
	ID          uint              `json:"id"`
	Name        string            `json:"name"`
	Slug        string            `json:"slug"`
	Description string            `json:"description"`
	Price       float64           `json:"price"`
	Stock       int               `json:"stock"`
	CategoryID  uint              `json:"category_id"`
	Images      string            `json:"images"`
	IsActive    bool              `json:"is_active"`
	Variants    []VariantResponse `json:"variants,omitempty"`
}

type VariantResponse struct {
	ID    uint    `json:"id"`
	SKU   string  `json:"sku"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

func ToProductResponse(p *Product) ProductResponse {
	resp := ProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		Slug:        p.Slug,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		CategoryID:  p.CategoryID,
		Images:      p.Images,
		IsActive:    p.IsActive,
	}

	if len(p.Variants) > 0 {
		resp.Variants = make([]VariantResponse, len(p.Variants))
		for i, v := range p.Variants {
			resp.Variants[i] = VariantResponse{
				ID:    v.ID,
				SKU:   v.SKU,
				Name:  v.Name,
				Price: v.Price,
				Stock: v.Stock,
			}
		}
	}

	return resp
}
