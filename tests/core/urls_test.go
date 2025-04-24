package core_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spectrumwebco/django-go/src/core"
	"github.com/spectrumwebco/django-go/src/core/settings"
	"github.com/spectrumwebco/django-go/src/core/urls"
)

func TestURLPatterns(t *testing.T) {
	patterns := urls.NewURLPatterns()

	patterns.Add("/", func(c *core.Context) {
		c.JSON(http.StatusOK, map[string]interface{}{
			"message": "Home",
		})
	})

	patterns.Add("/users/<int:id>/", func(c *core.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, map[string]interface{}{
			"message": "User",
			"id":      id,
		})
	})

	patterns.Add("/articles/<slug:slug>/", func(c *core.Context) {
		slug := c.Param("slug")
		c.JSON(http.StatusOK, map[string]interface{}{
			"message": "Article",
			"slug":    slug,
		})
	})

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

	app.URLPatterns = patterns

	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	expected := `{"message":"Home"}`
	if w.Body.String() != expected {
		t.Errorf("Expected body %v, got %v", expected, w.Body.String())
	}

	req, err = http.NewRequest("GET", "/users/123/", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w = httptest.NewRecorder()
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	expected = `{"id":"123","message":"User"}`
	if w.Body.String() != expected {
		t.Errorf("Expected body %v, got %v", expected, w.Body.String())
	}

	req, err = http.NewRequest("GET", "/articles/test-article/", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w = httptest.NewRecorder()
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	expected = `{"message":"Article","slug":"test-article"}`
	if w.Body.String() != expected {
		t.Errorf("Expected body %v, got %v", expected, w.Body.String())
	}

	req, err = http.NewRequest("GET", "/non-existent/", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w = httptest.NewRecorder()
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status code %v, got %v", http.StatusNotFound, w.Code)
	}
}

func TestURLReverse(t *testing.T) {
	patterns := urls.NewURLPatterns()

	patterns.AddNamed("home", "/", func(c *core.Context) {
		c.JSON(http.StatusOK, map[string]interface{}{
			"message": "Home",
		})
	})

	patterns.AddNamed("user_detail", "/users/<int:id>/", func(c *core.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, map[string]interface{}{
			"message": "User",
			"id":      id,
		})
	})

	patterns.AddNamed("article_detail", "/articles/<slug:slug>/", func(c *core.Context) {
		slug := c.Param("slug")
		c.JSON(http.StatusOK, map[string]interface{}{
			"message": "Article",
			"slug":    slug,
		})
	})

	url, err := patterns.Reverse("home")
	if err != nil {
		t.Fatalf("Failed to reverse URL: %v", err)
	}

	if url != "/" {
		t.Errorf("Expected URL %v, got %v", "/", url)
	}

	url, err = patterns.Reverse("user_detail", map[string]string{
		"id": "123",
	})
	if err != nil {
		t.Fatalf("Failed to reverse URL: %v", err)
	}

	if url != "/users/123/" {
		t.Errorf("Expected URL %v, got %v", "/users/123/", url)
	}

	url, err = patterns.Reverse("article_detail", map[string]string{
		"slug": "test-article",
	})
	if err != nil {
		t.Fatalf("Failed to reverse URL: %v", err)
	}

	if url != "/articles/test-article/" {
		t.Errorf("Expected URL %v, got %v", "/articles/test-article/", url)
	}

	_, err = patterns.Reverse("non_existent")
	if err == nil {
		t.Fatal("Expected error when reversing non-existent URL")
	}

	_, err = patterns.Reverse("user_detail")
	if err == nil {
		t.Fatal("Expected error when reversing URL with missing parameters")
	}
}
