package main

import (
	"time"

	"github.com/spectrumwebco/django-go/src/admin"
	"github.com/spectrumwebco/django-go/src/core"
	"github.com/spectrumwebco/django-go/src/core/models"
	"github.com/spectrumwebco/django-go/src/core/settings"
)

type Article struct {
	models.Model
	Title         string    `gorm:"size:200"`
	Slug          string    `gorm:"size:200;uniqueIndex"`
	Content       string    `gorm:"type:text"`
	PublishedDate time.Time
	IsPublished   bool
}

type Category struct {
	models.Model
	Name        string    `gorm:"size:100"`
	Description string    `gorm:"type:text"`
	Articles    []Article `gorm:"many2many:category_articles;"`
}

func main() {
	app := core.NewApp(settings.Config{
		Debug:        true,
		SecretKey:    "admin-example-secret-key",
		AllowedHosts: []string{"localhost"},
		Database: settings.Database{
			Engine: "sqlite",
			Name:   "admin_example.sqlite3",
		},
		InstalledApps: []string{
			"github.com/spectrumwebco/django-go/src/admin",
			"github.com/spectrumwebco/django-go/src/auth",
		},
		Middleware: []string{
			"github.com/spectrumwebco/django-go/src/http/middleware.SessionMiddleware",
			"github.com/spectrumwebco/django-go/src/http/middleware.AuthenticationMiddleware",
			"github.com/spectrumwebco/django-go/src/http/middleware.CSRFMiddleware",
		},
	})

	admin.Register(&Article{}, &admin.ModelAdmin{
		ListDisplay:  []string{"Title", "Slug", "PublishedDate", "IsPublished"},
		SearchFields: []string{"Title", "Content"},
		ListFilter:   []string{"IsPublished", "PublishedDate"},
		Ordering:     []string{"-PublishedDate"},
		FieldSets: []admin.FieldSet{
			{
				Name:   "Content",
				Fields: []string{"Title", "Slug", "Content"},
			},
			{
				Name:   "Publishing",
				Fields: []string{"PublishedDate", "IsPublished"},
			},
		},
	})

	admin.Register(&Category{}, &admin.ModelAdmin{
		ListDisplay:  []string{"Name"},
		SearchFields: []string{"Name", "Description"},
	})

	app.OnStart(func() {
		admin.CreateSuperUser("admin", "admin@example.com", "password")
	})

	app.Run(":8000")
}
