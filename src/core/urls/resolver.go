package urls

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler func(*gin.Context)

type ResolverPattern struct {
	Pattern     string
	Handler     Handler
	Name        string
	RegexString string
	Regex       *regexp.Regexp
	ParamNames  []string
}

type ResolverRouter struct {
	Patterns []*ResolverPattern
	Includes map[string]*ResolverRouter
}

func NewResolverRouter() *ResolverRouter {
	return &ResolverRouter{
		Patterns: []*ResolverPattern{},
		Includes: make(map[string]*ResolverRouter),
	}
}

func (r *ResolverRouter) Add(pattern string, handler Handler, name ...string) {
	regexString, paramNames := convertPattern(pattern)
	regex, err := regexp.Compile(regexString)
	if err != nil {
		panic(fmt.Sprintf("Invalid URL pattern: %s", pattern))
	}

	patternName := ""
	if len(name) > 0 {
		patternName = name[0]
	}

	r.Patterns = append(r.Patterns, &ResolverPattern{
		Pattern:     pattern,
		Handler:     handler,
		Name:        patternName,
		RegexString: regexString,
		Regex:       regex,
		ParamNames:  paramNames,
	})
}

func (r *ResolverRouter) Include(prefix string, router *ResolverRouter) {
	r.Includes[prefix] = router
}

func (r *ResolverRouter) Register(ginRouter interface{}) {
	switch ginRouter.(type) {
	case *gin.Engine, *gin.RouterGroup:
	default:
		panic("ginRouter must be either *gin.Engine or *gin.RouterGroup")
	}
	registerPatterns := func(router interface{}, patterns []*ResolverPattern) {
		for _, pattern := range patterns {
			ginPattern := convertToGinPattern(pattern.Pattern)
			handler := func(c *gin.Context) {
				for i, paramName := range pattern.ParamNames {
					paramValue := c.Param(fmt.Sprintf("param%d", i+1))
					c.Set(paramName, paramValue)
				}
				pattern.Handler(c)
			}
			
			switch r := router.(type) {
			case *gin.Engine:
				r.Any(ginPattern, handler)
			case *gin.RouterGroup:
				r.Any(ginPattern, handler)
			}
		}
	}
	
	createGroup := func(router interface{}, prefix string) interface{} {
		switch r := router.(type) {
		case *gin.Engine:
			return r.Group(prefix)
		case *gin.RouterGroup:
			return r.Group(prefix)
		default:
			panic("router must be either *gin.Engine or *gin.RouterGroup")
		}
	}
	
	registerPatterns(ginRouter, r.Patterns)
	
	for prefix, router := range r.Includes {
		group := createGroup(ginRouter, prefix)
		
		registerPatterns(group, router.Patterns)
		
		for nestedPrefix, nestedRouter := range router.Includes {
			nestedGroup := createGroup(group, nestedPrefix)
			nestedRouter.Register(nestedGroup.(interface{}))
		}
	}
}

func (r *ResolverRouter) Reverse(name string, params ...map[string]string) (string, error) {
	for _, pattern := range r.Patterns {
		if pattern.Name == name {
			url := pattern.Pattern
			if len(params) > 0 {
				for paramName, paramValue := range params[0] {
					url = strings.Replace(url, fmt.Sprintf("<%s>", paramName), paramValue, -1)
					url = strings.Replace(url, fmt.Sprintf("<int:%s>", paramName), paramValue, -1)
					url = strings.Replace(url, fmt.Sprintf("<str:%s>", paramName), paramValue, -1)
					url = strings.Replace(url, fmt.Sprintf("<slug:%s>", paramName), paramValue, -1)
					url = strings.Replace(url, fmt.Sprintf("<uuid:%s>", paramName), paramValue, -1)
					url = strings.Replace(url, fmt.Sprintf("<path:%s>", paramName), paramValue, -1)
				}
			}
			return url, nil
		}
	}

	for prefix, router := range r.Includes {
		if url, err := router.Reverse(name, params...); err == nil {
			return prefix + url, nil
		}
	}

	return "", fmt.Errorf("No URL pattern with name '%s'", name)
}

func convertPattern(pattern string) (string, []string) {
	regex := pattern
	paramNames := []string{}

	re := regexp.MustCompile(`<(?:(?P<type>[^:]+):)?(?P<name>[^>]+)>`)
	matches := re.FindAllStringSubmatch(regex, -1)

	for i, match := range matches {
		paramType := match[1]
		paramName := match[2]
		paramNames = append(paramNames, paramName)

		var replacement string
		switch paramType {
		case "int":
			replacement = fmt.Sprintf(`(?P<param%d>[0-9]+)`, i+1)
		case "str":
			replacement = fmt.Sprintf(`(?P<param%d>[^/]+)`, i+1)
		case "slug":
			replacement = fmt.Sprintf(`(?P<param%d>[-a-zA-Z0-9_]+)`, i+1)
		case "uuid":
			replacement = fmt.Sprintf(`(?P<param%d>[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`, i+1)
		case "path":
			replacement = fmt.Sprintf(`(?P<param%d>.+)`, i+1)
		default:
			replacement = fmt.Sprintf(`(?P<param%d>[^/]+)`, i+1)
		}

		regex = strings.Replace(regex, match[0], replacement, 1)
	}

	regex = "^" + regex + "$"

	return regex, paramNames
}

func convertToGinPattern(pattern string) string {
	ginPattern := pattern

	re := regexp.MustCompile(`<(?:(?P<type>[^:]+):)?(?P<name>[^>]+)>`)
	matches := re.FindAllStringSubmatch(ginPattern, -1)

	for i, match := range matches {
		ginPattern = strings.Replace(ginPattern, match[0], fmt.Sprintf("/:param%d", i+1), 1)
	}

	return ginPattern
}
