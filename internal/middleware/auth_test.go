package middleware

import (
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"backend-template/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func testJWTConfig() *config.JWTConfig {
	return &config.JWTConfig{
		AccessSecret:        "test-access-secret",
		RefreshSecret:       "test-refresh-secret",
		AccessExpiryMinutes: 15 * time.Minute,
		RefreshExpiryDays:   7 * 24 * time.Hour,
	}
}

func generateTestToken(secret string, userID float64, role string, expired bool) string {
	exp := time.Now().Add(1 * time.Hour)
	if expired {
		exp = time.Now().Add(-1 * time.Hour)
	}

	claims := jwt.MapClaims{
		"sub":  userID,
		"role": role,
		"exp":  exp.Unix(),
		"iat":  time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	str, _ := token.SignedString([]byte(secret))
	return str
}

func TestProtected_ValidToken(t *testing.T) {
	cfg := testJWTConfig()
	mw := NewAuthMiddleware(cfg)

	app := fiber.New()
	app.Use(mw.Protected())
	app.Get("/test", func(c *fiber.Ctx) error {
		userID := c.Locals("userID")
		if userID == nil {
			t.Error("userID nil olmamalı")
		}
		return c.SendStatus(200)
	})

	token := generateTestToken(cfg.AccessSecret, 1, "USER", false)
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test hatası: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("beklenen 200, gelen %d", resp.StatusCode)
	}
}

func TestProtected_NoToken(t *testing.T) {
	cfg := testJWTConfig()
	mw := NewAuthMiddleware(cfg)

	app := fiber.New()
	app.Use(mw.Protected())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendStatus(200)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)

	if resp.StatusCode != 401 {
		t.Errorf("beklenen 401, gelen %d", resp.StatusCode)
	}
}

func TestProtected_InvalidFormat(t *testing.T) {
	cfg := testJWTConfig()
	mw := NewAuthMiddleware(cfg)

	app := fiber.New()
	app.Use(mw.Protected())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendStatus(200)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "InvalidFormat token123")
	resp, _ := app.Test(req)

	if resp.StatusCode != 401 {
		t.Errorf("beklenen 401, gelen %d", resp.StatusCode)
	}
}

func TestProtected_ExpiredToken(t *testing.T) {
	cfg := testJWTConfig()
	mw := NewAuthMiddleware(cfg)

	app := fiber.New()
	app.Use(mw.Protected())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendStatus(200)
	})

	token := generateTestToken(cfg.AccessSecret, 1, "USER", true)
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	resp, _ := app.Test(req)

	if resp.StatusCode != 401 {
		t.Errorf("beklenen 401, gelen %d", resp.StatusCode)
	}
}

func TestProtected_WrongSecret(t *testing.T) {
	cfg := testJWTConfig()
	mw := NewAuthMiddleware(cfg)

	app := fiber.New()
	app.Use(mw.Protected())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendStatus(200)
	})

	token := generateTestToken("wrong-secret", 1, "USER", false)
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	resp, _ := app.Test(req)

	if resp.StatusCode != 401 {
		t.Errorf("beklenen 401, gelen %d", resp.StatusCode)
	}
}

func TestAdminOnly_Admin(t *testing.T) {
	cfg := testJWTConfig()
	mw := NewAuthMiddleware(cfg)

	app := fiber.New()
	app.Use(mw.Protected())
	app.Use(mw.AdminOnly())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendStatus(200)
	})

	token := generateTestToken(cfg.AccessSecret, 1, "ADMIN", false)
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	resp, _ := app.Test(req)

	if resp.StatusCode != 200 {
		t.Errorf("beklenen 200, gelen %d", resp.StatusCode)
	}
}

func TestAdminOnly_RegularUser(t *testing.T) {
	cfg := testJWTConfig()
	mw := NewAuthMiddleware(cfg)

	app := fiber.New()
	app.Use(mw.Protected())
	app.Use(mw.AdminOnly())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendStatus(200)
	})

	token := generateTestToken(cfg.AccessSecret, 1, "USER", false)
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	resp, _ := app.Test(req)

	if resp.StatusCode != 403 {
		t.Errorf("beklenen 403, gelen %d", resp.StatusCode)
	}
}
