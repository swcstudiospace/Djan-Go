package core

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/spectrumwebco/django-go/src/core/settings"
	"github.com/spectrumwebco/django-go/src/core/urls"
	"github.com/spectrumwebco/django-go/src/db"
)

type App struct {
	Config      settings.Config
	Router      *gin.Engine
	URLPatterns *urls.Router
	DB          db.Database
	startFuncs  []func()
}

type Context struct {
	*gin.Context
}

func NewApp(config settings.Config) *App {
	if config.Debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	urlPatterns := urls.NewRouter()

	app := &App{
		Config:      config,
		Router:      router,
		URLPatterns: urlPatterns,
		startFuncs:  []func(){},
	}

	app.initDB()

	app.initMiddleware()

	app.initStatic()

	app.initTemplates()

	app.initURLPatterns()

	return app
}

func (a *App) Run(addr string) {
	for _, fn := range a.startFuncs {
		fn()
	}

	log.Printf("Starting server on %s", addr)
	if err := a.Router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func (a *App) OnStart(fn func()) {
	a.startFuncs = append(a.startFuncs, fn)
}

func (a *App) initDB() {
	var err error
	a.DB, err = db.Connect(a.Config.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if a.Config.Debug {
		a.DB.AutoMigrate()
	}
}

func (a *App) initMiddleware() {
}

func (a *App) initStatic() {
	if a.Config.StaticURL != "" && a.Config.StaticRoot != "" {
		a.Router.Static(a.Config.StaticURL, a.Config.StaticRoot)
	}
}

func (a *App) initTemplates() {
	if a.Config.TemplateDir != "" {
		a.Router.LoadHTMLGlob(fmt.Sprintf("%s/*", a.Config.TemplateDir))
	}
}

func (a *App) initURLPatterns() {
	a.URLPatterns.Register(a.Router)
}

func (c *Context) RenderTemplate(name string, data interface{}) {
	c.HTML(http.StatusOK, name, data)
}

func (c *Context) NotFound() {
	c.AbortWithStatus(http.StatusNotFound)
}
