package settings

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type EnvLoader struct {
	Prefix string
}

func NewEnvLoader(prefix string) *EnvLoader {
	return &EnvLoader{
		Prefix: prefix,
	}
}

func (l *EnvLoader) Load() (*BaseConfig, error) {
	config := &BaseConfig{
		Debug:        getBoolEnv(l.Prefix+"DEBUG", false),
		SecretKey:    os.Getenv(l.Prefix + "SECRET_KEY"),
		AllowedHosts: getStringSliceEnv(l.Prefix+"ALLOWED_HOSTS", []string{"localhost", "127.0.0.1"}),
		Database: BaseDatabase{
			Engine:   getStringEnv(l.Prefix+"DB_ENGINE", "sqlite"),
			Name:     getStringEnv(l.Prefix+"DB_NAME", "db.sqlite3"),
			User:     os.Getenv(l.Prefix + "DB_USER"),
			Password: os.Getenv(l.Prefix + "DB_PASSWORD"),
			Host:     getStringEnv(l.Prefix+"DB_HOST", "localhost"),
			Port:     getStringEnv(l.Prefix+"DB_PORT", "5432"),
			Options:  make(map[string]string),
		},
		StaticURL:     getStringEnv(l.Prefix+"STATIC_URL", "/static/"),
		StaticRoot:    getStringEnv(l.Prefix+"STATIC_ROOT", "static"),
		MediaURL:      getStringEnv(l.Prefix+"MEDIA_URL", "/media/"),
		MediaRoot:     getStringEnv(l.Prefix+"MEDIA_ROOT", "media"),
		Middleware:    getStringSliceEnv(l.Prefix+"MIDDLEWARE", nil),
		InstalledApps: getStringSliceEnv(l.Prefix+"INSTALLED_APPS", nil),
	}

	// for _, env := range os.Environ() {
	// 	if strings.HasPrefix(env, l.Prefix) && !isKnownEnv(env, l.Prefix) {
	// 		parts := strings.SplitN(env, "=", 2)
	// 		if len(parts) == 2 {
	// 			key := strings.TrimPrefix(parts[0], l.Prefix)
	// 			config.ExtraConfig[key] = parts[1]
	// 		}
	// 	}
	// }

	return config, nil
}

func getStringEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		b, err := strconv.ParseBool(value)
		if err == nil {
			return b
		}
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		i, err := strconv.Atoi(value)
		if err == nil {
			return i
		}
	}
	return defaultValue
}

func getStringSliceEnv(key string, defaultValue []string) []string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}

func getMapEnv(prefix string) map[string]string {
	result := make(map[string]string)
	for _, env := range os.Environ() {
		if strings.HasPrefix(env, prefix+"_") {
			parts := strings.SplitN(env, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimPrefix(parts[0], prefix+"_")
				result[key] = parts[1]
			}
		}
	}
	return result
}

func isKnownEnv(env, prefix string) bool {
	knownPrefixes := []string{
		prefix + "DEBUG",
		prefix + "SECRET_KEY",
		prefix + "ALLOWED_HOSTS",
		prefix + "DB_",
		prefix + "CACHE_",
		prefix + "STATIC_",
		prefix + "MEDIA_",
		prefix + "MIDDLEWARE",
		prefix + "INSTALLED_APPS",
		prefix + "TIME_ZONE",
	}

	for _, knownPrefix := range knownPrefixes {
		if strings.HasPrefix(env, knownPrefix) {
			return true
		}
	}
	return false
}

type FileLoader struct {
	Path string
}

func NewFileLoader(path string) *FileLoader {
	return &FileLoader{
		Path: path,
	}
}

func (l *FileLoader) Load() (*BaseConfig, error) {
	if _, err := os.Stat(l.Path); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file not found: %s", l.Path)
	}

	config, err := LoadFromFile(l.Path)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
