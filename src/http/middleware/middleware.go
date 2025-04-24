package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spectrumwebco/django-go/src/auth"
	"github.com/spectrumwebco/django-go/src/core/settings"
)

type Middleware interface {
	Process(c *gin.Context)
}

type MiddlewareFunc func(*gin.Context)

func (f MiddlewareFunc) Process(c *gin.Context) {
	f(c)
}

type Chain struct {
	middlewares []Middleware
}

func NewChain(middlewares ...Middleware) *Chain {
	return &Chain{
		middlewares: middlewares,
	}
}

func (c *Chain) Then(handler gin.HandlerFunc) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		c.process(ctx, handler)
	}
}

func (c *Chain) process(ctx *gin.Context, handler gin.HandlerFunc) {
	funcs := make([]gin.HandlerFunc, len(c.middlewares)+1)

	for i, middleware := range c.middlewares {
		middleware := middleware // Create a new variable to avoid closure issues
		funcs[i] = func(c *gin.Context) {
			middleware.Process(c)
		}
	}

	funcs[len(funcs)-1] = handler

	c := ctx.Copy()

	for _, f := range funcs {
		if c.IsAborted() {
			break
		}

		f(c)
	}
}

type SessionMiddleware struct {
	Config settings.Config
}

func (m *SessionMiddleware) Process(c *gin.Context) {
	sessionKey, err := c.Cookie(m.Config.Session.CookieName)
	if err != nil {
		sessionKey = generateSessionKey()
		c.SetCookie(
			m.Config.Session.CookieName,
			sessionKey,
			m.Config.Session.CookieMaxAge,
			"/",
			"",
			m.Config.Session.CookieSecure,
			m.Config.Session.CookieHTTPOnly,
		)
	}

	c.Set("session_key", sessionKey)


	c.Next()

}

func generateSessionKey() string {
	return "session_key"
}

type CSRFMiddleware struct {
	Config settings.Config
}

func (m *CSRFMiddleware) Process(c *gin.Context) {
	if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead || c.Request.Method == http.MethodOptions || c.Request.Method == http.MethodTrace {
		csrfToken := generateCSRFToken()

		c.Set("csrf_token", csrfToken)

		c.SetCookie(
			m.Config.CSRFCookieName,
			csrfToken,
			86400, // 1 day
			"/",
			"",
			m.Config.CSRFCookieSecure,
			m.Config.CSRFCookieHTTPOnly,
		)

		c.Next()
		return
	}

	csrfCookie, err := c.Cookie(m.Config.CSRFCookieName)
	if err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	csrfHeader := c.GetHeader(m.Config.CSRFHeaderName)
	if csrfHeader == "" {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	if csrfCookie != csrfHeader {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	c.Next()
}

func generateCSRFToken() string {
	return "csrf_token"
}

type AuthenticationMiddleware struct {
	Config settings.Config
}

func (m *AuthenticationMiddleware) Process(c *gin.Context) {
	sessionKey, exists := c.Get("session_key")
	if !exists {
		c.Next()
		return
	}

	userID := uint(1)

	c.Set("user_id", userID)

	c.Next()
}

type LoginRequiredMiddleware struct {
	Config settings.Config
}

func (m *LoginRequiredMiddleware) Process(c *gin.Context) {
	_, exists := c.Get("user_id")
	if !exists {
		c.Redirect(http.StatusFound, "/login/?next="+c.Request.URL.Path)
		c.Abort()
		return
	}

	c.Next()
}

type PermissionRequiredMiddleware struct {
	Config     settings.Config
	Model      interface{}
	Permission string
}

func (m *PermissionRequiredMiddleware) Process(c *gin.Context) {
	if !auth.DefaultBackend.HasPermission(c, m.Model, m.Permission) {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	c.Next()
}

type CacheMiddleware struct {
	Config    settings.Config
	Timeout   time.Duration
	KeyPrefix string
}

func (m *CacheMiddleware) Process(c *gin.Context) {
	if c.Request.Method != http.MethodGet {
		c.Next()
		return
	}

	cacheKey := m.KeyPrefix + c.Request.URL.Path


	c.Next()

}

type GZipMiddleware struct {
	Config settings.Config
}

func (m *GZipMiddleware) Process(c *gin.Context) {
	if !strings.Contains(c.GetHeader("Accept-Encoding"), "gzip") {
		c.Next()
		return
	}

	c.Header("Content-Encoding", "gzip")


	c.Next()
}

type SecurityMiddleware struct {
	Config settings.Config
}

func (m *SecurityMiddleware) Process(c *gin.Context) {
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Frame-Options", "DENY")
	c.Header("X-XSS-Protection", "1; mode=block")
	c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
	c.Header("Content-Security-Policy", "default-src 'self'")

	c.Next()
}

type CORSMiddleware struct {
	Config         settings.Config
	AllowOrigins   []string
	AllowMethods   []string
	AllowHeaders   []string
	ExposeHeaders  []string
	AllowCredentials bool
	MaxAge        time.Duration
}

func (m *CORSMiddleware) Process(c *gin.Context) {
	origin := c.GetHeader("Origin")
	if origin == "" {
		c.Next()
		return
	}

	allowed := false
	for _, allowedOrigin := range m.AllowOrigins {
		if allowedOrigin == "*" || allowedOrigin == origin {
			allowed = true
			break
		}
	}
	if !allowed {
		c.Next()
		return
	}

	c.Header("Access-Control-Allow-Origin", origin)
	c.Header("Access-Control-Allow-Methods", strings.Join(m.AllowMethods, ", "))
	c.Header("Access-Control-Allow-Headers", strings.Join(m.AllowHeaders, ", "))
	c.Header("Access-Control-Expose-Headers", strings.Join(m.ExposeHeaders, ", "))
	c.Header("Access-Control-Max-Age", fmt.Sprintf("%d", int(m.MaxAge.Seconds())))
	if m.AllowCredentials {
		c.Header("Access-Control-Allow-Credentials", "true")
	}

	if c.Request.Method == http.MethodOptions {
		c.AbortWithStatus(http.StatusNoContent)
		return
	}

	c.Next()
}

type LoggingMiddleware struct {
	Config settings.Config
}

func (m *LoggingMiddleware) Process(c *gin.Context) {
	startTime := time.Now()

	c.Next()

	duration := time.Since(startTime)

	log.Printf(
		"%s %s %s %d %s",
		c.ClientIP(),
		c.Request.Method,
		c.Request.URL.Path,
		c.Writer.Status(),
		duration,
	)
}
