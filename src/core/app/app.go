package app

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/spectrumwebco/django-go/src/core/models"
	"github.com/spectrumwebco/django-go/src/core/settings"
	"github.com/spectrumwebco/django-go/src/core/urls"
	"github.com/spectrumwebco/django-go/src/db"
)

type App struct {
	Config    settings.Config
	DB        *db.Database
	URLRouter *urls.ResolverRouter
}

func NewApp(config settings.Config) (*App, error) {
	database, err := db.NewDatabase(config.Database)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %v", err)
	}

	router := urls.NewResolverRouter()

	app := &App{
		Config:    config,
		DB:        database,
		URLRouter: router,
	}

	if err := app.initializeApps(); err != nil {
		return nil, fmt.Errorf("failed to initialize apps: %v", err)
	}

	return app, nil
}

func (a *App) RegisterRoutes(router *gin.Engine) {
	a.URLRouter.Register(router)
}

func (a *App) ExecuteCommand(command string, args []string) (string, error) {
	log.Printf("Executing command: %s %v", command, args)
	
	
	return fmt.Sprintf("Executed command: %s %v", command, args), nil
}

func (a *App) initializeApps() error {
	for _, appName := range a.Config.InstalledApps {
		log.Printf("Initializing app: %s", appName)
		
	}
	
	return nil
}

func (a *App) GetModels() []models.Model {
	return []models.Model{}
}

func (a *App) GetTemplatesDirs() []string {
	dirs := []string{a.Config.TemplateDir}
	
	for _, appName := range a.Config.InstalledApps {
		dirs = append(dirs, fmt.Sprintf("%s/templates", appName))
	}
	
	return dirs
}
