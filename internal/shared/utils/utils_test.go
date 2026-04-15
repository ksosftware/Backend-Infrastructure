package utils

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello World", "hello-world"},
		{"Türkçe Karakter", "turkce-karakter"},
		{"  spaces  ", "spaces"},
		{"multiple---dashes", "multiple-dashes"},
		{"UPPERCASE", "uppercase"},
		{"test123", "test123"},
		{"a & b", "a-b"},
		{"special!@#chars", "special-chars"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := Slugify(tt.input)
			if result != tt.expected {
				t.Errorf("Slugify(%q) = %q, beklenen %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestTotalPages(t *testing.T) {
	tests := []struct {
		total    int64
		perPage  int
		expected int
	}{
		{0, 20, 0},
		{1, 20, 1},
		{20, 20, 1},
		{21, 20, 2},
		{100, 10, 10},
		{101, 10, 11},
	}

	for _, tt := range tests {
		result := TotalPages(tt.total, tt.perPage)
		if result != tt.expected {
			t.Errorf("TotalPages(%d, %d) = %d, beklenen %d", tt.total, tt.perPage, result, tt.expected)
		}
	}
}

func TestGetPagination(t *testing.T) {
	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		p := GetPagination(c)
		if p.Page != 2 || p.PerPage != 10 || p.Offset != 10 {
			t.Errorf("beklenen Page=2 PerPage=10 Offset=10, gelen Page=%d PerPage=%d Offset=%d", p.Page, p.PerPage, p.Offset)
		}
		return nil
	})

	req := httptest.NewRequest("GET", "/test?page=2&per_page=10", nil)
	_, _ = app.Test(req)
}

func TestGetPagination_Defaults(t *testing.T) {
	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		p := GetPagination(c)
		if p.Page != 1 || p.PerPage != 20 || p.Offset != 0 {
			t.Errorf("beklenen Page=1 PerPage=20 Offset=0, gelen Page=%d PerPage=%d Offset=%d", p.Page, p.PerPage, p.Offset)
		}
		return nil
	})

	req := httptest.NewRequest("GET", "/test", nil)
	_, _ = app.Test(req)
}

func TestGetPagination_InvalidValues(t *testing.T) {
	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		p := GetPagination(c)
		if p.Page != 1 {
			t.Errorf("negatif page için beklenen 1, gelen %d", p.Page)
		}
		if p.PerPage != 20 {
			t.Errorf("aşırı perPage için beklenen 20, gelen %d", p.PerPage)
		}
		return nil
	})

	req := httptest.NewRequest("GET", "/test?page=-1&per_page=200", nil)
	_, _ = app.Test(req)
}

func TestGetIDParam(t *testing.T) {
	app := fiber.New()
	app.Get("/test/:id", func(c *fiber.Ctx) error {
		id, err := GetIDParam(c)
		if err != nil {
			t.Errorf("beklenmeyen hata: %v", err)
		}
		if id != 42 {
			t.Errorf("beklenen 42, gelen %d", id)
		}
		return nil
	})

	req := httptest.NewRequest("GET", "/test/42", nil)
	_, _ = app.Test(req)
}

func TestGetIDParam_Invalid(t *testing.T) {
	app := fiber.New()
	app.Get("/test/:id", func(c *fiber.Ctx) error {
		_, err := GetIDParam(c)
		if err == nil {
			t.Error("geçersiz ID için hata bekleniyordu")
		}
		return nil
	})

	req := httptest.NewRequest("GET", "/test/abc", nil)
	_, _ = app.Test(req)
}
