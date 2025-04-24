package settings

import (
	"fmt"
	"os"
	"path/filepath"
)

type Loader interface {
	Load() (*BaseConfig, error)
}

type CompositeLoader struct {
	Loaders []Loader
}

func NewCompositeLoader(loaders ...Loader) *CompositeLoader {
	return &CompositeLoader{
		Loaders: loaders,
	}
}

func (l *CompositeLoader) Load() (*BaseConfig, error) {
	config := &BaseConfig{}
	*config = DefaultBaseConfig()

	for _, loader := range l.Loaders {
		loadedConfig, err := loader.Load()
		if err != nil {
			return nil, err
		}

		if err := mergeConfig(config, loadedConfig); err != nil {
			return nil, err
		}
	}

	return config, nil
}

func mergeConfig(dst, src *BaseConfig) error {
	if src.Debug {
		dst.Debug = src.Debug
	}

	if src.SecretKey != "" {
		dst.SecretKey = src.SecretKey
	}

	if len(src.AllowedHosts) > 0 {
		dst.AllowedHosts = src.AllowedHosts
	}

	if src.Database.Engine != "" {
		dst.Database.Engine = src.Database.Engine
	}

	if src.Database.Name != "" {
		dst.Database.Name = src.Database.Name
	}

	if src.Database.User != "" {
		dst.Database.User = src.Database.User
	}

	if src.Database.Password != "" {
		dst.Database.Password = src.Database.Password
	}

	if src.Database.Host != "" {
		dst.Database.Host = src.Database.Host
	}

	if src.Database.Port != "" {
		dst.Database.Port = src.Database.Port
	}

	if src.Database.Options != nil {
		if dst.Database.Options == nil {
			dst.Database.Options = make(map[string]string)
		}
		for k, v := range src.Database.Options {
			dst.Database.Options[k] = v
		}
	}

	if src.Cache.Backend != "" {
		dst.Cache.Backend = src.Cache.Backend
	}

	if src.Cache.Location != "" {
		dst.Cache.Location = src.Cache.Location
	}

	if src.Cache.Options != nil {
		if dst.Cache.Options == nil {
			dst.Cache.Options = make(map[string]string)
		}
		for k, v := range src.Cache.Options {
			dst.Cache.Options[k] = v
		}
	}

	if src.StaticURL != "" {
		dst.StaticURL = src.StaticURL
	}

	if src.MediaURL != "" {
		dst.MediaURL = src.MediaURL
	}

	if src.StaticRoot != "" {
		dst.StaticRoot = src.StaticRoot
	}

	if src.MediaRoot != "" {
		dst.MediaRoot = src.MediaRoot
	}

	if len(src.Middleware) > 0 {
		dst.Middleware = src.Middleware
	}

	if len(src.InstalledApps) > 0 {
		dst.InstalledApps = src.InstalledApps
	}

	if src.TemplateDir != "" {
		dst.TemplateDir = src.TemplateDir
	}

	if src.Logging.Level != "" {
		dst.Logging = src.Logging
	}

	return nil
}

func LoadSettings(configPath string, envPrefix string) (*BaseConfig, error) {
	loaders := []Loader{
		NewEnvLoader(envPrefix),
	}

	if configPath != "" {
		if _, err := os.Stat(configPath); err == nil {
			loaders = append(loaders, NewFileLoader(configPath))
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("error checking config file: %w", err)
		}
	}

	if _, err := os.Stat("settings.json"); err == nil {
		loaders = append(loaders, NewFileLoader("settings.json"))
	}

	configDir := filepath.Join("config", "settings.json")
	if _, err := os.Stat(configDir); err == nil {
		loaders = append(loaders, NewFileLoader(configDir))
	}

	loader := NewCompositeLoader(loaders...)
	return loader.Load()
}
