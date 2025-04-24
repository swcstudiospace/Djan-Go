package admin_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spectrumwebco/django-go/src/admin"
	"github.com/spectrumwebco/django-go/src/core"
	"github.com/spectrumwebco/django-go/src/core/models"
	"github.com/spectrumwebco/django-go/src/core/settings"
)

type TestModel struct {
	models.Model
	Name        string
	Description string
	Active      bool
}

func TestAdminRegistration(t *testing.T) {
	config := settings.Database{
		Engine: "sqlite",
		Name:   ":memory:",
	}

	db, err := models.InitDB(config)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	err = db.AutoMigrate(&TestModel{})
	if err != nil {
		t.Fatalf("Failed to create test model table: %v", err)
	}

	app, err := core.NewApp(settings.Config{
		Debug:        true,
		SecretKey:    "test-secret-key",
		AllowedHosts: []string{"localhost"},
		Database:     config,
		InstalledApps: []string{
			"github.com/spectrumwebco/django-go/src/admin",
		},
	})
	if err != nil {
		t.Fatalf("Failed to create app: %v", err)
	}

	adminSite := admin.NewAdminSite(app)

	adminSite.Register("TestModel", &TestModel{})

	if !adminSite.IsRegistered("TestModel") {
		t.Error("Expected TestModel to be registered")
	}

	req, err := http.NewRequest("GET", "/admin/", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()

	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	if !bytes.Contains(w.Body.Bytes(), []byte("TestModel")) {
		t.Error("Expected response to contain 'TestModel'")
	}
}

func TestAdminModelCRUD(t *testing.T) {
	config := settings.Database{
		Engine: "sqlite",
		Name:   ":memory:",
	}

	db, err := models.InitDB(config)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	err = db.AutoMigrate(&TestModel{})
	if err != nil {
		t.Fatalf("Failed to create test model table: %v", err)
	}

	app, err := core.NewApp(settings.Config{
		Debug:        true,
		SecretKey:    "test-secret-key",
		AllowedHosts: []string{"localhost"},
		Database:     config,
		InstalledApps: []string{
			"github.com/spectrumwebco/django-go/src/admin",
		},
	})
	if err != nil {
		t.Fatalf("Failed to create app: %v", err)
	}

	adminSite := admin.NewAdminSite(app)

	adminSite.Register("TestModel", &TestModel{})

	model := TestModel{
		Name:        "Test Model",
		Description: "This is a test model",
		Active:      true,
	}

	result := db.Create(&model)
	if result.Error != nil {
		t.Fatalf("Failed to create test model: %v", result.Error)
	}

	req, err := http.NewRequest("GET", "/admin/testmodel/", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	if !bytes.Contains(w.Body.Bytes(), []byte("Test Model")) {
		t.Error("Expected response to contain 'Test Model'")
	}

	req, err = http.NewRequest("GET", "/admin/testmodel/"+fmt.Sprint(model.ID)+"/", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w = httptest.NewRecorder()
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, w.Code)
	}

	if !bytes.Contains(w.Body.Bytes(), []byte("Test Model")) {
		t.Error("Expected response to contain 'Test Model'")
	}

	if !bytes.Contains(w.Body.Bytes(), []byte("This is a test model")) {
		t.Error("Expected response to contain 'This is a test model'")
	}
}
