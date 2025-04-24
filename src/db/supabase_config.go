package db

import (
	"fmt"
	"os"
	"strings"

	"github.com/spectrumwebco/django-go/src/core/settings"
)

type SupabaseConfig struct {
	ProjectURL string
	APIKey     string
	Database   string
	Schema     string
}

func LoadSupabaseConfig(config settings.BaseDatabase) (*SupabaseConfig, error) {
	projectURL := os.Getenv("SUPABASE_PROJECT_URL")
	apiKey := os.Getenv("SUPABASE_API_KEY")
	database := os.Getenv("SUPABASE_DATABASE")
	schema := os.Getenv("SUPABASE_SCHEMA")

	if projectURL == "" && config.Options != nil {
		if url, ok := config.Options["project_url"]; ok {
			projectURL = url
		}
	}

	if apiKey == "" && config.Options != nil {
		if key, ok := config.Options["api_key"]; ok {
			apiKey = key
		}
	}

	if database == "" {
		database = config.Name
	}

	if schema == "" && config.Options != nil {
		if s, ok := config.Options["schema"]; ok {
			schema = s
		}
	}

	if schema == "" {
		schema = "public"
	}

	if projectURL == "" {
		return nil, fmt.Errorf("supabase project URL is required")
	}

	if apiKey == "" {
		return nil, fmt.Errorf("supabase API key is required")
	}

	if !strings.HasPrefix(projectURL, "https://") {
		projectURL = "https://" + projectURL
	}

	return &SupabaseConfig{
		ProjectURL: projectURL,
		APIKey:     apiKey,
		Database:   database,
		Schema:     schema,
	}, nil
}

func (c *SupabaseConfig) GetConnectionString() string {
	parts := strings.Split(c.ProjectURL, ".")
	var projectID string
	if len(parts) >= 2 {
		projectID = parts[1]
	}

	return fmt.Sprintf("postgres://postgres:%s@db.%s.supabase.co:5432/%s?schema=%s",
		c.APIKey, projectID, c.Database, c.Schema)
}
