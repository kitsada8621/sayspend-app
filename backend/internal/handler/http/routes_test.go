package http

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/domain"
)

type envelope struct {
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Errors  []struct {
		Field   string `json:"field"`
		Message string `json:"message"`
	} `json:"errors"`
	TraceID string `json:"traceId"`
}

// send performs one request against the app and returns the raw and decoded response.
func send(t *testing.T, app *fiber.App, method, path, language string) (int, string, envelope) {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if language != "" {
		req.Header.Set("Accept-Language", language)
	}
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("body %q is not an envelope: %v", body, err)
	}
	return res.StatusCode, string(body), env
}

func TestUnknownRouteReturnsLocalizedNotFound(t *testing.T) {
	app := NewApp(slog.New(slog.DiscardHandler), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)

	tests := []struct {
		name     string
		language string
		want     string
	}{
		{"no header defaults to Thai", "", "ไม่พบข้อมูลที่ต้องการ"},
		{"Thai", "th", "ไม่พบข้อมูลที่ต้องการ"},
		{"English", "en", "The requested resource was not found"},
		{"regional English from a browser", "en-US,en;q=0.9", "The requested resource was not found"},
		{"unsupported language", "fr", "ไม่พบข้อมูลที่ต้องการ"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body, env := send(t, app, "GET", "/nope", tt.language)

			if status != 404 || env.Status != 404 || env.Code != "NOT_FOUND" || env.Message != tt.want {
				t.Errorf("got %d %s", status, body)
			}
			if env.TraceID == "" {
				t.Error("traceId is empty")
			}
			// Field order is fixed and null fields are omitted.
			want := `{"status":404,"code":"NOT_FOUND","message":"` + tt.want + `","traceId":"` + env.TraceID + `"}`
			if body != want {
				t.Errorf("body = %s, want %s", body, want)
			}
		})
	}
}

func TestErrorsBecomeEnvelopes(t *testing.T) {
	var logs strings.Builder
	app := NewApp(slog.New(slog.NewJSONHandler(&logs, nil)), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	app.Get("/test/panic", func(fiber.Ctx) error { panic("boom") })
	app.Get("/test/unknown", func(fiber.Ctx) error { return errors.New("pq: relation users does not exist") })
	app.Get("/test/invalid", func(fiber.Ctx) error {
		return &domain.Error{
			Code:   domain.CodeValidation,
			Fields: []domain.FieldError{{Field: "amount", Rule: "required"}},
		}
	})

	for _, path := range []string{"/test/panic", "/test/unknown"} {
		status, body, env := send(t, app, "GET", path, "en")
		if status != 500 || env.Code != "INTERNAL_ERROR" || env.Message != "Something went wrong, please try again" {
			t.Errorf("%s: got %d %s", path, status, body)
		}
		if strings.Contains(body, "boom") || strings.Contains(body, "relation") {
			t.Errorf("%s leaks internals: %s", path, body)
		}
		if !strings.Contains(logs.String(), env.TraceID) {
			t.Errorf("%s: logs lack traceId %s", path, env.TraceID)
		}
	}

	status, body, env := send(t, app, "GET", "/test/invalid?token=s3cr3t", "en")
	if status != 400 || env.Code != "VALIDATION_ERROR" {
		t.Fatalf("got %d %s", status, body)
	}
	if len(env.Errors) != 1 || env.Errors[0].Field != "amount" || env.Errors[0].Message != "This field is required" {
		t.Errorf("errors = %+v", env.Errors)
	}
	if strings.Contains(logs.String(), "s3cr3t") {
		t.Error("logs contain the query string")
	}
}
