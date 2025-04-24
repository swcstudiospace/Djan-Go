package settings

type BaseConfig struct {
	Debug bool

	SecretKey string

	AllowedHosts []string

	Database BaseDatabase

	InstalledApps []string

	Middleware []string

	StaticURL  string
	StaticRoot string

	TemplateDir string

	MediaURL  string
	MediaRoot string

	Email EmailConfig

	Cache CacheConfig

	Session BaseSessionConfig

	AuthBackends []string

	CSRFCookieName     string
	CSRFCookieSecure   bool
	CSRFCookieHTTPOnly bool
	CSRFHeaderName     string

	Logging LoggingConfig
}

type BaseDatabase struct {
	Engine   string // sqlite, postgres, mysql
	Name     string
	User     string
	Password string
	Host     string
	Port     string
	Options  map[string]string
}

type EmailConfig struct {
	Backend       string
	Host          string
	Port          int
	User          string
	Password      string
	UseTLS        bool
	UseSSL        bool
	Timeout       int
	DefaultSender string
}

type CacheConfig struct {
	Backend  string // memory, redis
	Location string
	Options  map[string]string
}

type BaseSessionConfig struct {
	Engine        string // cookie, redis, db
	CookieName    string
	CookieMaxAge  int
	CookieSecure  bool
	CookieHTTPOnly bool
	SaveEveryRequest bool
}

type LoggingConfig struct {
	Level     string
	Handlers  []string
	Formatter string
}

func DefaultBaseConfig() BaseConfig {
	return BaseConfig{
		Debug:        true,
		SecretKey:    "change-me-in-production",
		AllowedHosts: []string{"localhost"},
		Database: BaseDatabase{
			Engine: "sqlite",
			Name:   "db.sqlite3",
		},
		InstalledApps: []string{},
		Middleware:    []string{},
		StaticURL:     "/static/",
		StaticRoot:    "static",
		TemplateDir:   "templates",
		MediaURL:      "/media/",
		MediaRoot:     "media",
		Email: EmailConfig{
			Backend: "smtp",
			Host:    "localhost",
			Port:    25,
		},
		Cache: CacheConfig{
			Backend: "memory",
		},
		Session: BaseSessionConfig{
			Engine:        "cookie",
			CookieName:    "sessionid",
			CookieMaxAge:  86400 * 14, // 2 weeks
			CookieSecure:  false,
			CookieHTTPOnly: true,
		},
		AuthBackends: []string{
			"github.com/spectrumwebco/django-go/src/auth/backends.ModelBackend",
		},
		CSRFCookieName:     "csrftoken",
		CSRFCookieSecure:   false,
		CSRFCookieHTTPOnly: false,
		CSRFHeaderName:     "X-CSRF-Token",
		Logging: LoggingConfig{
			Level:     "info",
			Handlers:  []string{"console"},
			Formatter: "text",
		},
	}
}
