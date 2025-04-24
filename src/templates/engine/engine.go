package engine

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Engine struct {
	Dirs []string

	Functions template.FuncMap

	cache     map[string]*template.Template
	cacheLock sync.RWMutex

	Debug bool
}

func New(dirs []string, debug bool) *Engine {
	return &Engine{
		Dirs:      dirs,
		Functions: make(template.FuncMap),
		cache:     make(map[string]*template.Template),
		Debug:     debug,
	}
}

func (e *Engine) AddFunction(name string, fn interface{}) {
	e.Functions[name] = fn
}

func (e *Engine) AddFunctions(funcs template.FuncMap) {
	for name, fn := range funcs {
		e.Functions[name] = fn
	}
}

func (e *Engine) Get(name string) (*template.Template, error) {
	if !e.Debug {
		e.cacheLock.RLock()
		tmpl, ok := e.cache[name]
		e.cacheLock.RUnlock()
		if ok {
			return tmpl, nil
		}
	}

	var (
		tmplPath string
		found    bool
	)
	for _, dir := range e.Dirs {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil {
			tmplPath = path
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("template not found: %s", name)
	}

	tmplData, err := ioutil.ReadFile(tmplPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read template: %v", err)
	}

	tmpl, err := template.New(name).Funcs(e.Functions).Parse(string(tmplData))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %v", err)
	}

	if !e.Debug {
		e.cacheLock.Lock()
		e.cache[name] = tmpl
		e.cacheLock.Unlock()
	}

	return tmpl, nil
}

func (e *Engine) Render(name string, context interface{}) (string, error) {
	tmpl, err := e.Get(name)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, context); err != nil {
		return "", fmt.Errorf("failed to render template: %v", err)
	}

	return buf.String(), nil
}

func (e *Engine) RenderToWriter(name string, context interface{}, w io.Writer) error {
	tmpl, err := e.Get(name)
	if err != nil {
		return err
	}

	if err := tmpl.Execute(w, context); err != nil {
		return fmt.Errorf("failed to render template: %v", err)
	}

	return nil
}

func (e *Engine) LoadTemplates() error {
	e.cacheLock.Lock()
	e.cache = make(map[string]*template.Template)
	e.cacheLock.Unlock()

	for _, dir := range e.Dirs {
		if err := e.loadTemplatesFromDir(dir, ""); err != nil {
			return err
		}
	}

	return nil
}

func (e *Engine) loadTemplatesFromDir(dir, prefix string) error {
	entries, err := ioutil.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("failed to read directory: %v", err)
	}

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		name := filepath.Join(prefix, entry.Name())

		if entry.IsDir() {
			if err := e.loadTemplatesFromDir(path, name); err != nil {
				return err
			}
		} else if strings.HasSuffix(entry.Name(), ".html") || strings.HasSuffix(entry.Name(), ".tmpl") {
			tmplData, err := ioutil.ReadFile(path)
			if err != nil {
				return fmt.Errorf("failed to read template: %v", err)
			}

			tmpl, err := template.New(name).Funcs(e.Functions).Parse(string(tmplData))
			if err != nil {
				return fmt.Errorf("failed to parse template: %v", err)
			}

			e.cacheLock.Lock()
			e.cache[name] = tmpl
			e.cacheLock.Unlock()
		}
	}

	return nil
}

func DefaultFunctions() template.FuncMap {
	return template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"subtract": func(a, b int) int {
			return a - b
		},
		"multiply": func(a, b int) int {
			return a * b
		},
		"divide": func(a, b int) int {
			if b == 0 {
				return 0
			}
			return a / b
		},
		"modulo": func(a, b int) int {
			if b == 0 {
				return 0
			}
			return a % b
		},
		"concat": func(a, b string) string {
			return a + b
		},
		"lower": strings.ToLower,
		"upper": strings.ToUpper,
		"title": strings.Title,
		"trim":  strings.TrimSpace,
		"contains": func(s, substr string) bool {
			return strings.Contains(s, substr)
		},
		"hasPrefix": func(s, prefix string) bool {
			return strings.HasPrefix(s, prefix)
		},
		"hasSuffix": func(s, suffix string) bool {
			return strings.HasSuffix(s, suffix)
		},
		"replace": func(s, old, new string) string {
			return strings.Replace(s, old, new, -1)
		},
		"split": func(s, sep string) []string {
			return strings.Split(s, sep)
		},
		"join": func(a []string, sep string) string {
			return strings.Join(a, sep)
		},
		"length": func(v interface{}) int {
			switch val := v.(type) {
			case string:
				return len(val)
			case []interface{}:
				return len(val)
			case map[string]interface{}:
				return len(val)
			default:
				return 0
			}
		},
		"default": func(value, defaultValue interface{}) interface{} {
			if value == nil {
				return defaultValue
			}
			switch v := value.(type) {
			case string:
				if v == "" {
					return defaultValue
				}
			case int:
				if v == 0 {
					return defaultValue
				}
			case bool:
				if !v {
					return defaultValue
				}
			case []interface{}:
				if len(v) == 0 {
					return defaultValue
				}
			case map[string]interface{}:
				if len(v) == 0 {
					return defaultValue
				}
			}
			return value
		},
		"first": func(v interface{}) interface{} {
			switch val := v.(type) {
			case string:
				if len(val) > 0 {
					return string(val[0])
				}
			case []interface{}:
				if len(val) > 0 {
					return val[0]
				}
			}
			return nil
		},
		"last": func(v interface{}) interface{} {
			switch val := v.(type) {
			case string:
				if len(val) > 0 {
					return string(val[len(val)-1])
				}
			case []interface{}:
				if len(val) > 0 {
					return val[len(val)-1]
				}
			}
			return nil
		},
		"slice": func(v interface{}, start, end int) interface{} {
			switch val := v.(type) {
			case string:
				if start < 0 {
					start = 0
				}
				if end > len(val) {
					end = len(val)
				}
				if start > end {
					return ""
				}
				return val[start:end]
			case []interface{}:
				if start < 0 {
					start = 0
				}
				if end > len(val) {
					end = len(val)
				}
				if start > end {
					return []interface{}{}
				}
				return val[start:end]
			}
			return nil
		},
	}
}
