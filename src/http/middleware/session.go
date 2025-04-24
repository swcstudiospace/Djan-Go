package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/spectrumwebco/django-go/src/auth"
	"gorm.io/gorm"
)

type SessionConfig struct {
	CookieName   string
	MaxAge       int
	Path         string
	Domain       string
	Secure       bool
	HttpOnly     bool
	SameSite     int
	KeyPairs     [][]byte
	SessionStore sessions.Store
	DB           *gorm.DB
}

func DefaultSessionConfig() *SessionConfig {
	return &SessionConfig{
		CookieName: "django_go_session",
		MaxAge:     86400 * 30, // 30 days
		Path:       "/",
		Domain:     "",
		Secure:     false,
		HttpOnly:   true,
		SameSite:   1, // Lax
		KeyPairs:   [][]byte{[]byte("secret-key"), []byte("secret-key")},
	}
}

func SessionMiddleware(config *SessionConfig) gin.HandlerFunc {
	if config == nil {
		config = DefaultSessionConfig()
	}

	var store sessions.Store
	if config.SessionStore != nil {
		store = config.SessionStore
	} else if config.DB != nil {
		store = auth.NewSessionStore(config.DB, config.CookieName, config.MaxAge, config.KeyPairs...)
	} else {
		store = sessions.NewCookieStore(config.KeyPairs...)
	}

	return func(c *gin.Context) {
		session, err := store.Get(c.Request, config.CookieName)
		if err != nil {
			session, _ = store.New(c.Request, config.CookieName)
		}

		session.Options = &sessions.Options{
			Path:     config.Path,
			Domain:   config.Domain,
			MaxAge:   config.MaxAge,
			Secure:   config.Secure,
			HttpOnly: config.HttpOnly,
			SameSite: config.SameSite,
		}

		c.Set("session", session)

		defer func() {
			if err := session.Save(c.Request, c.Writer); err != nil {
			}
		}()

		c.Next()
	}
}

func GetSession(c *gin.Context) *sessions.Session {
	session, exists := c.Get("session")
	if !exists {
		return nil
	}
	return session.(*sessions.Session)
}

func SetSessionValue(c *gin.Context, key string, value interface{}) error {
	session := GetSession(c)
	if session == nil {
		return nil
	}
	session.Values[key] = value
	return session.Save(c.Request, c.Writer)
}

func GetSessionValue(c *gin.Context, key string) interface{} {
	session := GetSession(c)
	if session == nil {
		return nil
	}
	return session.Values[key]
}

func DeleteSessionValue(c *gin.Context, key string) error {
	session := GetSession(c)
	if session == nil {
		return nil
	}
	delete(session.Values, key)
	return session.Save(c.Request, c.Writer)
}

func ClearSession(c *gin.Context) error {
	session := GetSession(c)
	if session == nil {
		return nil
	}
	session.Values = make(map[interface{}]interface{})
	return session.Save(c.Request, c.Writer)
}

type FlashMessage struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func AddFlashMessage(c *gin.Context, messageType, message string) error {
	session := GetSession(c)
	if session == nil {
		return nil
	}
	session.AddFlash(FlashMessage{
		Type:    messageType,
		Message: message,
	})
	return session.Save(c.Request, c.Writer)
}

func GetFlashMessages(c *gin.Context) []FlashMessage {
	session := GetSession(c)
	if session == nil {
		return nil
	}
	flashes := session.Flashes()
	if len(flashes) == 0 {
		return nil
	}
	messages := make([]FlashMessage, 0, len(flashes))
	for _, flash := range flashes {
		if message, ok := flash.(FlashMessage); ok {
			messages = append(messages, message)
		}
	}
	session.Save(c.Request, c.Writer)
	return messages
}
