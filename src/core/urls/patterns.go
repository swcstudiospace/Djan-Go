package urls

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

type URLPattern struct {
	Path       string
	Handler    gin.HandlerFunc
	Methods    []string
	Name       string
	Middleware []gin.HandlerFunc
	Include    bool
	Namespace  string
	App        string
}

type PatternList struct {
	Patterns []*URLPattern
}

func NewPatternList() *PatternList {
	return &PatternList{
		Patterns: []*URLPattern{},
	}
}

func (pl *PatternList) Add(path string, handler gin.HandlerFunc, methods ...string) *URLPattern {
	pattern := &URLPattern{
		Path:       path,
		Handler:    handler,
		Methods:    methods,
		Middleware: []gin.HandlerFunc{},
	}
	pl.Patterns = append(pl.Patterns, pattern)
	return pattern
}

func (p *URLPattern) SetPath(path string) *URLPattern {
	p.Path = path
	return p
}


func (p *URLPattern) SetInclude(include bool) *URLPattern {
	p.Include = include
	return p
}

func (p *URLPattern) SetNamespace(namespace string) *URLPattern {
	p.Namespace = namespace
	return p
}

func (p *URLPattern) SetApp(app string) *URLPattern {
	p.App = app
	return p
}

type URLConf struct {
	Patterns    *PatternList
	NamedRoutes map[string]*URLPattern
	Router      *gin.Engine
	Prefix      string
	Middleware  []gin.HandlerFunc
	Namespace   string
	App         string
}

func NewURLConf() *URLConf {
	return &URLConf{
		Patterns:    NewPatternList(),
		NamedRoutes: make(map[string]*URLPattern),
		Prefix:      "",
		Middleware:  []gin.HandlerFunc{},
	}
}

func (u *URLConf) Path(path string, handler gin.HandlerFunc, methods ...string) *URLPattern {
	pattern := u.Patterns.Add(u.Prefix+path, handler, methods...)
	pattern.Namespace = u.Namespace
	pattern.App = u.App
	return pattern
}

func (u *URLConf) GET(path string, handler gin.HandlerFunc) *URLPattern {
	return u.Path(path, handler, http.MethodGet)
}

func (u *URLConf) POST(path string, handler gin.HandlerFunc) *URLPattern {
	return u.Path(path, handler, http.MethodPost)
}

func (u *URLConf) PUT(path string, handler gin.HandlerFunc) *URLPattern {
	return u.Path(path, handler, http.MethodPut)
}

func (u *URLConf) DELETE(path string, handler gin.HandlerFunc) *URLPattern {
	return u.Path(path, handler, http.MethodDelete)
}

func (u *URLConf) PATCH(path string, handler gin.HandlerFunc) *URLPattern {
	return u.Path(path, handler, http.MethodPatch)
}

func (u *URLConf) OPTIONS(path string, handler gin.HandlerFunc) *URLPattern {
	return u.Path(path, handler, http.MethodOptions)
}

func (u *URLConf) HEAD(path string, handler gin.HandlerFunc) *URLPattern {
	return u.Path(path, handler, http.MethodHead)
}

func (u *URLConf) ANY(path string, handler gin.HandlerFunc) *URLPattern {
	return u.Path(path, handler, http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions, http.MethodHead)
}

func (u *URLConf) Include(path string, urlconf *URLConf) {
	for _, pattern := range urlconf.Patterns.Patterns {
		newPath := path + pattern.Path
		newPattern := u.Patterns.Add(newPath, pattern.Handler, pattern.Methods...)
		newPattern.Name = pattern.Name
		newPattern.Middleware = append(u.Middleware, pattern.Middleware...)
		newPattern.Include = true
		newPattern.Namespace = pattern.Namespace
		newPattern.App = pattern.App

		if pattern.Name != "" {
			if urlconf.Namespace != "" && !strings.Contains(pattern.Name, ":") {
				u.NamedRoutes[urlconf.Namespace+":"+pattern.Name] = newPattern
			} else {
				u.NamedRoutes[pattern.Name] = newPattern
			}
		}
	}
}

func (u *URLConf) Use(middleware ...gin.HandlerFunc) {
	u.Middleware = append(u.Middleware, middleware...)
}

func (u *URLConf) SetNamespace(namespace string) {
	u.Namespace = namespace
}

func (u *URLConf) SetApp(app string) {
	u.App = app
}

func (u *URLConf) Register(router *gin.Engine) {
	u.Router = router

	for _, pattern := range u.Patterns.Patterns {
		if pattern.Name != "" {
			if u.Namespace != "" && !strings.Contains(pattern.Name, ":") {
				u.NamedRoutes[u.Namespace+":"+pattern.Name] = pattern
			} else {
				u.NamedRoutes[pattern.Name] = pattern
			}
		}

		handlers := append(u.Middleware, pattern.Middleware...)
		handlers = append(handlers, pattern.Handler)

		if len(pattern.Methods) == 0 {
			router.Any(pattern.Path, handlers...)
		} else {
			for _, method := range pattern.Methods {
				router.Handle(method, pattern.Path, handlers...)
			}
		}
	}
}

func (u *URLConf) Reverse(name string, params ...interface{}) (string, error) {
	pattern, ok := u.NamedRoutes[name]
	if !ok {
		return "", fmt.Errorf("no reverse match for %s", name)
	}

	path := pattern.Path
	paramIndex := 0

	re := regexp.MustCompile(`:[^/]+`)
	path = re.ReplaceAllStringFunc(path, func(match string) string {
		if paramIndex >= len(params) {
			return match
		}
		param := fmt.Sprintf("%v", params[paramIndex])
		paramIndex++
		return param
	})

	if paramIndex < len(params) {
		return "", fmt.Errorf("too many parameters for reverse match %s", name)
	}

	if re.MatchString(path) {
		return "", fmt.Errorf("not enough parameters for reverse match %s", name)
	}

	return path, nil
}

func (u *URLConf) MustReverse(name string, params ...interface{}) string {
	url, err := u.Reverse(name, params...)
	if err != nil {
		panic(err)
	}
	return url
}

type Path struct {
	Pattern     string
	Regex       *regexp.Regexp
	GroupNames  []string
	Converter   map[string]string
	NamedGroups map[string]int
}

func NewPath(pattern string) *Path {
	p := &Path{
		Pattern:     pattern,
		GroupNames:  []string{},
		Converter:   make(map[string]string),
		NamedGroups: make(map[string]int),
	}
	p.Compile()
	return p
}

func (p *Path) Compile() {

	re := regexp.MustCompile(`<([^>:]+):([^>]+)>`)
	matches := re.FindAllStringSubmatch(p.Pattern, -1)

	pattern := p.Pattern
	for i, match := range matches {
		converter := match[1]
		name := match[2]

		p.GroupNames = append(p.GroupNames, name)
		p.Converter[name] = converter
		p.NamedGroups[name] = i + 1

		pattern = strings.Replace(pattern, match[0], ":"+name, 1)
	}

	p.Regex = regexp.MustCompile("^" + pattern + "$")
}

func (p *Path) Match(path string) (bool, map[string]string) {
	matches := p.Regex.FindStringSubmatch(path)
	if matches == nil {
		return false, nil
	}

	params := make(map[string]string)
	for name, index := range p.NamedGroups {
		params[name] = matches[index]
	}

	return true, params
}

type URLPatternDef struct {
	Path       *Path
	Handler    gin.HandlerFunc
	Name       string
	Methods    []string
	Middleware []gin.HandlerFunc
}

func NewURLPattern(pattern string, handler gin.HandlerFunc, methods ...string) *URLPatternDef {
	return &URLPatternDef{
		Path:       NewPath(pattern),
		Handler:    handler,
		Methods:    methods,
		Middleware: []gin.HandlerFunc{},
	}
}


type URLPatterns struct {
	Patterns []*URLPatternDef
}

func NewURLPatterns() *URLPatterns {
	return &URLPatterns{
		Patterns: []*URLPatternDef{},
	}
}

func (p *URLPatterns) Add(pattern string, handler gin.HandlerFunc, methods ...string) *URLPatternDef {
	urlPattern := NewURLPattern(pattern, handler, methods...)
	p.Patterns = append(p.Patterns, urlPattern)
	return urlPattern
}

func (p *URLPatterns) Path(pattern string, handler gin.HandlerFunc, methods ...string) *URLPatternDef {
	return p.Add(pattern, handler, methods...)
}

func (p *URLPatterns) GET(pattern string, handler gin.HandlerFunc) *URLPatternDef {
	return p.Add(pattern, handler, http.MethodGet)
}

func (p *URLPatterns) POST(pattern string, handler gin.HandlerFunc) *URLPatternDef {
	return p.Add(pattern, handler, http.MethodPost)
}

func (p *URLPatterns) PUT(pattern string, handler gin.HandlerFunc) *URLPatternDef {
	return p.Add(pattern, handler, http.MethodPut)
}

func (p *URLPatterns) DELETE(pattern string, handler gin.HandlerFunc) *URLPatternDef {
	return p.Add(pattern, handler, http.MethodDelete)
}

func (p *URLPatterns) PATCH(pattern string, handler gin.HandlerFunc) *URLPatternDef {
	return p.Add(pattern, handler, http.MethodPatch)
}

func (p *URLPatterns) OPTIONS(pattern string, handler gin.HandlerFunc) *URLPatternDef {
	return p.Add(pattern, handler, http.MethodOptions)
}

func (p *URLPatterns) HEAD(pattern string, handler gin.HandlerFunc) *URLPatternDef {
	return p.Add(pattern, handler, http.MethodHead)
}

func (p *URLPatterns) ANY(pattern string, handler gin.HandlerFunc) *URLPatternDef {
	return p.Add(pattern, handler, http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions, http.MethodHead)
}
