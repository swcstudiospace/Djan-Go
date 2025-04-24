package core_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spectrumwebco/django-go/src/core"
	"github.com/spectrumwebco/django-go/src/core/settings"
)

func TestNewApp(t *testing.T) {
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

	if app == nil {
		t.Fatal("App is nil")
	}

	if app.Config.Debug != config.Debug {
		t.Errorf("Expected Debug to be %v, got %v", config.Debug, app.Config.Debug)
	}

	if app.Config.SecretKey != config.SecretKey {
		t.Errorf("Expected SecretKey to be %v, got %v", config.SecretKey, app.Config.SecretKey)
	}

	if app.Router == nil {
		t.Fatal("Router is nil")
	}
}

func TestAppAddRoute(t *testing.T) {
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

	app.URLPatterns.Add("/test", func(c *core.Context) {
		c.JSON(http.StatusOK, map[string]interface{}{
			"message": "Hello, World!",
		})
	})

	req, err := http.NewRequest("GET", "/test", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()

	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	expected := `{"message":"Hello, World!"}`
	if w.Body.String() != expected {
		t.Errorf("Expected body %v, got %v", expected, w.Body.String())
	}
}

func TestAppMiddleware(t *testing.T) {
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

	app.UseMiddleware(func(c *core.Context) {
		c.Set("test", "value")
		c.Next()
	})

	app.URLPatterns.Add("/test", func(c *core.Context) {
		value, exists := c.Get("test")
		if !exists {
			c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"error": "Middleware not applied",
			})
			return
		}

		c.JSON(http.StatusOK, map[string]interface{}{
			"value": value,
		})
	})

	req, err := http.NewRequest("GET", "/test", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()

	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	expected := `{"value":"value"}`
	if w.Body.String() != expected {
		t.Errorf("Expected body %v, got %v", expected, w.Body.String())
	}
}
