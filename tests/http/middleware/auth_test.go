package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/spectrumwebco/django-go/src/auth"
	"github.com/spectrumwebco/django-go/src/http/middleware"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(middleware.AuthMiddleware())
	
	router.GET("/protected", func(c *gin.Context) {
		user, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found in context"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user})
	})
	
	tests := []struct {
		name           string
		withAuthHeader bool
		authToken      string
		expectedStatus int
	}{
		{
			name:           "Valid authentication",
			withAuthHeader: true,
			authToken:      "valid-token",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Missing auth header",
			withAuthHeader: false,
			authToken:      "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Invalid auth token",
			withAuthHeader: true,
			authToken:      "invalid-token",
			expectedStatus: http.StatusUnauthorized,
		},
	}
	
	originalVerifyToken := auth.VerifyToken
	defer func() { auth.VerifyToken = originalVerifyToken }()
	
	auth.VerifyToken = func(token string) (*auth.User, error) {
		if token == "valid-token" {
			return &auth.User{
				Username: "testuser",
				Email:    "test@example.com",
				IsActive: true,
			}, nil
		}
		return nil, auth.ErrInvalidToken
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/protected", nil)
			if tt.withAuthHeader {
				req.Header.Set("Authorization", "Bearer "+tt.authToken)
			}
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestAuthRequiredMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(middleware.AuthMiddleware())
	
	router.GET("/admin", middleware.AuthRequiredMiddleware(), func(c *gin.Context) {
		c.String(http.StatusOK, "Admin area")
	})
	
	tests := []struct {
		name           string
		withAuthHeader bool
		authToken      string
		expectedStatus int
	}{
		{
			name:           "Authenticated user",
			withAuthHeader: true,
			authToken:      "valid-token",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Unauthenticated user",
			withAuthHeader: false,
			authToken:      "",
			expectedStatus: http.StatusUnauthorized,
		},
	}
	
	originalVerifyToken := auth.VerifyToken
	defer func() { auth.VerifyToken = originalVerifyToken }()
	
	auth.VerifyToken = func(token string) (*auth.User, error) {
		if token == "valid-token" {
			return &auth.User{
				Username: "testuser",
				Email:    "test@example.com",
				IsActive: true,
			}, nil
		}
		return nil, auth.ErrInvalidToken
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/admin", nil)
			if tt.withAuthHeader {
				req.Header.Set("Authorization", "Bearer "+tt.authToken)
			}
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestStaffRequiredMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(middleware.AuthMiddleware())
	
	router.GET("/staff", middleware.StaffRequiredMiddleware(), func(c *gin.Context) {
		c.String(http.StatusOK, "Staff area")
	})
	
	tests := []struct {
		name           string
		withAuthHeader bool
		authToken      string
		isStaff        bool
		expectedStatus int
	}{
		{
			name:           "Staff user",
			withAuthHeader: true,
			authToken:      "staff-token",
			isStaff:        true,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Non-staff user",
			withAuthHeader: true,
			authToken:      "user-token",
			isStaff:        false,
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "Unauthenticated user",
			withAuthHeader: false,
			authToken:      "",
			isStaff:        false,
			expectedStatus: http.StatusUnauthorized,
		},
	}
	
	originalVerifyToken := auth.VerifyToken
	defer func() { auth.VerifyToken = originalVerifyToken }()
	
	auth.VerifyToken = func(token string) (*auth.User, error) {
		if token == "staff-token" {
			return &auth.User{
				Username:  "staffuser",
				Email:     "staff@example.com",
				IsActive:  true,
				IsStaff:   true,
			}, nil
		} else if token == "user-token" {
			return &auth.User{
				Username:  "regularuser",
				Email:     "user@example.com",
				IsActive:  true,
				IsStaff:   false,
			}, nil
		}
		return nil, auth.ErrInvalidToken
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/staff", nil)
			if tt.withAuthHeader {
				req.Header.Set("Authorization", "Bearer "+tt.authToken)
			}
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}
