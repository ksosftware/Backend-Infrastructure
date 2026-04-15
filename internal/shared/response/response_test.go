package response

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	apperr "backend-template/internal/shared/errors"

	"github.com/gofiber/fiber/v2"
)

func setupApp() *fiber.App {
	return fiber.New()
}

func parseBody(t *testing.T, resp *fiber.Response, body io.ReadCloser) Response {
	t.Helper()
	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatalf("body okuma hatası: %v", err)
	}
	var r Response
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatalf("JSON parse hatası: %v, body: %s", err, string(data))
	}
	return r
}

func TestSuccess(t *testing.T) {
	app := setupApp()
	app.Get("/test", func(c *fiber.Ctx) error {
		return Success(c, map[string]string{"key": "value"})
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test hatası: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("beklenen status 200, gelen %d", resp.StatusCode)
	}

	r := parseBody(t, nil, resp.Body)
	if !r.Success {
		t.Error("success true olmalıydı")
	}
}

func TestSuccessWithMessage(t *testing.T) {
	app := setupApp()
	app.Get("/test", func(c *fiber.Ctx) error {
		return SuccessWithMessage(c, "işlem başarılı", nil)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)

	r := parseBody(t, nil, resp.Body)
	if r.Message != "işlem başarılı" {
		t.Errorf("beklenen 'işlem başarılı', gelen '%s'", r.Message)
	}
}

func TestCreated(t *testing.T) {
	app := setupApp()
	app.Post("/test", func(c *fiber.Ctx) error {
		return Created(c, map[string]string{"id": "1"})
	})

	req := httptest.NewRequest("POST", "/test", nil)
	resp, _ := app.Test(req)

	if resp.StatusCode != 201 {
		t.Errorf("beklenen status 201, gelen %d", resp.StatusCode)
	}
}

func TestNoContent(t *testing.T) {
	app := setupApp()
	app.Delete("/test", func(c *fiber.Ctx) error {
		return NoContent(c)
	})

	req := httptest.NewRequest("DELETE", "/test", nil)
	resp, _ := app.Test(req)

	if resp.StatusCode != 204 {
		t.Errorf("beklenen status 204, gelen %d", resp.StatusCode)
	}
}

func TestError_AppError(t *testing.T) {
	app := setupApp()
	app.Get("/test", func(c *fiber.Ctx) error {
		return Error(c, apperr.ErrNotFound)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)

	if resp.StatusCode != 404 {
		t.Errorf("beklenen status 404, gelen %d", resp.StatusCode)
	}

	r := parseBody(t, nil, resp.Body)
	if r.Success {
		t.Error("success false olmalıydı")
	}
}

func TestError_GenericError(t *testing.T) {
	app := setupApp()
	app.Get("/test", func(c *fiber.Ctx) error {
		return Error(c, fiber.ErrBadGateway)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)

	if resp.StatusCode != 500 {
		t.Errorf("beklenen status 500, gelen %d", resp.StatusCode)
	}
}

func TestValidationError(t *testing.T) {
	app := setupApp()
	app.Post("/test", func(c *fiber.Ctx) error {
		return ValidationError(c, "alan zorunludur")
	})

	req := httptest.NewRequest("POST", "/test", nil)
	resp, _ := app.Test(req)

	if resp.StatusCode != 422 {
		t.Errorf("beklenen status 422, gelen %d", resp.StatusCode)
	}

	r := parseBody(t, nil, resp.Body)
	if r.Message != "alan zorunludur" {
		t.Errorf("beklenen 'alan zorunludur', gelen '%s'", r.Message)
	}
}

func TestSuccessWithMeta(t *testing.T) {
	app := setupApp()
	app.Get("/test", func(c *fiber.Ctx) error {
		return SuccessWithMeta(c, []string{"a", "b"}, &Meta{
			Page:       1,
			PerPage:    10,
			Total:      2,
			TotalPages: 1,
		})
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)

	if resp.StatusCode != 200 {
		t.Errorf("beklenen status 200, gelen %d", resp.StatusCode)
	}
}
