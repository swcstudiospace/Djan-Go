package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/spectrumwebco/django-go/src/auth"
	"gorm.io/gorm"
)

type AuthenticationMiddleware struct {
	DB            *gorm.DB
	TokenSecret   string
	TokenExpiry   time.Duration
	HeaderName    string
	HeaderPrefix  string
	ContextKey    string
	AllowAnon     bool
	LoginURL      string
	RedirectField string
}

func NewAuthenticationMiddleware(db *gorm.DB, tokenSecret string) *AuthenticationMiddleware {
	return &AuthenticationMiddleware{
		DB:            db,
		TokenSecret:   tokenSecret,
		TokenExpiry:   time.Hour * 24,
		HeaderName:    "Authorization",
		HeaderPrefix:  "Bearer",
		ContextKey:    "user",
		AllowAnon:     false,
		LoginURL:      "/login",
		RedirectField: "next",
	}
}

func (a *AuthenticationMiddleware) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader(a.HeaderName)
		if authHeader == "" {
			tokenCookie, err := c.Cookie("auth_token")
			if err == nil {
				authHeader = a.HeaderPrefix + " " + tokenCookie
			}
		}

		if authHeader == "" {
			if a.AllowAnon {
				c.Next()
				return
			}

			if strings.Contains(c.GetHeader("Accept"), "text/html") {
				c.Redirect(http.StatusFound, a.LoginURL+"?"+a.RedirectField+"="+c.Request.URL.Path)
				c.Abort()
				return
			}

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, a.HeaderPrefix+" ")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(a.TokenSecret), nil
		})

		if err != nil || !token.Valid {
			if a.AllowAnon {
				c.Next()
				return
			}

			if strings.Contains(c.GetHeader("Accept"), "text/html") {
				c.Redirect(http.StatusFound, a.LoginURL+"?"+a.RedirectField+"="+c.Request.URL.Path)
				c.Abort()
				return
			}

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authentication token",
			})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token claims",
			})
			c.Abort()
			return
		}

		userID, ok := claims["user_id"].(float64)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid user ID in token",
			})
			c.Abort()
			return
		}

		var user auth.User
		if err := a.DB.First(&user, uint(userID)).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User not found",
			})
			c.Abort()
			return
		}

		if !user.IsActive {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User is inactive",
			})
			c.Abort()
			return
		}

		c.Set(a.ContextKey, user)
		c.Next()
	}
}

func (a *AuthenticationMiddleware) GenerateToken(user auth.User) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(a.TokenExpiry).Unix(),
	})

	return token.SignedString([]byte(a.TokenSecret))
}

func (a *AuthenticationMiddleware) VerifyToken(tokenString string) (*auth.User, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(a.TokenSecret), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		return nil, errors.New("invalid user ID in token")
	}

	var user auth.User
	if err := a.DB.First(&user, uint(userID)).Error; err != nil {
		return nil, errors.New("user not found")
	}

	return &user, nil
}

func RequireAuthentication(contextKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		_, exists := c.Get(contextKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func RequireStaff(contextKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userInterface, exists := c.Get(contextKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		user, ok := userInterface.(auth.User)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Invalid user in context",
			})
			c.Abort()
			return
		}

		if !user.IsStaff {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Staff status required",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func RequireSuperuser(contextKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userInterface, exists := c.Get(contextKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		user, ok := userInterface.(auth.User)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Invalid user in context",
			})
			c.Abort()
			return
		}

		if !user.IsSuperuser {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Superuser status required",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func RequirePermission(contextKey, permission string, db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userInterface, exists := c.Get(contextKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		user, ok := userInterface.(auth.User)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Invalid user in context",
			})
			c.Abort()
			return
		}

		if user.IsSuperuser {
			c.Next()
			return
		}

		hasPermission, err := auth.UserHasPermission(db, user, permission)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Error checking permission: " + err.Error(),
			})
			c.Abort()
			return
		}

		if !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Permission required: " + permission,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func RequireGroup(contextKey, group string, db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userInterface, exists := c.Get(contextKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		user, ok := userInterface.(auth.User)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Invalid user in context",
			})
			c.Abort()
			return
		}

		if user.IsSuperuser {
			c.Next()
			return
		}

		inGroup, err := auth.UserInGroup(db, user, group)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Error checking group membership: " + err.Error(),
			})
			c.Abort()
			return
		}

		if !inGroup {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Group membership required: " + group,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
