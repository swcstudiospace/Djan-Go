# Djan-GO API Reference

This document provides a comprehensive reference for the Djan-GO framework API.

## Core

### App

```go
// App represents a Djan-GO application
type App struct {
    Settings *settings.Settings
    Router   *urls.Router
    DB       *gorm.DB
    Engine   *engine.Engine
    Admin    *admin.Site
}

// NewApp creates a new Djan-GO application
func NewApp(settingsModule string) (*App, error)

// Run starts the application server
func (a *App) Run(addr string) error

// LoadSettings loads settings from the specified module
func (a *App) LoadSettings(module string) error

// InitDB initializes the database connection
func (a *App) InitDB() error

// InitAdmin initializes the admin site
func (a *App) InitAdmin() error

// InitTemplates initializes the template engine
func (a *App) InitTemplates() error

// RegisterURLs registers URL patterns with the router
func (a *App) RegisterURLs(patterns []urls.Pattern) error

// RegisterMiddleware registers middleware with the application
func (a *App) RegisterMiddleware(middleware ...middleware.Middleware) error
```

### Settings

```go
// Settings represents application settings
type Settings struct {
    Debug        bool
    SecretKey    string
    AllowedHosts []string
    
    InstalledApps []string
    Middleware    []string
    
    Databases map[string]DatabaseConfig
    
    StaticURL  string
    StaticRoot string
    MediaURL   string
    MediaRoot  string
    
    TemplatesDirs []string
    
    TimeZone string
    Language string
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
    Engine   string
    Name     string
    User     string
    Password string
    Host     string
    Port     string
    Options  map[string]string
}

// Get returns the value of a setting
func (s *Settings) Get(key string) interface{}

// Set sets the value of a setting
func (s *Settings) Set(key string, value interface{})

// GetDatabaseConfig returns the database configuration for the specified alias
func (s *Settings) GetDatabaseConfig(alias string) (DatabaseConfig, error)
```

## Models

### Base Model

```go
// Model is the base model for all models
type Model struct {
    ID        uint      `gorm:"primarykey" json:"id"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

// ModelInterface defines the interface for models
type ModelInterface interface {
    TableName() string
    BeforeSave(*gorm.DB) error
    AfterSave(*gorm.DB) error
    BeforeDelete(*gorm.DB) error
    AfterDelete(*gorm.DB) error
}
```

### Field Types

```go
// Field types for model definitions
var (
    CharField = func(maxLength int, options ...FieldOption) FieldType
    TextField = func(options ...FieldOption) FieldType
    IntegerField = func(options ...FieldOption) FieldType
    FloatField = func(options ...FieldOption) FieldType
    BooleanField = func(options ...FieldOption) FieldType
    DateField = func(options ...FieldOption) FieldType
    DateTimeField = func(options ...FieldOption) FieldType
    EmailField = func(options ...FieldOption) FieldType
    URLField = func(options ...FieldOption) FieldType
    ForeignKey = func(model interface{}, options ...FieldOption) FieldType
    ManyToMany = func(model interface{}, options ...FieldOption) FieldType
)

// FieldOption represents an option for a field
type FieldOption func(*FieldOptions)

// Field options
var (
    Unique = func() FieldOption
    Index = func() FieldOption
    Null = func() FieldOption
    Blank = func() FieldOption
    Default = func(value interface{}) FieldOption
    Choices = func(choices ...Choice) FieldOption
    AutoNow = func() FieldOption
    AutoNowAdd = func() FieldOption
)
```

### Querying

```go
// Manager provides methods for querying models
type Manager struct {
    Model interface{}
    DB    *gorm.DB
}

// NewManager creates a new manager for the specified model
func NewManager(model interface{}, db *gorm.DB) *Manager

// All returns all records for the model
func (m *Manager) All() (interface{}, error)

// Filter returns records matching the specified conditions
func (m *Manager) Filter(conditions ...interface{}) (interface{}, error)

// Get returns a single record matching the specified conditions
func (m *Manager) Get(conditions ...interface{}) (interface{}, error)

// Create creates a new record
func (m *Manager) Create(values ...interface{}) error

// Update updates records matching the specified conditions
func (m *Manager) Update(values interface{}, conditions ...interface{}) error

// Delete deletes records matching the specified conditions
func (m *Manager) Delete(conditions ...interface{}) error

// Count returns the number of records matching the specified conditions
func (m *Manager) Count(conditions ...interface{}) (int64, error)

// Exists returns whether records matching the specified conditions exist
func (m *Manager) Exists(conditions ...interface{}) (bool, error)
```

## Views

### Context

```go
// Context represents a request context
type Context struct {
    Request  *http.Request
    Response http.ResponseWriter
    Params   map[string]string
    DB       *gorm.DB
    User     *auth.User
    Session  *sessions.Session
    Data     map[string]interface{}
}

// NewContext creates a new context
func NewContext(w http.ResponseWriter, r *http.Request) *Context

// Param returns the value of a URL parameter
func (c *Context) Param(name string) string

// Query returns the value of a query parameter
func (c *Context) Query(name string) string

// Form returns the value of a form parameter
func (c *Context) Form(name string) string

// JSON parses the request body as JSON
func (c *Context) JSON(v interface{}) error

// Render renders a template with the specified data
func (c *Context) Render(name string, data interface{}) error

// JSON sends a JSON response
func (c *Context) JSON(code int, v interface{}) error

// String sends a string response
func (c *Context) String(code int, format string, values ...interface{}) error

// Redirect redirects to the specified URL
func (c *Context) Redirect(url string) error

// NotFound returns a 404 response
func (c *Context) NotFound(message string) error

// Forbidden returns a 403 response
func (c *Context) Forbidden(message string) error

// Unauthorized returns a 401 response
func (c *Context) Unauthorized(message string) error

// BadRequest returns a 400 response
func (c *Context) BadRequest(message string) error

// InternalServerError returns a 500 response
func (c *Context) InternalServerError(message string) error
```

### View Functions

```go
// View represents a view function
type View func(*Context) error

// ViewSet represents a set of views for a resource
type ViewSet struct {
    List   View
    Create View
    Get    View
    Update View
    Delete View
}

// NewViewSet creates a new view set
func NewViewSet() *ViewSet

// RegisterViewSet registers a view set with the router
func RegisterViewSet(router *urls.Router, prefix string, viewSet *ViewSet)
```

## URLs

### Router

```go
// Router represents a URL router
type Router struct {
    Routes []*Route
}

// NewRouter creates a new router
func NewRouter() *Router

// Add adds a route to the router
func (r *Router) Add(pattern string, view View, name string) *Route

// Get adds a GET route to the router
func (r *Router) Get(pattern string, view View, name string) *Route

// Post adds a POST route to the router
func (r *Router) Post(pattern string, view View, name string) *Route

// Put adds a PUT route to the router
func (r *Router) Put(pattern string, view View, name string) *Route

// Delete adds a DELETE route to the router
func (r *Router) Delete(pattern string, view View, name string) *Route

// Include includes routes from another router
func (r *Router) Include(prefix string, router *Router) error

// Reverse returns the URL for the specified route name
func (r *Router) Reverse(name string, params ...interface{}) (string, error)

// Match matches a URL to a route
func (r *Router) Match(method, path string) (*Route, map[string]string, error)
```

### Route

```go
// Route represents a URL route
type Route struct {
    Pattern string
    View    View
    Name    string
    Methods []string
}

// NewRoute creates a new route
func NewRoute(pattern string, view View, name string) *Route

// Method adds a method to the route
func (r *Route) Method(method string) *Route

// Methods adds multiple methods to the route
func (r *Route) Methods(methods ...string) *Route
```

## Templates

### Engine

```go
// Engine represents a template engine
type Engine struct {
    Templates     map[string]*Template
    FuncMap       template.FuncMap
    TemplateDirs  []string
    TemplateCache map[string]*template.Template
}

// NewEngine creates a new template engine
func NewEngine() *Engine

// AddTemplateDir adds a template directory to the engine
func (e *Engine) AddTemplateDir(dir string)

// AddTemplate adds a template to the engine
func (e *Engine) AddTemplate(name, content string) (*Template, error)

// GetTemplate gets a template from the engine
func (e *Engine) GetTemplate(name string) (*Template, error)

// Render renders a template with the specified data
func (e *Engine) Render(name string, data interface{}) (string, error)

// RenderToWriter renders a template to a writer
func (e *Engine) RenderToWriter(name string, w io.Writer, data interface{}) error

// AddFunc adds a function to the template function map
func (e *Engine) AddFunc(name string, fn interface{})

// LoadTemplates loads templates from a directory
func (e *Engine) LoadTemplates(dir string) error

// ClearCache clears the template cache
func (e *Engine) ClearCache()
```

### Template

```go
// Template represents a template
type Template struct {
    Name     string
    Content  string
    Blocks   map[string]string
    Extends  string
    Includes []string
    Template *template.Template
    Engine   *Engine
}

// NewTemplate creates a new template
func NewTemplate(name, content string, engine *Engine) *Template

// Parse parses the template
func (t *Template) Parse() error

// Render renders the template with the specified data
func (t *Template) Render(w io.Writer, data interface{}) error

// RenderToString renders the template to a string
func (t *Template) RenderToString(data interface{}) (string, error)
```

## Forms

### Form

```go
// Form represents a form
type Form struct {
    Fields map[string]Field
    Errors map[string][]string
    Data   map[string]interface{}
}

// NewForm creates a new form
func NewForm() *Form

// AddField adds a field to the form
func (f *Form) AddField(name string, field Field)

// Bind binds the form to a request
func (f *Form) Bind(r *http.Request) error

// Validate validates the form
func (f *Form) Validate() bool

// IsValid returns whether the form is valid
func (f *Form) IsValid() bool

// AddError adds an error to the form
func (f *Form) AddError(field, message string)

// GetErrors returns the errors for a field
func (f *Form) GetErrors(field string) []string

// GetData returns the data for a field
func (f *Form) GetData(field string) interface{}

// SetData sets the data for a field
func (f *Form) SetData(field string, value interface{})
```

### Field

```go
// Field represents a form field
type Field interface {
    Name() string
    Label() string
    Widget() Widget
    Validate(interface{}) error
    Clean(interface{}) (interface{}, error)
    Render() string
}

// TextField represents a text field
type TextField struct {
    name    string
    label   string
    widget  Widget
    options *FieldOptions
}

// NewTextField creates a new text field
func NewTextField(name string, options *FieldOptions) *TextField

// EmailField represents an email field
type EmailField struct {
    TextField
}

// NewEmailField creates a new email field
func NewEmailField(name string, options *FieldOptions) *EmailField

// PasswordField represents a password field
type PasswordField struct {
    TextField
}

// NewPasswordField creates a new password field
func NewPasswordField(name string, options *FieldOptions) *PasswordField

// BooleanField represents a boolean field
type BooleanField struct {
    name    string
    label   string
    widget  Widget
    options *FieldOptions
}

// NewBooleanField creates a new boolean field
func NewBooleanField(name string, options *FieldOptions) *BooleanField

// ChoiceField represents a choice field
type ChoiceField struct {
    name    string
    label   string
    widget  Widget
    options *FieldOptions
    choices []Choice
}

// NewChoiceField creates a new choice field
func NewChoiceField(name string, choices []Choice, options *FieldOptions) *ChoiceField
```

### Widget

```go
// Widget represents a form widget
type Widget interface {
    Render(name string, value interface{}, attrs map[string]string) string
}

// TextInput represents a text input widget
type TextInput struct{}

// NewTextInput creates a new text input widget
func NewTextInput() *TextInput

// Render renders the widget
func (w *TextInput) Render(name string, value interface{}, attrs map[string]string) string

// TextArea represents a text area widget
type TextArea struct{}

// NewTextArea creates a new text area widget
func NewTextArea() *TextArea

// Render renders the widget
func (w *TextArea) Render(name string, value interface{}, attrs map[string]string) string

// CheckboxInput represents a checkbox input widget
type CheckboxInput struct{}

// NewCheckboxInput creates a new checkbox input widget
func NewCheckboxInput() *CheckboxInput

// Render renders the widget
func (w *CheckboxInput) Render(name string, value interface{}, attrs map[string]string) string

// Select represents a select widget
type Select struct{}

// NewSelect creates a new select widget
func NewSelect() *Select

// Render renders the widget
func (w *Select) Render(name string, value interface{}, attrs map[string]string) string
```

## Admin

### Site

```go
// Site represents an admin site
type Site struct {
    Name      string
    Title     string
    URLPrefix string
    Registry  map[string]*ModelAdmin
    App       *App
}

// NewSite creates a new admin site
func NewSite(app *App) *Site

// Register registers a model with the admin site
func (s *Site) Register(model interface{}, admin *ModelAdmin)

// GetURLs returns the URLs for the admin site
func (s *Site) GetURLs() *urls.Router

// GetModelAdmin returns the model admin for the specified model
func (s *Site) GetModelAdmin(model interface{}) (*ModelAdmin, error)

// GetModelAdminByName returns the model admin for the specified model name
func (s *Site) GetModelAdminByName(name string) (*ModelAdmin, error)

// GetModels returns the models registered with the admin site
func (s *Site) GetModels() []interface{}
```

### ModelAdmin

```go
// ModelAdmin represents an admin interface for a model
type ModelAdmin struct {
    Model        interface{}
    ListDisplay  []string
    ListFilter   []string
    SearchFields []string
    Ordering     []string
    FieldSets    []FieldSet
    Form         *Form
    Site         *Site
}

// NewModelAdmin creates a new model admin
func NewModelAdmin(model interface{}) *ModelAdmin

// GetListDisplay returns the list display fields
func (a *ModelAdmin) GetListDisplay() []string

// GetListFilter returns the list filter fields
func (a *ModelAdmin) GetListFilter() []string

// GetSearchFields returns the search fields
func (a *ModelAdmin) GetSearchFields() []string

// GetOrdering returns the ordering fields
func (a *ModelAdmin) GetOrdering() []string

// GetFieldSets returns the field sets
func (a *ModelAdmin) GetFieldSets() []FieldSet

// GetForm returns the form
func (a *ModelAdmin) GetForm() *Form

// GetURLs returns the URLs for the model admin
func (a *ModelAdmin) GetURLs() *urls.Router

// GetChangeList returns the change list view
func (a *ModelAdmin) GetChangeList() View

// GetChangeForm returns the change form view
func (a *ModelAdmin) GetChangeForm() View

// GetDeleteView returns the delete view
func (a *ModelAdmin) GetDeleteView() View
```

## Authentication

### User

```go
// User represents a user
type User struct {
    models.Model
    Username  string    `json:"username" gorm:"unique;index"`
    Email     string    `json:"email" gorm:"unique;index"`
    Password  string    `json:"-"`
    IsActive  bool      `json:"is_active" gorm:"default:true"`
    IsStaff   bool      `json:"is_staff" gorm:"default:false"`
    IsSuperuser bool    `json:"is_superuser" gorm:"default:false"`
    LastLogin time.Time `json:"last_login"`
}

// NewUser creates a new user
func NewUser(username, email, password string) (*User, error)

// SetPassword sets the user's password
func (u *User) SetPassword(password string) error

// CheckPassword checks the user's password
func (u *User) CheckPassword(password string) bool

// HasPerm checks if the user has the specified permission
func (u *User) HasPerm(perm string) bool

// HasPerms checks if the user has the specified permissions
func (u *User) HasPerms(perms ...string) bool
```

### Authentication

```go
// Authenticate authenticates a user
func Authenticate(username, password string) (*User, error)

// Login logs in a user
func Login(c *Context, user *User) error

// Logout logs out a user
func Logout(c *Context) error

// GetUser gets the current user
func GetUser(c *Context) (*User, error)

// IsAuthenticated checks if the user is authenticated
func IsAuthenticated(c *Context) bool

// LoginRequired is a middleware that requires authentication
func LoginRequired() middleware.Middleware

// PermissionRequired is a middleware that requires a permission
func PermissionRequired(perm string) middleware.Middleware
```

## Middleware

### Middleware

```go
// Middleware represents a middleware function
type Middleware func(http.Handler) http.Handler

// Chain chains middleware together
func Chain(middleware ...Middleware) Middleware

// Apply applies middleware to a handler
func Apply(h http.Handler, middleware ...Middleware) http.Handler
```

### Built-in Middleware

```go
// SecurityMiddleware adds security headers to responses
func SecurityMiddleware() Middleware

// SessionMiddleware adds session support
func SessionMiddleware() Middleware

// CsrfMiddleware adds CSRF protection
func CsrfMiddleware() Middleware

// AuthenticationMiddleware adds authentication support
func AuthenticationMiddleware() Middleware

// MessageMiddleware adds message support
func MessageMiddleware() Middleware

// ExceptionHandlingMiddleware adds exception handling
func ExceptionHandlingMiddleware() Middleware
```

## Migrations

### Migration

```go
// Migration represents a database migration
type Migration struct {
    ID        uint      `gorm:"primarykey" json:"id"`
    Name      string    `gorm:"unique;index" json:"name"`
    Applied   bool      `json:"applied"`
    AppliedAt time.Time `json:"applied_at"`
}

// MigrationFunc represents a migration function
type MigrationFunc struct {
    Name string
    Up   func(*gorm.DB) error
    Down func(*gorm.DB) error
}
```

### Migrator

```go
// Migrator manages database migrations
type Migrator struct {
    DB         *gorm.DB
    Migrations []*MigrationFunc
}

// NewMigrator creates a new migrator
func NewMigrator(db *gorm.DB) *Migrator

// AddMigration adds a migration
func (m *Migrator) AddMigration(name string, up, down func(*gorm.DB) error)

// Initialize initializes the migrator
func (m *Migrator) Initialize() error

// Migrate applies pending migrations
func (m *Migrator) Migrate() error

// Rollback rolls back the last migration
func (m *Migrator) Rollback() error

// RollbackTo rolls back to a specific migration
func (m *Migrator) RollbackTo(name string) error

// Reset rolls back all migrations
func (m *Migrator) Reset() error

// Status returns the status of migrations
func (m *Migrator) Status() ([]Migration, error)

// PrintStatus prints the status of migrations
func (m *Migrator) PrintStatus() error
```

### Commands

```go
// CommandHandler handles migration commands
type CommandHandler struct {
    DB            *gorm.DB
    Migrator      *Migrator
    MigrationsDir string
}

// NewCommandHandler creates a new command handler
func NewCommandHandler(db *gorm.DB, migrator *Migrator, migrationsDir string) *CommandHandler

// MakeMigrations creates a new migration file
func (h *CommandHandler) MakeMigrations(name string) error

// Migrate applies pending migrations
func (h *CommandHandler) Migrate() error

// Rollback rolls back the last migration
func (h *CommandHandler) Rollback() error

// RollbackTo rolls back to a specific migration
func (h *CommandHandler) RollbackTo(name string) error

// Reset rolls back all migrations
func (h *CommandHandler) Reset() error

// Status prints the status of migrations
func (h *CommandHandler) Status() error

// LoadMigrations loads migrations from the migrations directory
func (h *CommandHandler) LoadMigrations() error
```

## Conclusion

This API reference provides a comprehensive overview of the Djan-GO framework API. For more detailed information, please refer to the [Djan-GO documentation](https://github.com/spectrumwebco/django-go/docs).
