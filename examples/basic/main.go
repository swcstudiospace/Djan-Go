package main

import (
	"github.com/spectrumwebco/django-go/src/core"
	"github.com/spectrumwebco/django-go/src/core/settings"
)

func main() {
	app := core.NewApp(settings.Config{
		Debug:        true,
		SecretKey:    "example-secret-key",
		AllowedHosts: []string{"localhost"},
		Database: settings.Database{
			Engine: "sqlite",
			Name:   "db.sqlite3",
		},
		InstalledApps: []string{
			"github.com/spectrumwebco/django-go/src/admin",
			"github.com/spectrumwebco/django-go/src/auth",
		},
		Middleware: []string{
			"github.com/spectrumwebco/django-go/src/http/middleware.SessionMiddleware",
			"github.com/spectrumwebco/django-go/src/http/middleware.CSRFMiddleware",
		},
	})

	app.URLPatterns.Add("/", func(c *core.Context) {
		c.RenderTemplate("index.html", map[string]interface{}{
			"title": "Welcome to Django-Go",
		})
	})

	app.Run(":8000")
}
