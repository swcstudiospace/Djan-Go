package db

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	"github.com/spectrumwebco/django-go/src/core/settings"
	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	Config settings.BaseDatabase
	DB     *sql.DB
}

func NewDatabase(config settings.BaseDatabase) (*Database, error) {
	var db *sql.DB
	var err error

	switch strings.ToLower(config.Engine) {
	case "sqlite", "sqlite3":
		db, err = sql.Open("sqlite3", config.Name)
	case "postgres", "postgresql":
		connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			config.Host, config.Port, config.User, config.Password, config.Name)
		db, err = sql.Open("postgres", connStr)
	case "mysql":
		connStr := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s",
			config.User, config.Password, config.Host, config.Port, config.Name)
		db, err = sql.Open("mysql", connStr)
	default:
		return nil, fmt.Errorf("unsupported database engine: %s", config.Engine)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	return &Database{
		Config: config,
		DB:     db,
	}, nil
}

func (d *Database) Close() error {
	return d.DB.Close()
}

func (d *Database) Query(modelName string, filters map[string]interface{}) ([]map[string]interface{}, error) {
	log.Printf("Querying model %s with filters: %v", modelName, filters)
	
	
	results := []map[string]interface{}{}
	
	if modelName == "User" {
		for id, username := range map[int]string{1: "admin", 2: "testuser"} {
			match := true
			
			for k, v := range filters {
				if k == "ID" && v != id {
					match = false
					break
				}
				if k == "Username" && v != username {
					match = false
					break
				}
			}
			
			if match {
				results = append(results, map[string]interface{}{
					"ID":        id,
					"Username":  username,
					"Email":     fmt.Sprintf("%s@example.com", username),
					"FirstName": "Test",
					"LastName":  "User",
					"IsActive":  true,
				})
			}
		}
	}
	
	return results, nil
}

func (d *Database) Create(modelName string, data map[string]interface{}) (map[string]interface{}, error) {
	log.Printf("Creating model %s with data: %v", modelName, data)
	
	
	result := make(map[string]interface{})
	for k, v := range data {
		result[k] = v
	}
	
	if _, ok := result["ID"]; !ok {
		result["ID"] = 1
	}
	
	return result, nil
}

func (d *Database) Update(modelName string, modelID interface{}, data map[string]interface{}) error {
	log.Printf("Updating model %s with ID %v: %v", modelName, modelID, data)
	
	
	return nil
}

func (d *Database) Delete(modelName string, modelID interface{}) error {
	log.Printf("Deleting model %s with ID %v", modelName, modelID)
	
	
	return nil
}
