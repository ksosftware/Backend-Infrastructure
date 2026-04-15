package payment

type InitPaymentRequest struct {
	OrderID uint `json:"order_id" validate:"required"`
}

type PayTRCallbackRequest struct {
	MerchantOID    string `json:"merchant_oid" form:"merchant_oid"`
	Status         string `json:"status" form:"status"`
	TotalAmount    string `json:"total_amount" form:"total_amount"`
	Hash           string `json:"hash" form:"hash"`
	FailedReasonCode string `json:"failed_reason_code" form:"failed_reason_code"`
	FailedReasonMsg  string `json:"failed_reason_msg" form:"failed_reason_msg"`
	TestMode       string `json:"test_mode" form:"test_mode"`
	PaymentType    string `json:"payment_type" form:"payment_type"`
}

type PaymentResponse struct {
	ID          uint          `json:"id"`
	OrderID     uint          `json:"order_id"`
	Amount      float64       `json:"amount"`
	Status      PaymentStatus `json:"status"`
	MerchantOID string        `json:"merchant_oid"`
	CreatedAt   string        `json:"created_at"`
}

type PayTRTokenResponse struct {
	Token   string `json:"token"`
	IframeURL string `json:"iframe_url"`
}

func ToPaymentResponse(p *Payment) PaymentResponse {
	return PaymentResponse{
		ID:          p.ID,
		OrderID:     p.OrderID,
		Amount:      p.Amount,
		Status:      p.Status,
		MerchantOID: p.MerchantOID,
		CreatedAt:   p.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}
