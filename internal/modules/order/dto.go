package order

type CreateOrderRequest struct {
	AddressID uint   `json:"address_id" validate:"required"`
	Note      string `json:"note"`
}

type UpdateOrderStatusRequest struct {
	Status OrderStatus `json:"status" validate:"required"`
}

type OrderResponse struct {
	ID          uint                `json:"id"`
	UserID      uint                `json:"user_id"`
	Status      OrderStatus         `json:"status"`
	TotalAmount float64             `json:"total_amount"`
	AddressID   uint                `json:"address_id"`
	Note        string              `json:"note"`
	Items       []OrderItemResponse `json:"items"`
	CreatedAt   string              `json:"created_at"`
}

type OrderItemResponse struct {
	ID        uint    `json:"id"`
	ProductID uint    `json:"product_id"`
	VariantID *uint   `json:"variant_id,omitempty"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Quantity  int     `json:"quantity"`
	Subtotal  float64 `json:"subtotal"`
}

func ToOrderResponse(o *Order) OrderResponse {
	resp := OrderResponse{
		ID:          o.ID,
		UserID:      o.UserID,
		Status:      o.Status,
		TotalAmount: o.TotalAmount,
		AddressID:   o.AddressID,
		Note:        o.Note,
		CreatedAt:   o.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	if len(o.Items) > 0 {
		resp.Items = make([]OrderItemResponse, len(o.Items))
		for i, item := range o.Items {
			resp.Items[i] = OrderItemResponse{
				ID:        item.ID,
				ProductID: item.ProductID,
				VariantID: item.VariantID,
				Name:      item.Name,
				Price:     item.Price,
				Quantity:  item.Quantity,
				Subtotal:  item.Price * float64(item.Quantity),
			}
		}
	}

	return resp
}
