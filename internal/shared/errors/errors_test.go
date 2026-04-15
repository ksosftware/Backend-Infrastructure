package errors

import (
	"net/http"
	"testing"
)

func TestNew(t *testing.T) {
	err := New(400, "bad request")
	if err.Code != 400 {
		t.Errorf("beklenen code 400, gelen %d", err.Code)
	}
	if err.Message != "bad request" {
		t.Errorf("beklenen message 'bad request', gelen '%s'", err.Message)
	}
}

func TestAppError_Error(t *testing.T) {
	err := New(500, "sunucu hatası")
	if err.Error() != "sunucu hatası" {
		t.Errorf("beklenen 'sunucu hatası', gelen '%s'", err.Error())
	}
}

func TestPredefinedErrors(t *testing.T) {
	tests := []struct {
		name    string
		err     *AppError
		code    int
		message string
	}{
		{"NotFound", ErrNotFound, http.StatusNotFound, "Kayıt bulunamadı"},
		{"BadRequest", ErrBadRequest, http.StatusBadRequest, "Geçersiz istek"},
		{"Unauthorized", ErrUnauthorized, http.StatusUnauthorized, "Yetkisiz erişim"},
		{"Forbidden", ErrForbidden, http.StatusForbidden, "Bu işlem için yetkiniz yok"},
		{"InternalServer", ErrInternalServer, http.StatusInternalServerError, "Sunucu hatası"},
		{"Conflict", ErrConflict, http.StatusConflict, "Kayıt zaten mevcut"},
		{"Validation", ErrValidation, http.StatusUnprocessableEntity, "Doğrulama hatası"},
		{"TooManyRequests", ErrTooManyRequests, http.StatusTooManyRequests, "Çok fazla istek gönderildi"},
		{"InvalidCredentials", ErrInvalidCredentials, http.StatusUnauthorized, "Geçersiz e-posta veya şifre"},
		{"TokenExpired", ErrTokenExpired, http.StatusUnauthorized, "Token süresi dolmuş"},
		{"InvalidToken", ErrInvalidToken, http.StatusUnauthorized, "Geçersiz token"},
		{"InsufficientStock", ErrInsufficientStock, http.StatusBadRequest, "Yetersiz stok"},
		{"PaymentFailed", ErrPaymentFailed, http.StatusBadRequest, "Ödeme başarısız"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Code != tt.code {
				t.Errorf("beklenen code %d, gelen %d", tt.code, tt.err.Code)
			}
			if tt.err.Message != tt.message {
				t.Errorf("beklenen message '%s', gelen '%s'", tt.message, tt.err.Message)
			}
		})
	}
}

func TestAppErrorImplementsError(t *testing.T) {
	var err error = New(400, "test")
	if err == nil {
		t.Error("error interface nil olmamalı")
	}
}
