package models

import (
	"fmt"
	"reflect"
	"time"

	"gorm.io/gorm"
)

type Model struct {
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type ModelInterface interface {
	TableName() string
	BeforeSave(*gorm.DB) error
	AfterSave(*gorm.DB) error
	BeforeDelete(*gorm.DB) error
	AfterDelete(*gorm.DB) error
}

type Manager struct {
	db        *gorm.DB
	modelType reflect.Type
}

func NewManager(db *gorm.DB, model interface{}) *Manager {
	return &Manager{
		db:        db,
		modelType: reflect.TypeOf(model).Elem(),
	}
}

func (m *Manager) All() interface{} {
	sliceType := reflect.SliceOf(m.modelType)
	slice := reflect.MakeSlice(sliceType, 0, 0)
	slicePtr := reflect.New(sliceType)
	slicePtr.Elem().Set(slice)

	m.db.Find(slicePtr.Interface())
	return slicePtr.Elem().Interface()
}

func (m *Manager) Filter(query interface{}, args ...interface{}) interface{} {
	sliceType := reflect.SliceOf(m.modelType)
	slice := reflect.MakeSlice(sliceType, 0, 0)
	slicePtr := reflect.New(sliceType)
	slicePtr.Elem().Set(slice)

	m.db.Where(query, args...).Find(slicePtr.Interface())
	return slicePtr.Elem().Interface()
}

func (m *Manager) Get(query interface{}, args ...interface{}) (interface{}, error) {
	modelPtr := reflect.New(m.modelType)
	result := m.db.Where(query, args...).First(modelPtr.Interface())
	if result.Error != nil {
		return nil, result.Error
	}
	return modelPtr.Elem().Interface(), nil
}

func (m *Manager) Create(values ...interface{}) (interface{}, error) {
	modelPtr := reflect.New(m.modelType)
	if len(values) > 0 {
		modelValue := modelPtr.Elem()
		for i := 0; i < modelValue.NumField(); i++ {
			field := modelValue.Field(i)
			fieldType := m.modelType.Field(i)
			for _, value := range values {
				valueType := reflect.TypeOf(value)
				if valueType.Kind() == reflect.Map {
					valueValue := reflect.ValueOf(value)
					mapKey := reflect.ValueOf(fieldType.Name)
					if valueValue.MapIndex(mapKey).IsValid() {
						field.Set(valueValue.MapIndex(mapKey))
					}
				}
			}
		}
	}

	result := m.db.Create(modelPtr.Interface())
	if result.Error != nil {
		return nil, result.Error
	}
	return modelPtr.Elem().Interface(), nil
}

func (m *Manager) Update(query interface{}, values interface{}) error {
	result := m.db.Model(reflect.New(m.modelType).Interface()).Where(query).Updates(values)
	return result.Error
}

func (m *Manager) Delete(query interface{}, args ...interface{}) error {
	result := m.db.Where(query, args...).Delete(reflect.New(m.modelType).Interface())
	return result.Error
}

func (m *Manager) Count(query interface{}, args ...interface{}) (int64, error) {
	var count int64
	result := m.db.Model(reflect.New(m.modelType).Interface()).Where(query, args...).Count(&count)
	return count, result.Error
}

func (m *Manager) Exists(query interface{}, args ...interface{}) (bool, error) {
	count, err := m.Count(query, args...)
	return count > 0, err
}

type QuerySet struct {
	db        *gorm.DB
	modelType reflect.Type
}

func NewQuerySet(db *gorm.DB, model interface{}) *QuerySet {
	return &QuerySet{
		db:        db,
		modelType: reflect.TypeOf(model).Elem(),
	}
}

func (q *QuerySet) Filter(query interface{}, args ...interface{}) *QuerySet {
	return &QuerySet{
		db:        q.db.Where(query, args...),
		modelType: q.modelType,
	}
}

func (q *QuerySet) Exclude(query interface{}, args ...interface{}) *QuerySet {
	return &QuerySet{
		db:        q.db.Not(query, args...),
		modelType: q.modelType,
	}
}

func (q *QuerySet) Order(value interface{}) *QuerySet {
	return &QuerySet{
		db:        q.db.Order(value),
		modelType: q.modelType,
	}
}

func (q *QuerySet) Limit(limit int) *QuerySet {
	return &QuerySet{
		db:        q.db.Limit(limit),
		modelType: q.modelType,
	}
}

func (q *QuerySet) Offset(offset int) *QuerySet {
	return &QuerySet{
		db:        q.db.Offset(offset),
		modelType: q.modelType,
	}
}

func (q *QuerySet) All() interface{} {
	sliceType := reflect.SliceOf(q.modelType)
	slice := reflect.MakeSlice(sliceType, 0, 0)
	slicePtr := reflect.New(sliceType)
	slicePtr.Elem().Set(slice)

	q.db.Find(slicePtr.Interface())
	return slicePtr.Elem().Interface()
}

func (q *QuerySet) First() (interface{}, error) {
	modelPtr := reflect.New(q.modelType)
	result := q.db.First(modelPtr.Interface())
	if result.Error != nil {
		return nil, result.Error
	}
	return modelPtr.Elem().Interface(), nil
}

func (q *QuerySet) Last() (interface{}, error) {
	modelPtr := reflect.New(q.modelType)
	result := q.db.Last(modelPtr.Interface())
	if result.Error != nil {
		return nil, result.Error
	}
	return modelPtr.Elem().Interface(), nil
}

func (q *QuerySet) Count() (int64, error) {
	var count int64
	result := q.db.Count(&count)
	return count, result.Error
}

func (q *QuerySet) Update(values interface{}) error {
	result := q.db.Updates(values)
	return result.Error
}

func (q *QuerySet) Delete() error {
	result := q.db.Delete(reflect.New(q.modelType).Interface())
	return result.Error
}

type Field struct {
	Name         string
	Type         reflect.Type
	IsRequired   bool
	DefaultValue interface{}
	MaxLength    int
	Choices      map[interface{}]string
	HelpText     string
	Unique       bool
	Index        bool
	PrimaryKey   bool
	ForeignKey   string
	ManyToMany   string
}

func CharField(maxLength int, options ...FieldOption) Field {
	field := Field{
		Type:      reflect.TypeOf(""),
		MaxLength: maxLength,
	}

	for _, option := range options {
		option(&field)
	}

	return field
}

func TextField(options ...FieldOption) Field {
	field := Field{
		Type: reflect.TypeOf(""),
	}

	for _, option := range options {
		option(&field)
	}

	return field
}

func IntegerField(options ...FieldOption) Field {
	field := Field{
		Type: reflect.TypeOf(0),
	}

	for _, option := range options {
		option(&field)
	}

	return field
}

func BooleanField(options ...FieldOption) Field {
	field := Field{
		Type: reflect.TypeOf(false),
	}

	for _, option := range options {
		option(&field)
	}

	return field
}

func DateTimeField(options ...FieldOption) Field {
	field := Field{
		Type: reflect.TypeOf(time.Time{}),
	}

	for _, option := range options {
		option(&field)
	}

	return field
}

func ForeignKey(relatedModel interface{}, options ...FieldOption) Field {
	modelType := reflect.TypeOf(relatedModel).Elem()
	field := Field{
		Type:       modelType,
		ForeignKey: modelType.Name(),
	}

	for _, option := range options {
		option(&field)
	}

	return field
}

func ManyToMany(relatedModel interface{}, options ...FieldOption) Field {
	modelType := reflect.TypeOf(relatedModel).Elem()
	field := Field{
		Type:       reflect.SliceOf(modelType),
		ManyToMany: modelType.Name(),
	}

	for _, option := range options {
		option(&field)
	}

	return field
}

type FieldOption func(*Field)

func Required() FieldOption {
	return func(f *Field) {
		f.IsRequired = true
	}
}

func Default(value interface{}) FieldOption {
	return func(f *Field) {
		f.DefaultValue = value
	}
}

func Choices(choices map[interface{}]string) FieldOption {
	return func(f *Field) {
		f.Choices = choices
	}
}

func HelpText(text string) FieldOption {
	return func(f *Field) {
		f.HelpText = text
	}
}

func Unique() FieldOption {
	return func(f *Field) {
		f.Unique = true
	}
}

func Index() FieldOption {
	return func(f *Field) {
		f.Index = true
	}
}

func PrimaryKey() FieldOption {
	return func(f *Field) {
		f.PrimaryKey = true
	}
}

type ModelError struct {
	Model string
	Field string
	Err   error
}

func (e *ModelError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("Model error (%s.%s): %v", e.Model, e.Field, e.Err)
	}
	return fmt.Sprintf("Model error (%s): %v", e.Model, e.Err)
}

type DoesNotExist struct {
	ModelError
}

type MultipleObjectsReturned struct {
	ModelError
}

type ValidationError struct {
	ModelError
}
