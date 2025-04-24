package db

import (
	"fmt"
	"log"

	"github.com/spectrumwebco/django-go/src/core/settings"
	"github.com/supabase-community/supabase-go"
)

type SupabaseDatabase struct {
	Config   settings.BaseDatabase
	Client   *supabase.Client
	ProjectURL string
	APIKey     string
}

func NewSupabaseDatabase(config settings.BaseDatabase) (*SupabaseDatabase, error) {
	projectURL, ok := config.Options["project_url"]
	if !ok {
		return nil, fmt.Errorf("supabase project_url not provided in database options")
	}

	apiKey, ok := config.Options["api_key"]
	if !ok {
		return nil, fmt.Errorf("supabase api_key not provided in database options")
	}

	client, err := supabase.NewClient(projectURL, apiKey, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create Supabase client: %v", err)
	}

	return &SupabaseDatabase{
		Config:     config,
		Client:     client,
		ProjectURL: projectURL,
		APIKey:     apiKey,
	}, nil
}

func (d *SupabaseDatabase) Query(modelName string, filters map[string]interface{}) ([]map[string]interface{}, error) {
	log.Printf("Querying Supabase model %s with filters: %v", modelName, filters)
	
	query := d.Client.DB.From(modelName)
	
	for key, value := range filters {
		query = query.Eq(key, value)
	}
	
	var results []map[string]interface{}
	err := query.Select("*").Execute(&results)
	if err != nil {
		return nil, fmt.Errorf("failed to query Supabase: %v", err)
	}
	
	return results, nil
}

func (d *SupabaseDatabase) Create(modelName string, data map[string]interface{}) (map[string]interface{}, error) {
	log.Printf("Creating Supabase model %s with data: %v", modelName, data)
	
	var result map[string]interface{}
	err := d.Client.DB.From(modelName).Insert(data).Execute(&result)
	if err != nil {
		return nil, fmt.Errorf("failed to create record in Supabase: %v", err)
	}
	
	return result, nil
}

func (d *SupabaseDatabase) Update(modelName string, modelID interface{}, data map[string]interface{}) error {
	log.Printf("Updating Supabase model %s with ID %v: %v", modelName, modelID, data)
	
	var result map[string]interface{}
	err := d.Client.DB.From(modelName).Update(data).Eq("id", modelID).Execute(&result)
	if err != nil {
		return fmt.Errorf("failed to update record in Supabase: %v", err)
	}
	
	return nil
}

func (d *SupabaseDatabase) Delete(modelName string, modelID interface{}) error {
	log.Printf("Deleting Supabase model %s with ID %v", modelName, modelID)
	
	var result map[string]interface{}
	err := d.Client.DB.From(modelName).Delete().Eq("id", modelID).Execute(&result)
	if err != nil {
		return fmt.Errorf("failed to delete record in Supabase: %v", err)
	}
	
	return nil
}
