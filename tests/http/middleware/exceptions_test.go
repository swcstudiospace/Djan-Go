package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/spectrumwebco/django-go/src/http/middleware"
)

func TestExceptionHandlingMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(middleware.ExceptionHandlingMiddleware())
	
	router.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})
	
	router.GET("/error", func(c *gin.Context) {
		c.Error(gin.Error{
			Err:  gin.Error{Err: nil, Type: gin.ErrorTypePrivate, Meta: "test error"},
			Type: gin.ErrorTypePrivate,
			Meta: "test error",
		})
		c.Abort()
	})
	
	router.GET("/not-found", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNotFound)
	})
	
	tests := []struct {
		name           string
		path           string
		expectedStatus int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name:           "Panic recovery",
			path:           "/panic",
			expectedStatus: http.StatusInternalServerError,
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				err := json.Unmarshal(body, &response)
				if err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				
				if _, ok := response["exception"]; !ok {
					t.Error("Expected response to contain exception")
				}
				
				if _, ok := response["message"]; !ok {
					t.Error("Expected response to contain message")
				}
			},
		},
		{
			name:           "Error handling",
			path:           "/error",
			expectedStatus: http.StatusInternalServerError,
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				err := json.Unmarshal(body, &response)
				if err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				
				if _, ok := response["error"]; !ok {
					t.Error("Expected response to contain error")
				}
			},
		},
		{
			name:           "Not found handling",
			path:           "/not-found",
			expectedStatus: http.StatusNotFound,
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				err := json.Unmarshal(body, &response)
				if err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				
				if _, ok := response["error"]; !ok {
					t.Error("Expected response to contain error")
				}
				
				if message, ok := response["message"].(string); !ok || message != "Not Found" {
					t.Errorf("Expected message to be 'Not Found', got %v", message)
				}
			},
		},
		{
			name:           "Non-existent route",
			path:           "/non-existent",
			expectedStatus: http.StatusNotFound,
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				err := json.Unmarshal(body, &response)
				if err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				
				if _, ok := response["error"]; !ok {
					t.Error("Expected response to contain error")
				}
			},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", tt.path, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
			
			if tt.checkResponse != nil {
				tt.checkResponse(t, w.Body.Bytes())
			}
		})
	}
}

func TestDebugModeExceptionHandling(t *testing.T) {
	gin.SetMode(gin.DebugMode)
	
	router := gin.New()
	router.Use(middleware.ExceptionHandlingMiddleware())
	
	router.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})
	
	req, _ := http.NewRequest("GET", "/panic", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, w.Code)
	}
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}
	
	if _, ok := response["exception"]; !ok {
		t.Error("Expected response to contain exception")
	}
	
	if _, ok := response["stack_trace"]; !ok {
		t.Error("Expected response to contain stack_trace in debug mode")
	}
	
	gin.SetMode(gin.ReleaseMode)
	
	router = gin.New()
	router.Use(middleware.ExceptionHandlingMiddleware())
	
	router.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})
	
	req, _ = http.NewRequest("GET", "/panic", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, w.Code)
	}
	
	response = make(map[string]interface{})
	err = json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}
	
	if _, ok := response["exception"]; !ok {
		t.Error("Expected response to contain exception")
	}
	
	if _, ok := response["stack_trace"]; ok {
		t.Error("Did not expect response to contain stack_trace in production mode")
	}
	
	gin.SetMode(gin.TestMode)
}
