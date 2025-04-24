package engine

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Template struct {
	Name     string
	Content  string
	Blocks   map[string]string
	Extends  string
	Includes []string
	Template *template.Template
	Engine   *Engine
}

func NewTemplate(name, content string, engine *Engine) *Template {
	return &Template{
		Name:     name,
		Content:  content,
		Blocks:   make(map[string]string),
		Includes: []string{},
		Engine:   engine,
	}
}

func (t *Template) Parse() error {
	extendsRegex := regexp.MustCompile(`{%\s*extends\s+"([^"]+)"\s*%}`)
	extendsMatches := extendsRegex.FindStringSubmatch(t.Content)
	if len(extendsMatches) > 1 {
		t.Extends = extendsMatches[1]
		t.Content = extendsRegex.ReplaceAllString(t.Content, "")
	}

	includeRegex := regexp.MustCompile(`{%\s*include\s+"([^"]+)"\s*%}`)
	includeMatches := includeRegex.FindAllStringSubmatch(t.Content, -1)
	for _, match := range includeMatches {
		if len(match) > 1 {
			t.Includes = append(t.Includes, match[1])
		}
	}

	blockRegex := regexp.MustCompile(`{%\s*block\s+([^\s%]+)\s*%}(.*?){%\s*endblock\s*%}`)
	blockMatches := blockRegex.FindAllStringSubmatch(t.Content, -1)
	for _, match := range blockMatches {
		if len(match) > 2 {
			t.Blocks[match[1]] = match[2]
		}
	}

	t.Content = blockRegex.ReplaceAllString(t.Content, "{{define \"$1\"}}$2{{end}}")
	t.Content = includeRegex.ReplaceAllString(t.Content, "{{template \"$1\" .}}")

	t.Content = strings.ReplaceAll(t.Content, "{{", "[[")
	t.Content = strings.ReplaceAll(t.Content, "}}", "]]")
	t.Content = strings.ReplaceAll(t.Content, "{%", "[[")
	t.Content = strings.ReplaceAll(t.Content, "%}", "]]")
	t.Content = strings.ReplaceAll(t.Content, "[[", "{{")
	t.Content = strings.ReplaceAll(t.Content, "]]", "}}")

	tmpl, err := template.New(t.Name).Funcs(t.Engine.Functions).Parse(t.Content)
	if err != nil {
		return err
	}

	t.Template = tmpl
	return nil
}

func (t *Template) Render(w io.Writer, data interface{}) error {
	if t.Extends != "" {
		parentPath := t.Extends
		for _, dir := range t.Engine.Dirs {
			path := filepath.Join(dir, parentPath)
			if _, err := os.Stat(path); err == nil {
				content, err := ioutil.ReadFile(path)
				if err != nil {
					return err
				}
				
				tmpl := NewTemplate(t.Name, string(content), t.Engine)
				
				for name, content := range t.Blocks {
					tmpl.Blocks[name] = content
				}
				
				if err := tmpl.Parse(); err != nil {
					return err
				}
				
				return tmpl.Template.Execute(w, data)
			}
		}
		return fmt.Errorf("parent template not found: %s", t.Extends)
	}

	return t.Template.Execute(w, data)
}

func (t *Template) RenderToString(data interface{}) (string, error) {
	var buf bytes.Buffer
	if err := t.Render(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

type TemplateLoader struct {
	Engine       *Engine
	TemplateDirs []string
}

func NewTemplateLoader(engine *Engine, templateDirs []string) *TemplateLoader {
	return &TemplateLoader{
		Engine:       engine,
		TemplateDirs: templateDirs,
	}
}

func (l *TemplateLoader) LoadTemplate(name string) (*Template, error) {
	for _, dir := range l.Engine.Dirs {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil {
			content, err := ioutil.ReadFile(path)
			if err != nil {
				return nil, err
			}
			
			tmpl := NewTemplate(name, string(content), l.Engine)
			if err := tmpl.Parse(); err != nil {
				return nil, err
			}
			
			return tmpl, nil
		}
	}

	return nil, fmt.Errorf("template not found: %s", name)
}

func (l *TemplateLoader) LoadTemplates(dir string) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if !strings.HasSuffix(path, ".html") && !strings.HasSuffix(path, ".tmpl") {
			return nil
		}

		content, err := ioutil.ReadFile(path)
		if err != nil {
			return err
		}

		name, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		tmpl := NewTemplate(name, string(content), l.Engine)
		if err := tmpl.Parse(); err != nil {
			return err
		}

		return nil
	})
}

type TemplateContext struct {
	Data map[string]interface{}
}

func NewTemplateContext() *TemplateContext {
	return &TemplateContext{
		Data: make(map[string]interface{}),
	}
}

func (c *TemplateContext) Set(key string, value interface{}) {
	c.Data[key] = value
}

func (c *TemplateContext) Get(key string) interface{} {
	return c.Data[key]
}

func (c *TemplateContext) GetString(key string) string {
	value, ok := c.Data[key].(string)
	if !ok {
		return ""
	}
	return value
}

func (c *TemplateContext) GetInt(key string) int {
	value, ok := c.Data[key].(int)
	if !ok {
		return 0
	}
	return value
}

func (c *TemplateContext) GetBool(key string) bool {
	value, ok := c.Data[key].(bool)
	if !ok {
		return false
	}
	return value
}

func (c *TemplateContext) GetMap(key string) map[string]interface{} {
	value, ok := c.Data[key].(map[string]interface{})
	if !ok {
		return nil
	}
	return value
}

func (c *TemplateContext) GetSlice(key string) []interface{} {
	value, ok := c.Data[key].([]interface{})
	if !ok {
		return nil
	}
	return value
}

// TemplateTag interface for custom template tags
type TemplateTag interface {
	Name() string
	Parse(string) (string, error)
	Execute(interface{}) (string, error)
}

// TemplateFilter interface for custom template filters
type TemplateFilter interface {
	Name() string
	Filter(interface{}) interface{}
}

// TemplateTagRegistry holds registered template tags
var TemplateTagRegistry = make(map[string]TemplateTag)

func RegisterTemplateTag(tag TemplateTag) {
	TemplateTagRegistry[tag.Name()] = tag
}

// TemplateFilterRegistry holds registered template filters
var TemplateFilterRegistry = make(map[string]TemplateFilter)

func RegisterTemplateFilter(filter TemplateFilter) {
	TemplateFilterRegistry[filter.Name()] = filter
}
