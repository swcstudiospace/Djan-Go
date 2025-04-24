package admin

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spectrumwebco/django-go/src/auth"
	"github.com/spectrumwebco/django-go/src/core/models"
	"github.com/spectrumwebco/django-go/src/core/urls"
	"github.com/spectrumwebco/django-go/src/db"
)

type Site struct {
	Name        string
	Title       string
	URLPrefix   string
	IndexTitle  string
	SiteHeader  string
	SiteURL     string
	Router      *urls.Router
	Registry    map[string]*ModelAdmin
	DB          db.Database
	AuthBackend auth.Backend
}

type ModelAdmin struct {
	Model          interface{}
	ListDisplay    []string
	ListFilter     []string
	SearchFields   []string
	Ordering       []string
	DateHierarchy  string
	ListPerPage    int
	SaveAsNew      bool
	SaveOnTop      bool
	Inlines        []Inline
	Actions        []Action
	FieldSets      []FieldSet
	ExcludeFields  []string
	ReadOnlyFields []string
	site           *Site
}

type Inline struct {
	Model       interface{}
	ForeignKey  string
	ExtraFields int
	MaxNum      int
	MinNum      int
}

type Action struct {
	Name        string
	Description string
	Handler     func(*gin.Context, []interface{}) error
}

type FieldSet struct {
	Name    string
	Classes []string
	Fields  []string
}

var DefaultSite = NewSite("admin", "Django-Go Administration")

func NewSite(name, title string) *Site {
	return &Site{
		Name:        name,
		Title:       title,
		URLPrefix:   "/admin/",
		IndexTitle:  "Site administration",
		SiteHeader:  title,
		SiteURL:     "/",
		Router:      urls.NewRouter(),
		Registry:    make(map[string]*ModelAdmin),
		AuthBackend: auth.DefaultBackend,
	}
}

func Register(model interface{}, admin *ModelAdmin) {
	DefaultSite.Register(model, admin)
}

func (s *Site) Register(model interface{}, admin *ModelAdmin) {
	admin.Model = model

	if admin.ListPerPage == 0 {
		admin.ListPerPage = 100
	}

	admin.site = s

	modelType := reflect.TypeOf(model).Elem()
	modelName := modelType.Name()

	s.Registry[modelName] = admin

	s.registerURLPatterns(modelName, admin)
}

func (s *Site) registerURLPatterns(modelName string, admin *ModelAdmin) {
	modelURL := strings.ToLower(modelName)

	s.Router.Add(fmt.Sprintf("%s/", modelURL), admin.List, fmt.Sprintf("admin:%s_list", modelURL))

	s.Router.Add(fmt.Sprintf("%s/add/", modelURL), admin.Add, fmt.Sprintf("admin:%s_add", modelURL))

	s.Router.Add(fmt.Sprintf("%s/<int:id>/change/", modelURL), admin.Change, fmt.Sprintf("admin:%s_change", modelURL))

	s.Router.Add(fmt.Sprintf("%s/<int:id>/delete/", modelURL), admin.Delete, fmt.Sprintf("admin:%s_delete", modelURL))

	s.Router.Add(fmt.Sprintf("%s/<int:id>/history/", modelURL), admin.History, fmt.Sprintf("admin:%s_history", modelURL))
}

func (a *ModelAdmin) List(c *gin.Context) {
	if strings.HasPrefix(c.Request.URL.Path, "/api/admin/") {
		a.APIList(c)
		return
	}
	
	a.ServeReactFrontend(c)
}

func (a *ModelAdmin) Add(c *gin.Context) {
	if strings.HasPrefix(c.Request.URL.Path, "/api/admin/") {
		a.APIAdd(c)
		return
	}
	
	a.ServeReactFrontend(c)
}

func (a *ModelAdmin) Change(c *gin.Context) {
	if strings.HasPrefix(c.Request.URL.Path, "/api/admin/") {
		a.APIChange(c)
		return
	}
	
	a.ServeReactFrontend(c)
}

func (a *ModelAdmin) Delete(c *gin.Context) {
	if strings.HasPrefix(c.Request.URL.Path, "/api/admin/") {
		a.APIDelete(c)
		return
	}
	
	a.ServeReactFrontend(c)
}

func (a *ModelAdmin) History(c *gin.Context) {
	if strings.HasPrefix(c.Request.URL.Path, "/api/admin/") {
		a.APIHistory(c)
		return
	}
	
	a.ServeReactFrontend(c)
}
func (a *ModelAdmin) ServeReactFrontend(c *gin.Context) {
	frontendDir := filepath.Join("src", "admin", "frontend", "dist")
	
	indexPath := filepath.Join(frontendDir, "index.html")
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		c.HTML(http.StatusOK, "admin/react-placeholder.html", gin.H{
			"site":      a.site,
			"admin":     a,
			"modelName": reflect.TypeOf(a.Model).Elem().Name(),
			"modelURL":  strings.ToLower(reflect.TypeOf(a.Model).Elem().Name()),
		})
		return
	}
	
	c.File(indexPath)
}


func (s *Site) GetURLPrefix() string {
	return s.URLPrefix
}

func (s *Site) GetRouter() *urls.Router {
	return s.Router
}

func (s *Site) GetModelAdmin(model interface{}) *ModelAdmin {
	modelType := reflect.TypeOf(model).Elem()
	modelName := modelType.Name()
	return s.Registry[modelName]
}

func CreateSuperUser(username, email, password string) error {
	return nil
}
