package urls

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type GinRouter struct {
	Engine      *gin.Engine
	URLConf     *URLConf
	Middleware  []gin.HandlerFunc
	NamedRoutes map[string]*URLPattern
	Debug       bool
}

func NewGinRouter(engine *gin.Engine) *GinRouter {
	if engine == nil {
		engine = gin.Default()
	}

	return &GinRouter{
		Engine:      engine,
		URLConf:     NewURLConf(),
		Middleware:  []gin.HandlerFunc{},
		NamedRoutes: make(map[string]*URLPattern),
		Debug:       false,
	}
}

func (r *GinRouter) Use(middleware ...gin.HandlerFunc) {
	r.Middleware = append(r.Middleware, middleware...)
	r.Engine.Use(middleware...)
}

func (r *GinRouter) Include(path string, urlconf *URLConf) {
	r.URLConf.Include(path, urlconf)
}

func (r *GinRouter) Register() {
	for _, pattern := range r.URLConf.Patterns.Patterns {
		if pattern.Name != "" {
			r.NamedRoutes[pattern.Name] = pattern
		}

		handlers := append(r.Middleware, pattern.Middleware...)
		handlers = append(handlers, pattern.Handler)

		if len(pattern.Methods) == 0 {
			r.Engine.Any(pattern.Path, handlers...)
		} else {
			for _, method := range pattern.Methods {
				r.Engine.Handle(method, pattern.Path, handlers...)
			}
		}
	}
}

func (r *GinRouter) Reverse(name string, params ...interface{}) (string, error) {
	return r.URLConf.Reverse(name, params...)
}

func (r *GinRouter) MustReverse(name string, params ...interface{}) string {
	return r.URLConf.MustReverse(name, params...)
}

func (r *GinRouter) Run(addr ...string) error {
	return r.Engine.Run(addr...)
}

func (r *GinRouter) RunTLS(addr, certFile, keyFile string) error {
	return r.Engine.RunTLS(addr, certFile, keyFile)
}

func (r *GinRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.Engine.ServeHTTP(w, req)
}

func (r *GinRouter) Group(path string, handlers ...gin.HandlerFunc) *RouterGroup {
	return &RouterGroup{
		RouterGroup: r.Engine.Group(path, handlers...),
		Router:      r,
		Prefix:      path,
	}
}

type RouterGroup struct {
	*gin.RouterGroup
	Router *GinRouter
	Prefix string
}

func (g *RouterGroup) Group(path string, handlers ...gin.HandlerFunc) *RouterGroup {
	return &RouterGroup{
		RouterGroup: g.RouterGroup.Group(path, handlers...),
		Router:      g.Router,
		Prefix:      g.Prefix + path,
	}
}

func (g *RouterGroup) Use(middleware ...gin.HandlerFunc) {
	g.RouterGroup.Use(middleware...)
}

func (g *RouterGroup) Handle(httpMethod, relativePath string, handlers ...gin.HandlerFunc) *URLPattern {
	g.RouterGroup.Handle(httpMethod, relativePath, handlers...)
	pattern := &URLPattern{
		Path:       g.Prefix + relativePath,
		Handler:    handlers[len(handlers)-1],
		Methods:    []string{httpMethod},
		Middleware: handlers[:len(handlers)-1],
	}
	g.Router.URLConf.Patterns.Patterns = append(g.Router.URLConf.Patterns.Patterns, pattern)
	return pattern
}

func (g *RouterGroup) GET(relativePath string, handlers ...gin.HandlerFunc) *URLPattern {
	return g.Handle(http.MethodGet, relativePath, handlers...)
}

func (g *RouterGroup) POST(relativePath string, handlers ...gin.HandlerFunc) *URLPattern {
	return g.Handle(http.MethodPost, relativePath, handlers...)
}

func (g *RouterGroup) PUT(relativePath string, handlers ...gin.HandlerFunc) *URLPattern {
	return g.Handle(http.MethodPut, relativePath, handlers...)
}

func (g *RouterGroup) DELETE(relativePath string, handlers ...gin.HandlerFunc) *URLPattern {
	return g.Handle(http.MethodDelete, relativePath, handlers...)
}

func (g *RouterGroup) PATCH(relativePath string, handlers ...gin.HandlerFunc) *URLPattern {
	return g.Handle(http.MethodPatch, relativePath, handlers...)
}

func (g *RouterGroup) OPTIONS(relativePath string, handlers ...gin.HandlerFunc) *URLPattern {
	return g.Handle(http.MethodOptions, relativePath, handlers...)
}

func (g *RouterGroup) HEAD(relativePath string, handlers ...gin.HandlerFunc) *URLPattern {
	return g.Handle(http.MethodHead, relativePath, handlers...)
}

func (g *RouterGroup) ANY(relativePath string, handlers ...gin.HandlerFunc) []*URLPattern {
	methods := []string{
		http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete,
		http.MethodPatch, http.MethodHead, http.MethodOptions,
	}
	patterns := make([]*URLPattern, 0, len(methods))
	for _, method := range methods {
		patterns = append(patterns, g.Handle(method, relativePath, handlers...))
	}
	return patterns
}

type URLResolver struct {
	Router      *GinRouter
	NamedRoutes map[string]*URLPattern
}

func NewURLResolver(router *GinRouter) *URLResolver {
	return &URLResolver{
		Router:      router,
		NamedRoutes: router.NamedRoutes,
	}
}

func (r *URLResolver) Resolve(name string, params ...interface{}) (string, error) {
	pattern, ok := r.NamedRoutes[name]
	if !ok {
		return "", fmt.Errorf("no reverse match for %s", name)
	}

	path := pattern.Path
	paramIndex := 0

	for strings.Contains(path, ":") {
		start := strings.Index(path, ":")
		end := strings.IndexAny(path[start:], "/")
		if end == -1 {
			end = len(path)
		} else {
			end += start
		}

		param := path[start:end]
		if paramIndex >= len(params) {
			return "", fmt.Errorf("not enough parameters for reverse match %s", name)
		}

		path = strings.Replace(path, param, fmt.Sprintf("%v", params[paramIndex]), 1)
		paramIndex++
	}

	if paramIndex < len(params) {
		return "", fmt.Errorf("too many parameters for reverse match %s", name)
	}

	return path, nil
}

func (r *URLResolver) MustResolve(name string, params ...interface{}) string {
	url, err := r.Resolve(name, params...)
	if err != nil {
		panic(err)
	}
	return url
}

func (r *URLResolver) ResolveView(viewName string, params ...interface{}) (string, error) {
	if url, err := r.Resolve(viewName, params...); err == nil {
		return url, nil
	}

	parts := strings.Split(viewName, ".")
	if len(parts) > 1 {
		namespace := strings.Join(parts[:len(parts)-1], ":")
		name := parts[len(parts)-1]
		return r.Resolve(namespace+":"+name, params...)
	}

	return "", fmt.Errorf("no reverse match for view %s", viewName)
}

func (r *URLResolver) MustResolveView(viewName string, params ...interface{}) string {
	url, err := r.ResolveView(viewName, params...)
	if err != nil {
		panic(err)
	}
	return url
}
