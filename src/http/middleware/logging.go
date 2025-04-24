package middleware

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type LoggingConfig struct {
	Logger           *logrus.Logger
	LogLevel         logrus.Level
	LogFormat        string
	LogOutput        io.Writer
	SkipPaths        []string
	RequestBodyLog   bool
	ResponseBodyLog  bool
	MaxBodyLogSize   int
	TimeFormat       string
	ContextLogFields []string
}

func DefaultLoggingConfig() *LoggingConfig {
	return &LoggingConfig{
		Logger:           logrus.New(),
		LogLevel:         logrus.InfoLevel,
		LogFormat:        "json",
		LogOutput:        os.Stdout,
		SkipPaths:        []string{},
		RequestBodyLog:   false,
		ResponseBodyLog:  false,
		MaxBodyLogSize:   1024,
		TimeFormat:       time.RFC3339,
		ContextLogFields: []string{},
	}
}

func LoggingMiddleware(config *LoggingConfig) gin.HandlerFunc {
	if config == nil {
		config = DefaultLoggingConfig()
	}

	if config.Logger == nil {
		config.Logger = logrus.New()
	}
	config.Logger.SetLevel(config.LogLevel)
	config.Logger.SetOutput(config.LogOutput)

	if config.LogFormat == "json" {
		config.Logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: config.TimeFormat,
		})
	} else {
		config.Logger.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: config.TimeFormat,
			FullTimestamp:   true,
		})
	}

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		for _, skipPath := range config.SkipPaths {
			if path == skipPath {
				c.Next()
				return
			}
		}

		start := time.Now()

		var requestBody []byte
		if config.RequestBodyLog && c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			if len(requestBody) > config.MaxBodyLogSize {
				requestBody = requestBody[:config.MaxBodyLogSize]
			}
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		c.Next()

		duration := time.Since(start)

		entry := config.Logger.WithFields(logrus.Fields{
			"status":     c.Writer.Status(),
			"method":     c.Request.Method,
			"path":       path,
			"ip":         c.ClientIP(),
			"duration":   duration.String(),
			"user_agent": c.Request.UserAgent(),
			"time":       time.Now().Format(config.TimeFormat),
		})

		if config.RequestBodyLog && len(requestBody) > 0 {
			entry = entry.WithField("request_body", string(requestBody))
		}

		if config.ResponseBodyLog && blw.body.Len() > 0 {
			responseBody := blw.body.String()
			if len(responseBody) > config.MaxBodyLogSize {
				responseBody = responseBody[:config.MaxBodyLogSize]
			}
			entry = entry.WithField("response_body", responseBody)
		}

		for _, field := range config.ContextLogFields {
			if value, exists := c.Get(field); exists {
				entry = entry.WithField(field, value)
			}
		}

		if len(c.Errors) > 0 {
			entry = entry.WithField("errors", c.Errors.String())
		}

		msg := fmt.Sprintf("%s %s %d %s", c.Request.Method, path, c.Writer.Status(), duration)
		if c.Writer.Status() >= 500 {
			entry.Error(msg)
		} else if c.Writer.Status() >= 400 {
			entry.Warn(msg)
		} else {
			entry.Info(msg)
		}
	}
}

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func SetLogger(logger *logrus.Logger) {
	logrus.SetFormatter(logger.Formatter)
	logrus.SetOutput(logger.Out)
	logrus.SetLevel(logger.Level)
	logrus.SetReportCaller(logger.ReportCaller)
}

func GetLogger() *logrus.Logger {
	return logrus.StandardLogger()
}

func LoggerWithContext(c *gin.Context) *logrus.Entry {
	return logrus.WithFields(logrus.Fields{
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
		"ip":         c.ClientIP(),
		"user_agent": c.Request.UserAgent(),
	})
}

func LogError(c *gin.Context, err error) {
	LoggerWithContext(c).WithError(err).Error(err.Error())
}

func LogWarning(c *gin.Context, msg string) {
	LoggerWithContext(c).Warn(msg)
}

func LogInfo(c *gin.Context, msg string) {
	LoggerWithContext(c).Info(msg)
}

func LogDebug(c *gin.Context, msg string) {
	LoggerWithContext(c).Debug(msg)
}
