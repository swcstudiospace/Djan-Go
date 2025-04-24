package admin

import (
	"html/template"
	"reflect"
	"time"

	"github.com/spectrumwebco/django-go/src/core/models"
	"gorm.io/gorm"
)

type AdminSite struct {
	Name        string
	SiteTitle   string
	SiteHeader  string
	IndexTitle  string
	SiteURL     string
	AppList     []AdminApp
	ModelList   map[string]AdminModel
	TemplateDir string
	Templates   map[string]*template.Template
	DB          *gorm.DB
}

type AdminApp struct {
	Name      string
	AppLabel  string
	ModelList []AdminModel
}

type AdminModel struct {
	Name         string
	Verbose      string
	VerbosePlural string
	ModelType    reflect.Type
	Fields       []AdminField
	ListDisplay  []string
	SearchFields []string
	ListFilter   []string
	Ordering     []string
	ReadOnly     []string
	Editable     []string
	Inlines      []AdminInline
	Actions      []AdminAction
	ModelAdmin   interface{}
}

type AdminField struct {
	Name       string
	Type       reflect.Type
	Verbose    string
	Help       string
	Editable   bool
	ReadOnly   bool
	Required   bool
	Choices    map[interface{}]string
	Default    interface{}
	RelatedModel string
}

type AdminInline struct {
	Name       string
	ModelType  reflect.Type
	ForeignKey string
	Extra      int
	MaxNum     int
	MinNum     int
	Verbose    string
	Fields     []string
	Exclude    []string
	ReadOnly   []string
	Editable   []string
}

type AdminAction struct {
	Name        string
	Description string
	Function    interface{}
}

type LogEntry struct {
	models.Model
	ActionTime time.Time `json:"action_time" gorm:"autoCreateTime"`
	UserID     uint      `json:"user_id" gorm:"index"`
	ContentType string   `json:"content_type"`
	ObjectID   string    `json:"object_id"`
	ObjectRepr string    `json:"object_repr"`
	ActionFlag int       `json:"action_flag"`
	ChangeMessage string `json:"change_message"`
}

func (LogEntry) TableName() string {
	return "admin_logentry"
}

const (
	ActionAddition    = 1
	ActionChange      = 2
	ActionDeletion    = 3
)

func NewAdminSite(db *gorm.DB) *AdminSite {
	return &AdminSite{
		Name:        "admin",
		SiteTitle:   "Django-Go administration",
		SiteHeader:  "Django-Go administration",
		IndexTitle:  "Site administration",
		SiteURL:     "/admin/",
		ModelList:   make(map[string]AdminModel),
		TemplateDir: "templates/admin",
		Templates:   make(map[string]*template.Template),
		DB:          db,
	}
}

func (a *AdminSite) Register(modelName string, model interface{}, options ...interface{}) {
	modelType := reflect.TypeOf(model).Elem()
	fields := extractModelFields(modelType)

	adminModel := AdminModel{
		Name:         modelName,
		Verbose:      modelName,
		VerbosePlural: modelName + "s",
		ModelType:    modelType,
		Fields:       fields,
		ListDisplay:  []string{"ID"},
		SearchFields: []string{},
		ListFilter:   []string{},
		Ordering:     []string{"ID"},
		ReadOnly:     []string{},
		Editable:     []string{},
		Inlines:      []AdminInline{},
		Actions:      []AdminAction{},
	}

	if len(options) > 0 {
		if modelAdmin, ok := options[0].(ModelAdmin); ok {
			adminModel.ModelAdmin = modelAdmin
			if modelAdmin.GetListDisplay() != nil {
				adminModel.ListDisplay = modelAdmin.GetListDisplay()
			}
			if modelAdmin.GetSearchFields() != nil {
				adminModel.SearchFields = modelAdmin.GetSearchFields()
			}
			if modelAdmin.GetListFilter() != nil {
				adminModel.ListFilter = modelAdmin.GetListFilter()
			}
			if modelAdmin.GetOrdering() != nil {
				adminModel.Ordering = modelAdmin.GetOrdering()
			}
			if modelAdmin.GetReadOnly() != nil {
				adminModel.ReadOnly = modelAdmin.GetReadOnly()
			}
			if modelAdmin.GetEditable() != nil {
				adminModel.Editable = modelAdmin.GetEditable()
			}
			if modelAdmin.GetInlines() != nil {
				adminModel.Inlines = modelAdmin.GetInlines()
			}
			if modelAdmin.GetActions() != nil {
				adminModel.Actions = modelAdmin.GetActions()
			}
		}
	}

	a.ModelList[modelName] = adminModel

	appName := "default"
	if len(modelType.PkgPath()) > 0 {
		appName = modelType.PkgPath()
	}

	found := false
	for i, app := range a.AppList {
		if app.AppLabel == appName {
			a.AppList[i].ModelList = append(a.AppList[i].ModelList, adminModel)
			found = true
			break
		}
	}

	if !found {
		a.AppList = append(a.AppList, AdminApp{
			Name:      appName,
			AppLabel:  appName,
			ModelList: []AdminModel{adminModel},
		})
	}
}

func (a *AdminSite) IsRegistered(modelName string) bool {
	_, ok := a.ModelList[modelName]
	return ok
}

func (a *AdminSite) Unregister(modelName string) {
	if _, ok := a.ModelList[modelName]; ok {
		delete(a.ModelList, modelName)

		for i, app := range a.AppList {
			for j, model := range app.ModelList {
				if model.Name == modelName {
					a.AppList[i].ModelList = append(app.ModelList[:j], app.ModelList[j+1:]...)
					break
				}
			}
		}
	}
}

func (a *AdminSite) GetAdminURL(modelName string) string {
	return a.SiteURL + modelName + "/"
}

func (a *AdminSite) LogAction(userID uint, contentType, objectID, objectRepr string, actionFlag int, changeMessage string) error {
	logEntry := LogEntry{
		UserID:        userID,
		ContentType:   contentType,
		ObjectID:      objectID,
		ObjectRepr:    objectRepr,
		ActionFlag:    actionFlag,
		ChangeMessage: changeMessage,
	}

	return a.DB.Create(&logEntry).Error
}

type ModelAdmin interface {
	GetListDisplay() []string
	GetSearchFields() []string
	GetListFilter() []string
	GetOrdering() []string
	GetReadOnly() []string
	GetEditable() []string
	GetInlines() []AdminInline
	GetActions() []AdminAction
}

type BaseModelAdmin struct {
	ListDisplay  []string
	SearchFields []string
	ListFilter   []string
	Ordering     []string
	ReadOnly     []string
	Editable     []string
	Inlines      []AdminInline
	Actions      []AdminAction
}

func (b *BaseModelAdmin) GetListDisplay() []string {
	return b.ListDisplay
}

func (b *BaseModelAdmin) GetSearchFields() []string {
	return b.SearchFields
}

func (b *BaseModelAdmin) GetListFilter() []string {
	return b.ListFilter
}

func (b *BaseModelAdmin) GetOrdering() []string {
	return b.Ordering
}

func (b *BaseModelAdmin) GetReadOnly() []string {
	return b.ReadOnly
}

func (b *BaseModelAdmin) GetEditable() []string {
	return b.Editable
}

func (b *BaseModelAdmin) GetInlines() []AdminInline {
	return b.Inlines
}

func (b *BaseModelAdmin) GetActions() []AdminAction {
	return b.Actions
}


func extractModelFields(modelType reflect.Type) []AdminField {
	var fields []AdminField

	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)

		if field.PkgPath != "" {
			continue
		}

		if field.Anonymous {
			embeddedFields := extractModelFields(field.Type)
			fields = append(fields, embeddedFields...)
			continue
		}

		adminField := AdminField{
			Name:    field.Name,
			Type:    field.Type,
			Verbose: field.Name,
			Help:    "",
			Editable: true,
			ReadOnly: false,
			Required: false,
		}

		if tag, ok := field.Tag.Lookup("gorm"); ok {
			if tag == "primarykey" {
				adminField.ReadOnly = true
			}
		}

		if tag, ok := field.Tag.Lookup("admin"); ok {
		}

		fields = append(fields, adminField)
	}

	return fields
}
