package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ExceptionTransfer struct {
	Message    string                 `json:"message"`
	ClassPath  string                 `json:"class_path"`
	Traceback  string                 `json:"traceback"`
	ExtraInfo  map[string]interface{} `json:"extra_info,omitempty"`
	StatusCode int                    `json:"status_code"`
}

type ExceptionConfig struct {
	Logger                *logrus.Logger
	Debug                 bool
	DefaultStatusCode     int
	DefaultMessage        string
	CustomExceptionMap    map[string]int
	CustomExceptionFunc   func(interface{}) *ExceptionTransfer
	IncludeTraceback      bool
	TracebackMaxLines     int
	ResponseContentType   string
	ErrorHandler          func(*gin.Context, *ExceptionTransfer)
	LogExceptions         bool
	SkipLoggingForStatus  []int
	SkipExceptionForPaths []string
}

func DefaultExceptionConfig() *ExceptionConfig {
	return &ExceptionConfig{
		Logger:              logrus.New(),
		Debug:               false,
		DefaultStatusCode:   http.StatusInternalServerError,
		DefaultMessage:      "Internal Server Error",
		CustomExceptionMap:  make(map[string]int),
		IncludeTraceback:    false,
		TracebackMaxLines:   100,
		ResponseContentType: "application/json",
		LogExceptions:       true,
		SkipLoggingForStatus: []int{
			http.StatusNotFound,
			http.StatusBadRequest,
		},
		SkipExceptionForPaths: []string{},
	}
}

func ExceptionHandlingMiddleware(config *ExceptionConfig) gin.HandlerFunc {
	if config == nil {
		config = DefaultExceptionConfig()
	}

	if config.ErrorHandler == nil {
		config.ErrorHandler = func(c *gin.Context, exc *ExceptionTransfer) {
			if config.ResponseContentType == "application/json" {
				c.JSON(exc.StatusCode, gin.H{"exception": exc})
			} else if config.ResponseContentType == "text/html" {
				c.HTML(exc.StatusCode, "error.html", gin.H{"exception": exc})
			} else {
				c.String(exc.StatusCode, exc.Message)
			}
		}
	}

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		for _, skipPath := range config.SkipExceptionForPaths {
			if strings.HasPrefix(path, skipPath) {
				c.Next()
				return
			}
		}

		defer func() {
			if err := recover(); err != nil {
				stack := debug.Stack()
				stackTrace := string(stack)
				if config.TracebackMaxLines > 0 {
					lines := strings.Split(stackTrace, "\n")
					if len(lines) > config.TracebackMaxLines {
						lines = lines[:config.TracebackMaxLines]
					}
					stackTrace = strings.Join(lines, "\n")
				}

				var exc *ExceptionTransfer

				if config.CustomExceptionFunc != nil {
					exc = config.CustomExceptionFunc(err)
				}

				if exc == nil {
					exc = &ExceptionTransfer{
						Message:    config.DefaultMessage,
						ClassPath:  fmt.Sprintf("%T", err),
						StatusCode: config.DefaultStatusCode,
					}

					if e, ok := err.(error); ok {
						exc.Message = e.Error()
					} else if s, ok := err.(string); ok {
						exc.Message = s
					} else {
						if jsonBytes, err := json.Marshal(err); err == nil {
							exc.Message = string(jsonBytes)
						} else {
							exc.Message = fmt.Sprintf("%v", err)
						}
					}

					if statusCode, ok := config.CustomExceptionMap[exc.ClassPath]; ok {
						exc.StatusCode = statusCode
					}
				}

				if config.IncludeTraceback || config.Debug {
					exc.Traceback = stackTrace
				}

				if config.LogExceptions {
					skipLogging := false
					for _, status := range config.SkipLoggingForStatus {
						if exc.StatusCode == status {
							skipLogging = true
							break
						}
					}

					if !skipLogging {
						entry := config.Logger.WithFields(logrus.Fields{
							"status_code": exc.StatusCode,
							"class_path":  exc.ClassPath,
							"path":        c.Request.URL.Path,
							"method":      c.Request.Method,
						})

						if config.Debug {
							entry = entry.WithField("traceback", stackTrace)
						}

						if exc.StatusCode >= 500 {
							entry.Error(exc.Message)
						} else {
							entry.Warn(exc.Message)
						}
					}
				}

				config.ErrorHandler(c, exc)
				c.Abort()
			}
		}()

		c.Next()
	}
}

type HTTPError struct {
	StatusCode int
	Message    string
}

func (e *HTTPError) Error() string {
	return e.Message
}

func NewHTTPError(statusCode int, message string) *HTTPError {
	return &HTTPError{
		StatusCode: statusCode,
		Message:    message,
	}
}

func ThrowHTTPError(statusCode int, message string) {
	panic(NewHTTPError(statusCode, message))
}

type ValidationError struct {
	Errors map[string][]string
}

func (e *ValidationError) Error() string {
	return "Validation error"
}

func NewValidationError(errors map[string][]string) *ValidationError {
	return &ValidationError{
		Errors: errors,
	}
}

func ThrowValidationError(errors map[string][]string) {
	panic(NewValidationError(errors))
}

type PermissionError struct {
	Message string
}

func (e *PermissionError) Error() string {
	return e.Message
}

func NewPermissionError(message string) *PermissionError {
	return &PermissionError{
		Message: message,
	}
}

func ThrowPermissionError(message string) {
	panic(NewPermissionError(message))
}

type NotFoundError struct {
	Message string
}

func (e *NotFoundError) Error() string {
	return e.Message
}

func NewNotFoundError(message string) *NotFoundError {
	return &NotFoundError{
		Message: message,
	}
}

func ThrowNotFoundError(message string) {
	panic(NewNotFoundError(message))
}

func DefaultExceptionHandler() func(interface{}) *ExceptionTransfer {
	return func(err interface{}) *ExceptionTransfer {
		var exc *ExceptionTransfer

		switch e := err.(type) {
		case *HTTPError:
			exc = &ExceptionTransfer{
				Message:    e.Message,
				ClassPath:  "http.HTTPError",
				StatusCode: e.StatusCode,
			}
		case *ValidationError:
			exc = &ExceptionTransfer{
				Message:    "Validation error",
				ClassPath:  "validation.ValidationError",
				StatusCode: http.StatusBadRequest,
				ExtraInfo:  map[string]interface{}{"errors": e.Errors},
			}
		case *PermissionError:
			exc = &ExceptionTransfer{
				Message:    e.Message,
				ClassPath:  "auth.PermissionError",
				StatusCode: http.StatusForbidden,
			}
		case *NotFoundError:
			exc = &ExceptionTransfer{
				Message:    e.Message,
				ClassPath:  "http.NotFoundError",
				StatusCode: http.StatusNotFound,
			}
		default:
			return nil
		}

		return exc
	}
}

func RegisterExceptionHandler(config *ExceptionConfig) {
	if config == nil {
		config = DefaultExceptionConfig()
	}

	config.CustomExceptionFunc = DefaultExceptionHandler()

	config.CustomExceptionMap["http.HTTPError"] = http.StatusInternalServerError
	config.CustomExceptionMap["validation.ValidationError"] = http.StatusBadRequest
	config.CustomExceptionMap["auth.PermissionError"] = http.StatusForbidden
	config.CustomExceptionMap["http.NotFoundError"] = http.StatusNotFound
}
