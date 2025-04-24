package db

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

type Model struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type TimeStampedModel struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SoftDeleteModel struct {
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type UUIDModel struct {
	ID        string         `gorm:"primarykey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type ModelInterface interface {
	TableName() string
	BeforeCreate(*gorm.DB) error
	BeforeUpdate(*gorm.DB) error
	BeforeDelete(*gorm.DB) error
	AfterCreate(*gorm.DB) error
	AfterUpdate(*gorm.DB) error
	AfterDelete(*gorm.DB) error
	AfterFind(*gorm.DB) error
}

type ModelBase struct{}

func (m *ModelBase) TableName() string {
	return ""
}

func (m *ModelBase) BeforeCreate(*gorm.DB) error {
	return nil
}

func (m *ModelBase) BeforeUpdate(*gorm.DB) error {
	return nil
}

func (m *ModelBase) BeforeDelete(*gorm.DB) error {
	return nil
}

func (m *ModelBase) AfterCreate(*gorm.DB) error {
	return nil
}

func (m *ModelBase) AfterUpdate(*gorm.DB) error {
	return nil
}

func (m *ModelBase) AfterDelete(*gorm.DB) error {
	return nil
}

func (m *ModelBase) AfterFind(*gorm.DB) error {
	return nil
}

type (
	CharField struct {
		sql.NullString
	}

	TextField struct {
		sql.NullString
	}

	IntegerField struct {
		sql.NullInt64
	}

	BigIntegerField struct {
		sql.NullInt64
	}

	FloatField struct {
		sql.NullFloat64
	}

	DecimalField struct {
		sql.NullFloat64
	}

	BooleanField struct {
		sql.NullBool
	}

	DateField struct {
		sql.NullTime
	}

	DateTimeField struct {
		sql.NullTime
	}

	TimeField struct {
		sql.NullTime
	}

	JSONField struct {
		sql.NullString
	}

	UUIDField struct {
		sql.NullString
	}

	EmailField struct {
		sql.NullString
	}

	URLField struct {
		sql.NullString
	}

	IPAddressField struct {
		sql.NullString
	}

	SlugField struct {
		sql.NullString
	}

	FileField struct {
		sql.NullString
	}

	ImageField struct {
		sql.NullString
	}

	ForeignKey struct {
		sql.NullInt64
	}
)

type (
	FieldOption func(*FieldOptions)

	FieldOptions struct {
		Null      bool
		Blank     bool
		Default   interface{}
		Unique    bool
		Index     bool
		Primary   bool
		MaxLength int
		MinLength int
		Choices   map[interface{}]string
		Help      string
		Verbose   string
		Editable  bool
		AutoNow   bool
		AutoAdd   bool
	}
)

func NewFieldOptions() *FieldOptions {
	return &FieldOptions{
		Null:      false,
		Blank:     false,
		Unique:    false,
		Index:     false,
		Primary:   false,
		MaxLength: 0,
		MinLength: 0,
		Choices:   make(map[interface{}]string),
		Editable:  true,
		AutoNow:   false,
		AutoAdd:   false,
	}
}

func WithNull(null bool) FieldOption {
	return func(o *FieldOptions) {
		o.Null = null
	}
}

func WithBlank(blank bool) FieldOption {
	return func(o *FieldOptions) {
		o.Blank = blank
	}
}

func WithDefault(def interface{}) FieldOption {
	return func(o *FieldOptions) {
		o.Default = def
	}
}

func WithUnique(unique bool) FieldOption {
	return func(o *FieldOptions) {
		o.Unique = unique
	}
}

func WithIndex(index bool) FieldOption {
	return func(o *FieldOptions) {
		o.Index = index
	}
}

func WithPrimary(primary bool) FieldOption {
	return func(o *FieldOptions) {
		o.Primary = primary
	}
}

func WithMaxLength(maxLength int) FieldOption {
	return func(o *FieldOptions) {
		o.MaxLength = maxLength
	}
}

func WithMinLength(minLength int) FieldOption {
	return func(o *FieldOptions) {
		o.MinLength = minLength
	}
}

func WithChoices(choices map[interface{}]string) FieldOption {
	return func(o *FieldOptions) {
		o.Choices = choices
	}
}

func WithHelp(help string) FieldOption {
	return func(o *FieldOptions) {
		o.Help = help
	}
}

func WithVerbose(verbose string) FieldOption {
	return func(o *FieldOptions) {
		o.Verbose = verbose
	}
}

func WithEditable(editable bool) FieldOption {
	return func(o *FieldOptions) {
		o.Editable = editable
	}
}

func WithAutoNow(autoNow bool) FieldOption {
	return func(o *FieldOptions) {
		o.AutoNow = autoNow
	}
}

func WithAutoAdd(autoAdd bool) FieldOption {
	return func(o *FieldOptions) {
		o.AutoAdd = autoAdd
	}
}

func Field(options ...FieldOption) *FieldOptions {
	opts := NewFieldOptions()
	for _, option := range options {
		option(opts)
	}
	return opts
}

func CharFieldWithOptions(options ...FieldOption) *FieldOptions {
	opts := Field(options...)
	if opts.MaxLength == 0 {
		opts.MaxLength = 255
	}
	return opts
}

func TextFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func IntegerFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func BigIntegerFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func FloatFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func DecimalFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func BooleanFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func DateFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func DateTimeFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func TimeFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func JSONFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func UUIDFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func EmailFieldWithOptions(options ...FieldOption) *FieldOptions {
	opts := Field(options...)
	if opts.MaxLength == 0 {
		opts.MaxLength = 254
	}
	return opts
}

func URLFieldWithOptions(options ...FieldOption) *FieldOptions {
	opts := Field(options...)
	if opts.MaxLength == 0 {
		opts.MaxLength = 200
	}
	return opts
}

func IPAddressFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func SlugFieldWithOptions(options ...FieldOption) *FieldOptions {
	opts := Field(options...)
	if opts.MaxLength == 0 {
		opts.MaxLength = 50
	}
	return opts
}

func FileFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func ImageFieldWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}

func ForeignKeyWithOptions(options ...FieldOption) *FieldOptions {
	return Field(options...)
}
