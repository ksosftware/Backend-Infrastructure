package category

type CreateCategoryRequest struct {
	Name      string `json:"name" validate:"required"`
	ParentID  *uint  `json:"parent_id"`
	IsActive  *bool  `json:"is_active"`
	SortOrder int    `json:"sort_order"`
}

type UpdateCategoryRequest struct {
	Name      string `json:"name"`
	ParentID  *uint  `json:"parent_id"`
	IsActive  *bool  `json:"is_active"`
	SortOrder *int   `json:"sort_order"`
}

type CategoryResponse struct {
	ID        uint               `json:"id"`
	Name      string             `json:"name"`
	Slug      string             `json:"slug"`
	ParentID  *uint              `json:"parent_id,omitempty"`
	Children  []CategoryResponse `json:"children,omitempty"`
	IsActive  bool               `json:"is_active"`
	SortOrder int                `json:"sort_order"`
}

func ToCategoryResponse(c *Category) CategoryResponse {
	resp := CategoryResponse{
		ID:        c.ID,
		Name:      c.Name,
		Slug:      c.Slug,
		ParentID:  c.ParentID,
		IsActive:  c.IsActive,
		SortOrder: c.SortOrder,
	}

	if len(c.Children) > 0 {
		resp.Children = make([]CategoryResponse, len(c.Children))
		for i, child := range c.Children {
			resp.Children[i] = ToCategoryResponse(&child)
		}
	}

	return resp
}
