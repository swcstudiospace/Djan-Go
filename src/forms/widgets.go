package forms

import (
	"fmt"
	"html"
	"strings"
)

type Widget interface {
	Render(name string, value interface{}, attrs map[string]string) string
}

type Input struct {
	Type string

	Attrs map[string]string
}

func (w *Input) Render(name string, value interface{}, attrs map[string]string) string {
	finalAttrs := make(map[string]string)
	for key, val := range w.Attrs {
		finalAttrs[key] = val
	}
	for key, val := range attrs {
		finalAttrs[key] = val
	}

	finalAttrs["name"] = name
	if value != nil {
		finalAttrs["value"] = fmt.Sprintf("%v", value)
	}

	finalAttrs["type"] = w.Type

	html := "<input"
	for key, val := range finalAttrs {
		html += fmt.Sprintf(` %s="%s"`, key, html.EscapeString(val))
	}
	html += ">"

	return html
}

type TextInput struct {
	Input
}

func NewTextInput() *TextInput {
	return &TextInput{
		Input: Input{
			Type: "text",
		},
	}
}

type PasswordInput struct {
	Input
}

func NewPasswordInput() *PasswordInput {
	return &PasswordInput{
		Input: Input{
			Type: "password",
		},
	}
}

type HiddenInput struct {
	Input
}

func NewHiddenInput() *HiddenInput {
	return &HiddenInput{
		Input: Input{
			Type: "hidden",
		},
	}
}

type EmailInput struct {
	Input
}

func NewEmailInput() *EmailInput {
	return &EmailInput{
		Input: Input{
			Type: "email",
		},
	}
}

type URLInput struct {
	Input
}

func NewURLInput() *URLInput {
	return &URLInput{
		Input: Input{
			Type: "url",
		},
	}
}

type NumberInput struct {
	Input
}

func NewNumberInput() *NumberInput {
	return &NumberInput{
		Input: Input{
			Type: "number",
		},
	}
}

type DateInput struct {
	Input
}

func NewDateInput() *DateInput {
	return &DateInput{
		Input: Input{
			Type: "date",
		},
	}
}

type DateTimeInput struct {
	Input
}

func NewDateTimeInput() *DateTimeInput {
	return &DateTimeInput{
		Input: Input{
			Type: "datetime-local",
		},
	}
}

type TimeInput struct {
	Input
}

func NewTimeInput() *TimeInput {
	return &TimeInput{
		Input: Input{
			Type: "time",
		},
	}
}

type CheckboxInput struct {
	Input
}

func NewCheckboxInput() *CheckboxInput {
	return &CheckboxInput{
		Input: Input{
			Type: "checkbox",
		},
	}
}

func (w *CheckboxInput) Render(name string, value interface{}, attrs map[string]string) string {
	finalAttrs := make(map[string]string)
	for key, val := range w.Attrs {
		finalAttrs[key] = val
	}
	for key, val := range attrs {
		finalAttrs[key] = val
	}

	finalAttrs["name"] = name

	finalAttrs["type"] = w.Type

	switch v := value.(type) {
	case bool:
		if v {
			finalAttrs["checked"] = "checked"
		}
	case string:
		if v == "true" || v == "True" || v == "1" || v == "on" || v == "yes" || v == "y" || v == "t" {
			finalAttrs["checked"] = "checked"
		}
	case int:
		if v != 0 {
			finalAttrs["checked"] = "checked"
		}
	}

	html := "<input"
	for key, val := range finalAttrs {
		html += fmt.Sprintf(` %s="%s"`, key, html.EscapeString(val))
	}
	html += ">"

	return html
}

type FileInput struct {
	Input
}

func NewFileInput() *FileInput {
	return &FileInput{
		Input: Input{
			Type: "file",
		},
	}
}

type Textarea struct {
	Attrs map[string]string
}

func (w *Textarea) Render(name string, value interface{}, attrs map[string]string) string {
	finalAttrs := make(map[string]string)
	for key, val := range w.Attrs {
		finalAttrs[key] = val
	}
	for key, val := range attrs {
		finalAttrs[key] = val
	}

	finalAttrs["name"] = name

	html := "<textarea"
	for key, val := range finalAttrs {
		html += fmt.Sprintf(` %s="%s"`, key, html.EscapeString(val))
	}
	html += ">"

	if value != nil {
		html += html.EscapeString(fmt.Sprintf("%v", value))
	}

	html += "</textarea>"

	return html
}

type Select struct {
	Attrs map[string]string

	Choices []Choice
}

func (w *Select) Render(name string, value interface{}, attrs map[string]string) string {
	finalAttrs := make(map[string]string)
	for key, val := range w.Attrs {
		finalAttrs[key] = val
	}
	for key, val := range attrs {
		finalAttrs[key] = val
	}

	finalAttrs["name"] = name

	html := "<select"
	for key, val := range finalAttrs {
		html += fmt.Sprintf(` %s="%s"`, key, html.EscapeString(val))
	}
	html += ">"

	for _, choice := range w.Choices {
		selected := ""
		if value != nil && fmt.Sprintf("%v", value) == choice.Value {
			selected = ` selected="selected"`
		}

		html += fmt.Sprintf(`<option value="%s"%s>%s</option>`, html.EscapeString(choice.Value), selected, html.EscapeString(choice.Label))
	}

	html += "</select>"

	return html
}

type SelectMultiple struct {
	Attrs map[string]string

	Choices []Choice
}

func (w *SelectMultiple) Render(name string, value interface{}, attrs map[string]string) string {
	finalAttrs := make(map[string]string)
	for key, val := range w.Attrs {
		finalAttrs[key] = val
	}
	for key, val := range attrs {
		finalAttrs[key] = val
	}

	finalAttrs["name"] = name
	finalAttrs["multiple"] = "multiple"

	html := "<select"
	for key, val := range finalAttrs {
		html += fmt.Sprintf(` %s="%s"`, key, html.EscapeString(val))
	}
	html += ">"

	var values []string
	switch v := value.(type) {
	case []string:
		values = v
	case string:
		values = strings.Split(v, ",")
	case []interface{}:
		for _, val := range v {
			values = append(values, fmt.Sprintf("%v", val))
		}
	default:
		values = []string{}
	}

	for _, choice := range w.Choices {
		selected := ""
		for _, val := range values {
			if val == choice.Value {
				selected = ` selected="selected"`
				break
			}
		}

		html += fmt.Sprintf(`<option value="%s"%s>%s</option>`, html.EscapeString(choice.Value), selected, html.EscapeString(choice.Label))
	}

	html += "</select>"

	return html
}

type RadioSelect struct {
	Attrs map[string]string

	Choices []Choice
}

func (w *RadioSelect) Render(name string, value interface{}, attrs map[string]string) string {
	finalAttrs := make(map[string]string)
	for key, val := range w.Attrs {
		finalAttrs[key] = val
	}
	for key, val := range attrs {
		finalAttrs[key] = val
	}

	html := "<ul>"

	for _, choice := range w.Choices {
		checked := ""
		if value != nil && fmt.Sprintf("%v", value) == choice.Value {
			checked = ` checked="checked"`
		}

		html += "<li>"
		html += fmt.Sprintf(`<input type="radio" name="%s" value="%s"%s>`, html.EscapeString(name), html.EscapeString(choice.Value), checked)
		html += fmt.Sprintf(`<label>%s</label>`, html.EscapeString(choice.Label))
		html += "</li>"
	}

	html += "</ul>"

	return html
}

type CheckboxSelectMultiple struct {
	Attrs map[string]string

	Choices []Choice
}

func (w *CheckboxSelectMultiple) Render(name string, value interface{}, attrs map[string]string) string {
	finalAttrs := make(map[string]string)
	for key, val := range w.Attrs {
		finalAttrs[key] = val
	}
	for key, val := range attrs {
		finalAttrs[key] = val
	}

	html := "<ul>"

	var values []string
	switch v := value.(type) {
	case []string:
		values = v
	case string:
		values = strings.Split(v, ",")
	case []interface{}:
		for _, val := range v {
			values = append(values, fmt.Sprintf("%v", val))
		}
	default:
		values = []string{}
	}

	for _, choice := range w.Choices {
		checked := ""
		for _, val := range values {
			if val == choice.Value {
				checked = ` checked="checked"`
				break
			}
		}

		html += "<li>"
		html += fmt.Sprintf(`<input type="checkbox" name="%s" value="%s"%s>`, html.EscapeString(name), html.EscapeString(choice.Value), checked)
		html += fmt.Sprintf(`<label>%s</label>`, html.EscapeString(choice.Label))
		html += "</li>"
	}

	html += "</ul>"

	return html
}
