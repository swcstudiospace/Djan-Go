package admin

import (
	"html/template"
	"path/filepath"
	"strings"
	"time"
	"fmt"
	"strconv"
)

type TemplateLoader struct {
	TemplateDir string
	Templates   map[string]*template.Template
}

func NewTemplateLoader(templateDir string) *TemplateLoader {
	return &TemplateLoader{
		TemplateDir: templateDir,
		Templates:   make(map[string]*template.Template),
	}
}

func (t *TemplateLoader) LoadTemplates() error {
	baseTemplate, err := template.ParseFiles(filepath.Join(t.TemplateDir, "base.html"))
	if err != nil {
		return err
	}

	templates := []string{
		"index.html",
		"login.html",
		"password_change.html",
		"password_change_done.html",
		"model_list.html",
		"model_form.html",
		"model_delete.html",
		"model_history.html",
		"model_history_detail.html",
	}

	for _, tmpl := range templates {
		t.Templates[tmpl] = template.Must(template.Must(baseTemplate.Clone()).ParseFiles(
			filepath.Join(t.TemplateDir, tmpl),
		))
	}

	return nil
}

func (t *TemplateLoader) GetTemplate(name string) *template.Template {
	return t.Templates[name]
}

func AdminTemplateFunctions() template.FuncMap {
	return template.FuncMap{
		"title": strings.Title,
		"lower": strings.ToLower,
		"upper": strings.ToUpper,
		"formatDate": func(date interface{}) string {
			if t, ok := date.(time.Time); ok {
				return t.Format("2006-01-02")
			}
			return ""
		},
		"formatTime": func(time interface{}) string {
			if t, ok := time.(time.Time); ok {
				return t.Format("15:04:05")
			}
			return ""
		},
		"formatDateTime": func(datetime interface{}) string {
			if t, ok := datetime.(time.Time); ok {
				return t.Format("2006-01-02 15:04:05")
			}
			return ""
		},
		"formatNumber": func(number interface{}) string {
			switch v := number.(type) {
			case int:
				return strconv.Itoa(v)
			case int64:
				return strconv.FormatInt(v, 10)
			case float64:
				return strconv.FormatFloat(v, 'f', 2, 64)
			default:
				return fmt.Sprintf("%v", number)
			}
		},
		"formatCurrency": func(amount interface{}, currency string) string {
			switch v := amount.(type) {
			case float64:
				return fmt.Sprintf("%s %.2f", currency, v)
			default:
				return fmt.Sprintf("%s %v", currency, amount)
			}
		},
		"formatFileSize": func(size interface{}) string {
			var sizeBytes int64
			switch v := size.(type) {
			case int:
				sizeBytes = int64(v)
			case int64:
				sizeBytes = v
			case float64:
				sizeBytes = int64(v)
			default:
				return fmt.Sprintf("%v B", size)
			}

			const unit = 1024
			if sizeBytes < unit {
				return fmt.Sprintf("%d B", sizeBytes)
			}
			div, exp := int64(unit), 0
			for n := sizeBytes / unit; n >= unit; n /= unit {
				div *= unit
				exp++
			}
			return fmt.Sprintf("%.1f %cB", float64(sizeBytes)/float64(div), "KMGTPE"[exp])
		},
		"formatDuration": func(duration interface{}) string {
			switch v := duration.(type) {
			case time.Duration:
				return v.String()
			default:
				return fmt.Sprintf("%v", duration)
			}
		},
		"formatBoolean": func(value interface{}) string {
			if b, ok := value.(bool); ok {
				if b {
					return "Yes"
				}
				return "No"
			}
			return fmt.Sprintf("%v", value)
		},
		"join": func(sep string, items interface{}) string {
			if items == nil {
				return ""
			}
			var result []string
			switch v := items.(type) {
			case []string:
				result = v
			case []interface{}:
				for _, item := range v {
					result = append(result, fmt.Sprintf("%v", item))
				}
			default:
				return fmt.Sprintf("%v", items)
			}
			return strings.Join(result, sep)
		},
		"contains": func(list interface{}, item interface{}) bool {
			switch v := list.(type) {
			case []string:
				for _, i := range v {
					if i == item {
						return true
					}
				}
			case []interface{}:
				for _, i := range v {
					if i == item {
						return true
					}
				}
			}
			return false
		},
		"dict": func(values ...interface{}) map[string]interface{} {
			if len(values)%2 != 0 {
				return nil
			}
			dict := make(map[string]interface{}, len(values)/2)
			for i := 0; i < len(values); i += 2 {
				key, ok := values[i].(string)
				if !ok {
					continue
				}
				dict[key] = values[i+1]
			}
			return dict
		},
		"add": func(a, b interface{}) interface{} {
			switch a := a.(type) {
			case int:
				switch b := b.(type) {
				case int:
					return a + b
				}
			case int64:
				switch b := b.(type) {
				case int64:
					return a + b
				}
			case float64:
				switch b := b.(type) {
				case float64:
					return a + b
				}
			case string:
				switch b := b.(type) {
				case string:
					return a + b
				}
			}
			return fmt.Sprintf("%v%v", a, b)
		},
		"subtract": func(a, b interface{}) interface{} {
			switch a := a.(type) {
			case int:
				switch b := b.(type) {
				case int:
					return a - b
				}
			case int64:
				switch b := b.(type) {
				case int64:
					return a - b
				}
			case float64:
				switch b := b.(type) {
				case float64:
					return a - b
				}
			}
			return 0
		},
		"multiply": func(a, b interface{}) interface{} {
			switch a := a.(type) {
			case int:
				switch b := b.(type) {
				case int:
					return a * b
				}
			case int64:
				switch b := b.(type) {
				case int64:
					return a * b
				}
			case float64:
				switch b := b.(type) {
				case float64:
					return a * b
				}
			}
			return 0
		},
		"divide": func(a, b interface{}) interface{} {
			switch a := a.(type) {
			case int:
				switch b := b.(type) {
				case int:
					if b == 0 {
						return 0
					}
					return a / b
				}
			case int64:
				switch b := b.(type) {
				case int64:
					if b == 0 {
						return int64(0)
					}
					return a / b
				}
			case float64:
				switch b := b.(type) {
				case float64:
					if b == 0 {
						return float64(0)
					}
					return a / b
				}
			}
			return 0
		},
	}
}
