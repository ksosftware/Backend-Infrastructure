package errors

import "net/http"

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

func New(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

var (
	ErrNotFound          = New(http.StatusNotFound, "Kayıt bulunamadı")
	ErrBadRequest        = New(http.StatusBadRequest, "Geçersiz istek")
	ErrUnauthorized      = New(http.StatusUnauthorized, "Yetkisiz erişim")
	ErrForbidden         = New(http.StatusForbidden, "Bu işlem için yetkiniz yok")
	ErrInternalServer    = New(http.StatusInternalServerError, "Sunucu hatası")
	ErrConflict          = New(http.StatusConflict, "Kayıt zaten mevcut")
	ErrValidation        = New(http.StatusUnprocessableEntity, "Doğrulama hatası")
	ErrTooManyRequests   = New(http.StatusTooManyRequests, "Çok fazla istek gönderildi")
	ErrInvalidCredentials = New(http.StatusUnauthorized, "Geçersiz e-posta veya şifre")
	ErrTokenExpired      = New(http.StatusUnauthorized, "Token süresi dolmuş")
	ErrInvalidToken      = New(http.StatusUnauthorized, "Geçersiz token")
	ErrInsufficientStock = New(http.StatusBadRequest, "Yetersiz stok")
	ErrPaymentFailed     = New(http.StatusBadRequest, "Ödeme başarısız")
)
