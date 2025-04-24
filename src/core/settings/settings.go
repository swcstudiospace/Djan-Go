package settings

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	Debug bool `json:"debug"`

	SecretKey string `json:"secret_key"`

	AllowedHosts []string `json:"allowed_hosts"`

	InstalledApps []string `json:"installed_apps"`

	Middleware []string `json:"middleware"`

	RootURLConf string `json:"root_urlconf"`

	Templates []string `json:"templates"`

	TemplatesConfig TemplatesConfig `json:"templates_config"`

	Database Database `json:"database"`

	StaticURL string `json:"static_url"`

	StaticRoot string `json:"static_root"`

	MediaURL string `json:"media_url"`

	MediaRoot string `json:"media_root"`

	Session SessionConfig `json:"session"`

	CSRFCookieName string `json:"csrf_cookie_name"`

	CSRFHeaderName string `json:"csrf_header_name"`

	CSRFCookieSecure bool `json:"csrf_cookie_secure"`

	CSRFCookieHTTPOnly bool `json:"csrf_cookie_httponly"`

	TimeZone string `json:"time_zone"`

	UseI18N bool `json:"use_i18n"`

	LanguageCode string `json:"language_code"`

	LogLevel string `json:"log_level"`

	LogFile string `json:"log_file"`

	AdminEnabled bool `json:"admin_enabled"`

	AdminURL string `json:"admin_url"`

	EmailBackend string `json:"email_backend"`

	EmailHost string `json:"email_host"`

	EmailPort int `json:"email_port"`

	EmailHostUser string `json:"email_host_user"`

	EmailHostPassword string `json:"email_host_password"`

	EmailUseTLS bool `json:"email_use_tls"`

	EmailUseSSL bool `json:"email_use_ssl"`

	EmailTimeout time.Duration `json:"email_timeout"`

	DefaultFromEmail string `json:"default_from_email"`

	ServerEmail string `json:"server_email"`

	CacheBackend string `json:"cache_backend"`

	CacheLocation string `json:"cache_location"`

	CacheTimeout time.Duration `json:"cache_timeout"`

	AuthUserModel string `json:"auth_user_model"`

	AuthBackend string `json:"auth_backend"`

	LoginURL string `json:"login_url"`

	LogoutURL string `json:"logout_url"`

	LoginRedirectURL string `json:"login_redirect_url"`

	LogoutRedirectURL string `json:"logout_redirect_url"`

	PasswordResetTimeout time.Duration `json:"password_reset_timeout"`

	PasswordHashers []string `json:"password_hashers"`

	SecurityMiddleware SecurityMiddlewareConfig `json:"security_middleware"`

	CORSMiddleware CORSMiddlewareConfig `json:"cors_middleware"`

	Cache CacheConfig `json:"cache"`

	Logging LoggingConfig `json:"logging"`

	ExtraConfig map[string]interface{} `json:"extra_config"`

	Languages []string `json:"languages"`
}

type TemplatesConfig struct {
	Dirs []string `json:"dirs"`

	AppDirs bool `json:"app_dirs"`

	Options map[string]interface{} `json:"options"`
}

type Database struct {
	Engine string `json:"engine"`

	Name string `json:"name"`

	User string `json:"user"`

	Password string `json:"password"`

	Host string `json:"host"`

	Port int `json:"port"`

	Options map[string]interface{} `json:"options"`
}

type SessionConfig struct {
	Engine string `json:"engine"`

	CookieName string `json:"cookie_name"`

	CookieMaxAge int `json:"cookie_max_age"`

	CookieDomain string `json:"cookie_domain"`

	CookiePath string `json:"cookie_path"`

	CookieSecure bool `json:"cookie_secure"`

	CookieHTTPOnly bool `json:"cookie_httponly"`

	CookieSameSite string `json:"cookie_samesite"`

	Timeout time.Duration `json:"timeout"`

	SaveEveryRequest bool `json:"save_every_request"`

	ExpireAtBrowserClose bool `json:"expire_at_browser_close"`
}

type SecurityMiddlewareConfig struct {
	ContentTypeNosniff bool `json:"content_type_nosniff"`

	XFrameOptions string `json:"x_frame_options"`

	XSSProtection string `json:"xss_protection"`

	ReferrerPolicy string `json:"referrer_policy"`

	ContentSecurityPolicy string `json:"content_security_policy"`

	StrictTransportSecurity string `json:"strict_transport_security"`
}

type CORSMiddlewareConfig struct {
	AllowAllOrigins bool `json:"allow_all_origins"`

	AllowOrigins []string `json:"allow_origins"`

	AllowMethods []string `json:"allow_methods"`

	AllowHeaders []string `json:"allow_headers"`

	ExposeHeaders []string `json:"expose_headers"`

	AllowCredentials bool `json:"allow_credentials"`

	MaxAge time.Duration `json:"max_age"`
}

func DefaultConfig() Config {
	return Config{
		Debug:        true,
		SecretKey:    "django-insecure-change-this-in-production",
		AllowedHosts: []string{"*"},
		InstalledApps: []string{
			"github.com/spectrumwebco/django-go/src/admin",
			"github.com/spectrumwebco/django-go/src/auth",
			"github.com/spectrumwebco/django-go/src/contenttypes",
			"github.com/spectrumwebco/django-go/src/sessions",
			"github.com/spectrumwebco/django-go/src/messages",
			"github.com/spectrumwebco/django-go/src/staticfiles",
		},
		Middleware: []string{
			"github.com/spectrumwebco/django-go/src/http/middleware.SecurityMiddleware",
			"github.com/spectrumwebco/django-go/src/http/middleware.SessionMiddleware",
			"github.com/spectrumwebco/django-go/src/http/middleware.CSRFMiddleware",
			"github.com/spectrumwebco/django-go/src/http/middleware.AuthenticationMiddleware",
			"github.com/spectrumwebco/django-go/src/http/middleware.MessageMiddleware",
		},
		RootURLConf: "github.com/spectrumwebco/django-go/src/core/urls",
		Templates: []string{"templates"},
		TemplatesConfig: TemplatesConfig{
			Dirs:    []string{"templates"},
			AppDirs: true,
			Options: map[string]interface{}{
				"debug": true,
			},
		},
		Database: Database{
			Engine: "sqlite",
			Name:   "db.sqlite3",
		},
		StaticURL:  "/static/",
		StaticRoot: "static",
		MediaURL:   "/media/",
		MediaRoot:  "media",
		Session: SessionConfig{
			Engine:              "github.com/spectrumwebco/django-go/src/sessions/backends/db",
			CookieName:          "sessionid",
			CookieMaxAge:        86400 * 14, // 2 weeks
			CookiePath:          "/",
			CookieSecure:        false,
			CookieHTTPOnly:      true,
			CookieSameSite:      "lax",
			Timeout:             86400 * 14, // 2 weeks
			SaveEveryRequest:    false,
			ExpireAtBrowserClose: false,
		},
		CSRFCookieName:     "csrftoken",
		CSRFHeaderName:     "X-CSRFToken",
		CSRFCookieSecure:   false,
		CSRFCookieHTTPOnly: false,
		TimeZone:           "UTC",
		UseI18N:            true,
		LanguageCode:       "en-us",
		LogLevel:           "info",
		LogFile:            "",
		AdminEnabled:       true,
		AdminURL:           "/admin/",
		EmailBackend:       "github.com/spectrumwebco/django-go/src/mail/backends/smtp",
		EmailHost:          "localhost",
		EmailPort:          25,
		EmailHostUser:      "",
		EmailHostPassword:  "",
		EmailUseTLS:        false,
		EmailUseSSL:        false,
		EmailTimeout:       10 * time.Second,
		DefaultFromEmail:   "webmaster@localhost",
		ServerEmail:        "root@localhost",
		CacheBackend:       "github.com/spectrumwebco/django-go/src/cache/backends/memory",
		CacheLocation:      "",
		CacheTimeout:       300 * time.Second,
		AuthUserModel:      "github.com/spectrumwebco/django-go/src/auth.User",
		AuthBackend:        "github.com/spectrumwebco/django-go/src/auth.ModelBackend",
		LoginURL:           "/login/",
		LogoutURL:          "/logout/",
		LoginRedirectURL:   "/",
		LogoutRedirectURL:  "/",
		PasswordResetTimeout: 86400 * 3, // 3 days
		PasswordHashers: []string{
			"github.com/spectrumwebco/django-go/src/auth/hashers.BCryptSHA256PasswordHasher",
			"github.com/spectrumwebco/django-go/src/auth/hashers.BCryptPasswordHasher",
			"github.com/spectrumwebco/django-go/src/auth/hashers.PBKDF2PasswordHasher",
			"github.com/spectrumwebco/django-go/src/auth/hashers.PBKDF2SHA1PasswordHasher",
		},
		SecurityMiddleware: SecurityMiddlewareConfig{
			ContentTypeNosniff:    true,
			XFrameOptions:         "DENY",
			XSSProtection:         "1; mode=block",
			ReferrerPolicy:        "strict-origin-when-cross-origin",
			ContentSecurityPolicy: "default-src 'self'",
		},
		CORSMiddleware: CORSMiddlewareConfig{
			AllowAllOrigins:  false,
			AllowOrigins:     []string{},
			AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
			ExposeHeaders:    []string{},
			AllowCredentials: false,
			MaxAge:           12 * time.Hour,
		},
	}
}

func LoadFromFile(path string) (BaseConfig, error) {
	config := DefaultBaseConfig()

	data, err := ioutil.ReadFile(path)
	if err != nil {
		return config, fmt.Errorf("failed to read config file: %v", err)
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return config, fmt.Errorf("failed to parse config file: %v", err)
	}

	return config, nil
}

func LoadFromEnv(prefix string) BaseConfig {
	config := DefaultBaseConfig()

	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key, value := parts[0], parts[1]

		if !strings.HasPrefix(key, prefix) {
			continue
		}

		key = strings.TrimPrefix(key, prefix)

		setConfigValue(&config, key, value)
	}

	return config
}

func setConfigValue(config *BaseConfig, key, value string) {
}

func (c *Config) Save(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %v", err)
	}

	if err := ioutil.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %v", err)
	}

	return nil
}

func (c *Config) GetDatabaseURL() string {
	db := c.Database

	switch db.Engine {
	case "sqlite":
		return fmt.Sprintf("sqlite3://%s", db.Name)
	case "mysql":
		return fmt.Sprintf("mysql://%s:%s@%s:%d/%s", db.User, db.Password, db.Host, db.Port, db.Name)
	case "postgres":
		return fmt.Sprintf("postgres://%s:%s@%s:%d/%s", db.User, db.Password, db.Host, db.Port, db.Name)
	default:
		return ""
	}
}

func (c *Config) GetTemplatesDirs() []string {
	dirs := c.TemplatesConfig.Dirs

	if c.TemplatesConfig.AppDirs {
		for _, app := range c.InstalledApps {
			dirs = append(dirs, filepath.Join(app, "templates"))
		}
	}

	return dirs
}

func (c *Config) GetStaticDirs() []string {
	dirs := []string{c.StaticRoot}

	for _, app := range c.InstalledApps {
		dirs = append(dirs, filepath.Join(app, "static"))
	}

	return dirs
}

func (c *Config) GetMediaDirs() []string {
	dirs := []string{c.MediaRoot}

	return dirs
}

func (c *Config) GetInstalledApps() []string {
	return c.InstalledApps
}

func (c *Config) GetMiddleware() []string {
	return c.Middleware
}

func (c *Config) GetRootURLConf() string {
	return c.RootURLConf
}

func (c *Config) GetAuthUserModel() string {
	return c.AuthUserModel
}

func (c *Config) GetAuthBackend() string {
	return c.AuthBackend
}

func (c *Config) GetLoginURL() string {
	return c.LoginURL
}

func (c *Config) GetLogoutURL() string {
	return c.LogoutURL
}

func (c *Config) GetLoginRedirectURL() string {
	return c.LoginRedirectURL
}

func (c *Config) GetLogoutRedirectURL() string {
	return c.LogoutRedirectURL
}

func (c *Config) GetPasswordResetTimeout() time.Duration {
	return c.PasswordResetTimeout
}

func (c *Config) GetPasswordHashers() []string {
	return c.PasswordHashers
}

func (c *Config) GetTimeZone() string {
	return c.TimeZone
}

func (c *Config) GetLanguageCode() string {
	return c.LanguageCode
}

func (c *Config) GetLogLevel() string {
	return c.LogLevel
}

func (c *Config) GetLogFile() string {
	return c.LogFile
}

func (c *Config) GetAdminURL() string {
	return c.AdminURL
}

func (c *Config) IsAdminEnabled() bool {
	return c.AdminEnabled
}

func (c *Config) IsDebug() bool {
	return c.Debug
}

func (c *Config) GetSecretKey() string {
	return c.SecretKey
}

func (c *Config) GetAllowedHosts() []string {
	return c.AllowedHosts
}

func (c *Config) GetStaticURL() string {
	return c.StaticURL
}

func (c *Config) GetStaticRoot() string {
	return c.StaticRoot
}

func (c *Config) GetMediaURL() string {
	return c.MediaURL
}

func (c *Config) GetMediaRoot() string {
	return c.MediaRoot
}

func (c *Config) GetSessionEngine() string {
	return c.Session.Engine
}

func (c *Config) GetSessionCookieName() string {
	return c.Session.CookieName
}

func (c *Config) GetSessionCookieMaxAge() int {
	return c.Session.CookieMaxAge
}

func (c *Config) GetSessionCookieDomain() string {
	return c.Session.CookieDomain
}

func (c *Config) GetSessionCookiePath() string {
	return c.Session.CookiePath
}

func (c *Config) IsSessionCookieSecure() bool {
	return c.Session.CookieSecure
}

func (c *Config) IsSessionCookieHTTPOnly() bool {
	return c.Session.CookieHTTPOnly
}

func (c *Config) GetSessionCookieSameSite() string {
	return c.Session.CookieSameSite
}

func (c *Config) GetSessionTimeout() time.Duration {
	return c.Session.Timeout
}

func (c *Config) IsSaveEveryRequest() bool {
	return c.Session.SaveEveryRequest
}

func (c *Config) IsExpireAtBrowserClose() bool {
	return c.Session.ExpireAtBrowserClose
}

func (c *Config) GetCSRFCookieName() string {
	return c.CSRFCookieName
}

func (c *Config) GetCSRFHeaderName() string {
	return c.CSRFHeaderName
}

func (c *Config) IsCSRFCookieSecure() bool {
	return c.CSRFCookieSecure
}

func (c *Config) IsCSRFCookieHTTPOnly() bool {
	return c.CSRFCookieHTTPOnly
}

func (c *Config) GetEmailBackend() string {
	return c.EmailBackend
}

func (c *Config) GetEmailHost() string {
	return c.EmailHost
}

func (c *Config) GetEmailPort() int {
	return c.EmailPort
}

func (c *Config) GetEmailHostUser() string {
	return c.EmailHostUser
}

func (c *Config) GetEmailHostPassword() string {
	return c.EmailHostPassword
}

func (c *Config) IsEmailUseTLS() bool {
	return c.EmailUseTLS
}

func (c *Config) IsEmailUseSSL() bool {
	return c.EmailUseSSL
}

func (c *Config) GetEmailTimeout() time.Duration {
	return c.EmailTimeout
}

func (c *Config) GetDefaultFromEmail() string {
	return c.DefaultFromEmail
}

func (c *Config) GetServerEmail() string {
	return c.ServerEmail
}

func (c *Config) GetCacheBackend() string {
	return c.CacheBackend
}

func (c *Config) GetCacheLocation() string {
	return c.CacheLocation
}

func (c *Config) GetCacheTimeout() time.Duration {
	return c.CacheTimeout
}

func (c *Config) IsContentTypeNosniff() bool {
	return c.SecurityMiddleware.ContentTypeNosniff
}

func (c *Config) GetXFrameOptions() string {
	return c.SecurityMiddleware.XFrameOptions
}

func (c *Config) GetXSSProtection() string {
	return c.SecurityMiddleware.XSSProtection
}

func (c *Config) GetReferrerPolicy() string {
	return c.SecurityMiddleware.ReferrerPolicy
}

func (c *Config) GetContentSecurityPolicy() string {
	return c.SecurityMiddleware.ContentSecurityPolicy
}

func (c *Config) GetStrictTransportSecurity() string {
	return c.SecurityMiddleware.StrictTransportSecurity
}

func (c *Config) IsAllowAllOrigins() bool {
	return c.CORSMiddleware.AllowAllOrigins
}

func (c *Config) GetAllowOrigins() []string {
	return c.CORSMiddleware.AllowOrigins
}

func (c *Config) GetAllowMethods() []string {
	return c.CORSMiddleware.AllowMethods
}

func (c *Config) GetAllowHeaders() []string {
	return c.CORSMiddleware.AllowHeaders
}

func (c *Config) GetExposeHeaders() []string {
	return c.CORSMiddleware.ExposeHeaders
}

func (c *Config) IsAllowCredentials() bool {
	return c.CORSMiddleware.AllowCredentials
}

func (c *Config) GetMaxAge() time.Duration {
	return c.CORSMiddleware.MaxAge
}
