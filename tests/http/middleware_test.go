package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spectrumwebco/django-go/src/core"
	"github.com/spectrumwebco/django-go/src/core/settings"
	"github.com/spectrumwebco/django-go/src/http/middleware"
)

func TestSessionMiddleware(t *testing.T) {
	config := settings.Config{
		Debug:        true,
		SecretKey:    "test-secret-key",
		AllowedHosts: []string{"localhost"},
		Database: settings.Database{
			Engine: "sqlite",
			Name:   ":memory:",
		},
	}

	app, err := core.NewApp(config)
	if err != nil {
		t.Fatalf("Failed to create app: %v", err)
	}

	app.UseMiddleware(middleware.SessionMiddleware())

	app.URLPatterns.Add("/session", func(c *core.Context) {
		session := c.GetSession()
		if session == nil {
			c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"error": "Session not found",
			})
			return
		}

		value, exists := session.Get("test")
		if !exists {
			session.Set("test", "value")
			session.Save()
			c.JSON(http.StatusOK, map[string]interface{}{
				"message": "Value set in session",
			})
			return
		}

		c.JSON(http.StatusOK, map[string]interface{}{
			"value": value,
		})
	})

	req, err := http.NewRequest("GET", "/session", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()

	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	expected := `{"message":"Value set in session"}`
	if w.Body.String() != expected {
		t.Errorf("Expected body %v, got %v", expected, w.Body.String())
	}

	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("No cookies set")
	}

	sessionCookie := cookies[0]

	req, err = http.NewRequest("GET", "/session", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	req.AddCookie(sessionCookie)

	w = httptest.NewRecorder()

	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	expected = `{"value":"value"}`
	if w.Body.String() != expected {
		t.Errorf("Expected body %v, got %v", expected, w.Body.String())
	}
}

func TestCSRFMiddleware(t *testing.T) {
	config := settings.Config{
		Debug:        true,
		SecretKey:    "test-secret-key",
		AllowedHosts: []string{"localhost"},
		Database: settings.Database{
			Engine: "sqlite",
			Name:   ":memory:",
		},
	}

	app, err := core.NewApp(config)
	if err != nil {
		t.Fatalf("Failed to create app: %v", err)
	}

	app.UseMiddleware(middleware.CSRFMiddleware())

	app.URLPatterns.Add("/csrf", func(c *core.Context) {
		token := c.GetCSRFToken()
		if token == "" {
			c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"error": "CSRF token not found",
			})
			return
		}

		c.JSON(http.StatusOK, map[string]interface{}{
			"csrf_token": token,
		})
	})

	app.URLPatterns.Add("/form", func(c *core.Context) {
		if !c.VerifyCSRFToken() {
			c.JSON(http.StatusForbidden, map[string]interface{}{
				"error": "CSRF verification failed",
			})
			return
		}

		c.JSON(http.StatusOK, map[string]interface{}{
			"message": "Form processed successfully",
		})
	})

	req, err := http.NewRequest("GET", "/csrf", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()

	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	csrfToken, ok := response["csrf_token"].(string)
	if !ok {
		t.Fatal("CSRF token not found in response")
	}

	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("No cookies set")
	}

	sessionCookie := cookies[0]

	req, err = http.NewRequest("POST", "/form", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	req.AddCookie(sessionCookie)
	req.Header.Set("X-CSRFToken", csrfToken)

	w = httptest.NewRecorder()

	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	expected := `{"message":"Form processed successfully"}`
	if w.Body.String() != expected {
		t.Errorf("Expected body %v, got %v", expected, w.Body.String())
	}

	req, err = http.NewRequest("POST", "/form", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	req.AddCookie(sessionCookie)

	w = httptest.NewRecorder()

	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Expected status code %v, got %v", http.StatusForbidden, w.Code)
	}

	expected = `{"error":"CSRF verification failed"}`
	if w.Body.String() != expected {
		t.Errorf("Expected body %v, got %v", expected, w.Body.String())
	}
}
