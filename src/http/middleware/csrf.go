package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
)

type CSRFConfig struct {
	Secret            string
	CookieName        string
	HeaderName        string
	FormFieldName     string
	CookieMaxAge      int
	CookiePath        string
	CookieDomain      string
	CookieSecure      bool
	CookieHTTPOnly    bool
	CookieSameSite    http.SameSite
	TokenLength       int
	IgnoreMethods     []string
	IgnorePaths       []string
	ErrorFunc         func(*gin.Context, error)
	TokenGetter       func(*gin.Context) string
	TokenSetter       func(*gin.Context, string)
	SessionContextKey string
}

func DefaultCSRFConfig() *CSRFConfig {
	return &CSRFConfig{
		Secret:            "csrf-secret",
		CookieName:        "csrf_token",
		HeaderName:        "X-CSRF-Token",
		FormFieldName:     "csrf_token",
		CookieMaxAge:      86400,
		CookiePath:        "/",
		CookieDomain:      "",
		CookieSecure:      false,
		CookieHTTPOnly:    true,
		CookieSameSite:    http.SameSiteLaxMode,
		TokenLength:       32,
		IgnoreMethods:     []string{"GET", "HEAD", "OPTIONS", "TRACE"},
		IgnorePaths:       []string{},
		SessionContextKey: "session",
	}
}

func CSRFMiddleware(config *CSRFConfig) gin.HandlerFunc {
	if config == nil {
		config = DefaultCSRFConfig()
	}

	if config.TokenGetter == nil {
		config.TokenGetter = func(c *gin.Context) string {
			token := c.GetHeader(config.HeaderName)
			if token != "" {
				return token
			}

			token = c.PostForm(config.FormFieldName)
			if token != "" {
				return token
			}

			token = c.Query(config.FormFieldName)
			if token != "" {
				return token
			}

			return ""
		}
	}

	if config.TokenSetter == nil {
		config.TokenSetter = func(c *gin.Context, token string) {
			c.SetCookie(
				config.CookieName,
				token,
				config.CookieMaxAge,
				config.CookiePath,
				config.CookieDomain,
				config.CookieSecure,
				config.CookieHTTPOnly,
			)

			c.Header(config.HeaderName, token)
		}
	}

	if config.ErrorFunc == nil {
		config.ErrorFunc = func(c *gin.Context, err error) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			c.Abort()
		}
	}

	return func(c *gin.Context) {
		method := c.Request.Method
		for _, m := range config.IgnoreMethods {
			if method == m {
				c.Next()
				return
			}
		}

		path := c.Request.URL.Path
		for _, p := range config.IgnorePaths {
			if strings.HasPrefix(path, p) {
				c.Next()
				return
			}
		}

		token := ""
		sessionInterface, exists := c.Get(config.SessionContextKey)
		if exists {
			session, ok := sessionInterface.(*sessions.Session)
			if ok {
				if tokenValue, ok := session.Values["csrf_token"].(string); ok {
					token = tokenValue
				}
			}
		}

		if token == "" {
			var err error
			token, err = generateCSRFToken(config.TokenLength)
			if err != nil {
				config.ErrorFunc(c, err)
				return
			}

			if exists {
				session, ok := sessionInterface.(*sessions.Session)
				if ok {
					session.Values["csrf_token"] = token
					session.Save(c.Request, c.Writer)
				}
			}
		}

		config.TokenSetter(c, token)

		if !contains(config.IgnoreMethods, method) {
			requestToken := config.TokenGetter(c)
			if requestToken == "" {
				config.ErrorFunc(c, errors.New("CSRF token missing"))
				return
			}

			if requestToken != token {
				config.ErrorFunc(c, errors.New("CSRF token invalid"))
				return
			}
		}

		c.Next()
	}
}

func generateCSRFToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func GetCSRFToken(c *gin.Context, config *CSRFConfig) string {
	if config == nil {
		config = DefaultCSRFConfig()
	}

	sessionInterface, exists := c.Get(config.SessionContextKey)
	if exists {
		session, ok := sessionInterface.(*sessions.Session)
		if ok {
			if tokenValue, ok := session.Values["csrf_token"].(string); ok {
				return tokenValue
			}
		}
	}

	token, err := c.Cookie(config.CookieName)
	if err == nil {
		return token
	}

	return ""
}

func CSRFTemplate(c *gin.Context, config *CSRFConfig) string {
	token := GetCSRFToken(c, config)
	return `<input type="hidden" name="` + config.FormFieldName + `" value="` + token + `">`
}

func CSRFToken(c *gin.Context, config *CSRFConfig) string {
	return GetCSRFToken(c, config)
}
