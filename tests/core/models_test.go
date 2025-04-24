package core_test

import (
	"testing"

	"github.com/spectrumwebco/django-go/src/core/models"
	"github.com/spectrumwebco/django-go/src/core/settings"
)

type TestModel struct {
	models.Model
	Name        string
	Description string
	Active      bool
}

func TestModelDefinition(t *testing.T) {
	model := TestModel{
		Name:        "Test Model",
		Description: "This is a test model",
		Active:      true,
	}

	if model.Name != "Test Model" {
		t.Errorf("Expected Name to be %v, got %v", "Test Model", model.Name)
	}

	if model.Description != "This is a test model" {
		t.Errorf("Expected Description to be %v, got %v", "This is a test model", model.Description)
	}

	if !model.Active {
		t.Errorf("Expected Active to be %v, got %v", true, model.Active)
	}
}

func TestModelCRUD(t *testing.T) {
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

	model := TestModel{
		Name:        "Test Model",
		Description: "This is a test model",
		Active:      true,
	}

	result := db.Create(&model)
	if result.Error != nil {
		t.Fatalf("Failed to create test model: %v", result.Error)
	}

	if model.ID == 0 {
		t.Fatal("Expected model to have an ID")
	}

	var readModel TestModel
	result = db.First(&readModel, model.ID)
	if result.Error != nil {
		t.Fatalf("Failed to read test model: %v", result.Error)
	}

	if readModel.Name != model.Name {
		t.Errorf("Expected Name to be %v, got %v", model.Name, readModel.Name)
	}

	if readModel.Description != model.Description {
		t.Errorf("Expected Description to be %v, got %v", model.Description, readModel.Description)
	}

	if readModel.Active != model.Active {
		t.Errorf("Expected Active to be %v, got %v", model.Active, readModel.Active)
	}

	readModel.Name = "Updated Test Model"
	readModel.Description = "This is an updated test model"
	readModel.Active = false

	result = db.Save(&readModel)
	if result.Error != nil {
		t.Fatalf("Failed to update test model: %v", result.Error)
	}

	var updatedModel TestModel
	result = db.First(&updatedModel, model.ID)
	if result.Error != nil {
		t.Fatalf("Failed to read updated test model: %v", result.Error)
	}

	if updatedModel.Name != "Updated Test Model" {
		t.Errorf("Expected Name to be %v, got %v", "Updated Test Model", updatedModel.Name)
	}

	if updatedModel.Description != "This is an updated test model" {
		t.Errorf("Expected Description to be %v, got %v", "This is an updated test model", updatedModel.Description)
	}

	if updatedModel.Active {
		t.Errorf("Expected Active to be %v, got %v", false, updatedModel.Active)
	}

	result = db.Delete(&updatedModel)
	if result.Error != nil {
		t.Fatalf("Failed to delete test model: %v", result.Error)
	}

	var deletedModel TestModel
	result = db.First(&deletedModel, model.ID)
	if result.Error == nil {
		t.Fatal("Expected error when reading deleted model")
	}
}

func TestModelQueries(t *testing.T) {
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

	models := []TestModel{
		{Name: "Model 1", Description: "Description 1", Active: true},
		{Name: "Model 2", Description: "Description 2", Active: false},
		{Name: "Model 3", Description: "Description 3", Active: true},
	}

	for _, model := range models {
		result := db.Create(&model)
		if result.Error != nil {
			t.Fatalf("Failed to create test model: %v", result.Error)
		}
	}

	var allModels []TestModel
	result := db.Find(&allModels)
	if result.Error != nil {
		t.Fatalf("Failed to query all models: %v", result.Error)
	}

	if len(allModels) != 3 {
		t.Errorf("Expected 3 models, got %d", len(allModels))
	}

	var activeModels []TestModel
	result = db.Where("active = ?", true).Find(&activeModels)
	if result.Error != nil {
		t.Fatalf("Failed to query active models: %v", result.Error)
	}

	if len(activeModels) != 2 {
		t.Errorf("Expected 2 active models, got %d", len(activeModels))
	}

	var namedModels []TestModel
	result = db.Where("name LIKE ?", "Model%").Find(&namedModels)
	if result.Error != nil {
		t.Fatalf("Failed to query models by name: %v", result.Error)
	}

	if len(namedModels) != 3 {
		t.Errorf("Expected 3 models, got %d", len(namedModels))
	}
}
