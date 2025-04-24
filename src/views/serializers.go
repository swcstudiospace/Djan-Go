package views

import (
	"encoding/json"
	"errors"
	"reflect"
	"time"

	"github.com/spectrumwebco/django-go/src/core/models"
)

type Serializer interface {
	Serialize(obj interface{}) (map[string]interface{}, error)
	Deserialize(data map[string]interface{}) (interface{}, error)
	ValidateData(data map[string]interface{}) (map[string]interface{}, error)
	GetFields() map[string]SerializerField
	GetModel() interface{}
}

type SerializerField struct {
	Name         string
	Type         reflect.Type
	Required     bool
	ReadOnly     bool
	WriteOnly    bool
	DefaultValue interface{}
	Validators   []ValidatorFunc
	SourceField  string
	RelatedModel interface{}
	ManyRelated  bool
}

type ValidatorFunc func(interface{}) error

type BaseSerializer struct {
	Model  interface{}
	Fields map[string]SerializerField
}

func NewSerializer(model interface{}) *BaseSerializer {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	fields := make(map[string]SerializerField)
	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)

		if field.PkgPath != "" {
			continue
		}

		if field.Anonymous {
			if field.Type.Name() == "Model" {
				continue
			}
			continue
		}

		serializerField := SerializerField{
			Name:        field.Name,
			Type:        field.Type,
			Required:    false,
			ReadOnly:    false,
			WriteOnly:   false,
			SourceField: field.Name,
			Validators:  []ValidatorFunc{},
		}

		if jsonTag, ok := field.Tag.Lookup("json"); ok {
			if jsonTag == "-" {
				continue
			}
		}

		if serializerTag, ok := field.Tag.Lookup("serializer"); ok {
		}

		fields[field.Name] = serializerField
	}

	return &BaseSerializer{
		Model:  model,
		Fields: fields,
	}
}

func (s *BaseSerializer) Serialize(obj interface{}) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	objValue := reflect.ValueOf(obj)
	if objValue.Kind() == reflect.Ptr {
		objValue = objValue.Elem()
	}

	if objValue.Type() != reflect.TypeOf(s.Model) && objValue.Type() != reflect.TypeOf(s.Model).Elem() {
		return nil, errors.New("object type does not match serializer model type")
	}

	for name, field := range s.Fields {
		if field.WriteOnly {
			continue
		}

		fieldValue := objValue.FieldByName(field.SourceField)
		if !fieldValue.IsValid() {
			continue
		}

		switch fieldValue.Type().Kind() {
		case reflect.Struct:
			if fieldValue.Type() == reflect.TypeOf(time.Time{}) {
				result[name] = fieldValue.Interface()
			} else if field.RelatedModel != nil {
				if field.ManyRelated {
				} else {
				}
			} else {
				data, err := json.Marshal(fieldValue.Interface())
				if err != nil {
					return nil, err
				}
				var mapData map[string]interface{}
				if err := json.Unmarshal(data, &mapData); err != nil {
					return nil, err
				}
				result[name] = mapData
			}
		case reflect.Slice, reflect.Array:
			if field.RelatedModel != nil && field.ManyRelated {
			} else {
				data, err := json.Marshal(fieldValue.Interface())
				if err != nil {
					return nil, err
				}
				var arrayData []interface{}
				if err := json.Unmarshal(data, &arrayData); err != nil {
					return nil, err
				}
				result[name] = arrayData
			}
		case reflect.Map:
			data, err := json.Marshal(fieldValue.Interface())
			if err != nil {
				return nil, err
			}
			var mapData map[string]interface{}
			if err := json.Unmarshal(data, &mapData); err != nil {
				return nil, err
			}
			result[name] = mapData
		default:
			result[name] = fieldValue.Interface()
		}
	}

	return result, nil
}

func (s *BaseSerializer) Deserialize(data map[string]interface{}) (interface{}, error) {
	validatedData, err := s.ValidateData(data)
	if err != nil {
		return nil, err
	}

	modelType := reflect.TypeOf(s.Model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	objValue := reflect.New(modelType).Elem()

	for name, field := range s.Fields {
		if field.ReadOnly {
			continue
		}

		value, ok := validatedData[name]
		if !ok {
			if field.DefaultValue != nil {
				objValue.FieldByName(field.SourceField).Set(reflect.ValueOf(field.DefaultValue))
			}
			continue
		}

		fieldValue := objValue.FieldByName(field.SourceField)
		if !fieldValue.IsValid() || !fieldValue.CanSet() {
			continue
		}

		switch fieldValue.Type().Kind() {
		case reflect.String:
			if strValue, ok := value.(string); ok {
				fieldValue.SetString(strValue)
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			switch v := value.(type) {
			case int:
				fieldValue.SetInt(int64(v))
			case int64:
				fieldValue.SetInt(v)
			case float64:
				fieldValue.SetInt(int64(v))
			case string:
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			switch v := value.(type) {
			case int:
				fieldValue.SetUint(uint64(v))
			case int64:
				fieldValue.SetUint(uint64(v))
			case float64:
				fieldValue.SetUint(uint64(v))
			case string:
			}
		case reflect.Float32, reflect.Float64:
			switch v := value.(type) {
			case int:
				fieldValue.SetFloat(float64(v))
			case int64:
				fieldValue.SetFloat(float64(v))
			case float64:
				fieldValue.SetFloat(v)
			case string:
			}
		case reflect.Bool:
			switch v := value.(type) {
			case bool:
				fieldValue.SetBool(v)
			case string:
				fieldValue.SetBool(v == "true" || v == "1" || v == "yes")
			case int:
				fieldValue.SetBool(v != 0)
			}
		case reflect.Struct:
			if fieldValue.Type() == reflect.TypeOf(time.Time{}) {
				switch v := value.(type) {
				case string:
				case time.Time:
					fieldValue.Set(reflect.ValueOf(v))
				}
			} else if field.RelatedModel != nil {
			} else {
			}
		case reflect.Slice, reflect.Array:
			if field.RelatedModel != nil && field.ManyRelated {
			} else {
			}
		case reflect.Map:
		}
	}

	return objValue.Addr().Interface(), nil
}

func (s *BaseSerializer) ValidateData(data map[string]interface{}) (map[string]interface{}, error) {
	validatedData := make(map[string]interface{})
	errors := make(map[string][]string)

	for name, field := range s.Fields {
		if field.ReadOnly {
			continue
		}

		value, ok := data[name]
		if !ok {
			if field.Required {
				errors[name] = append(errors[name], "This field is required.")
			}
			continue
		}

		for _, validator := range field.Validators {
			if err := validator(value); err != nil {
				errors[name] = append(errors[name], err.Error())
			}
		}

		validatedData[name] = value
	}

	if len(errors) > 0 {
		return nil, &ValidationError{Errors: errors}
	}

	return validatedData, nil
}

func (s *BaseSerializer) GetFields() map[string]SerializerField {
	return s.Fields
}

func (s *BaseSerializer) GetModel() interface{} {
	return s.Model
}

type ValidationError struct {
	Errors map[string][]string
}

func (e *ValidationError) Error() string {
	return "Validation error"
}

type ModelSerializer struct {
	BaseSerializer
	DB models.DB
}

func NewModelSerializer(model interface{}, db models.DB) *ModelSerializer {
	return &ModelSerializer{
		BaseSerializer: *NewSerializer(model),
		DB:             db,
	}
}

func (s *ModelSerializer) Create(data map[string]interface{}) (interface{}, error) {
	obj, err := s.Deserialize(data)
	if err != nil {
		return nil, err
	}

	if err := s.DB.Create(obj).Error; err != nil {
		return nil, err
	}

	return obj, nil
}

func (s *ModelSerializer) Update(instance interface{}, data map[string]interface{}) (interface{}, error) {
	instanceValue := reflect.ValueOf(instance)
	if instanceValue.Kind() == reflect.Ptr {
		instanceValue = instanceValue.Elem()
	}
	idField := instanceValue.FieldByName("ID")
	if !idField.IsValid() {
		return nil, errors.New("instance has no ID field")
	}
	id := idField.Interface()

	obj, err := s.Deserialize(data)
	if err != nil {
		return nil, err
	}

	objValue := reflect.ValueOf(obj)
	if objValue.Kind() == reflect.Ptr {
		objValue = objValue.Elem()
	}
	objValue.FieldByName("ID").Set(reflect.ValueOf(id))

	if err := s.DB.Save(obj).Error; err != nil {
		return nil, err
	}

	return obj, nil
}

func SerializerMany(serializer Serializer, objects interface{}) ([]map[string]interface{}, error) {
	objectsValue := reflect.ValueOf(objects)
	if objectsValue.Kind() == reflect.Ptr {
		objectsValue = objectsValue.Elem()
	}

	if objectsValue.Kind() != reflect.Slice && objectsValue.Kind() != reflect.Array {
		return nil, errors.New("objects must be a slice or array")
	}

	result := make([]map[string]interface{}, objectsValue.Len())
	for i := 0; i < objectsValue.Len(); i++ {
		obj := objectsValue.Index(i).Interface()
		data, err := serializer.Serialize(obj)
		if err != nil {
			return nil, err
		}
		result[i] = data
	}

	return result, nil
}


func RequiredValidator(value interface{}) error {
	if value == nil {
		return errors.New("This field is required.")
	}

	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		if v.String() == "" {
			return errors.New("This field is required.")
		}
	case reflect.Slice, reflect.Array, reflect.Map:
		if v.Len() == 0 {
			return errors.New("This field is required.")
		}
	}

	return nil
}

func MaxLengthValidator(maxLength int) ValidatorFunc {
	return func(value interface{}) error {
		v := reflect.ValueOf(value)
		if v.Kind() == reflect.String {
			if len(v.String()) > maxLength {
				return errors.New("This field cannot be longer than " + string(maxLength) + " characters.")
			}
		}
		return nil
	}
}

func MinLengthValidator(minLength int) ValidatorFunc {
	return func(value interface{}) error {
		v := reflect.ValueOf(value)
		if v.Kind() == reflect.String {
			if len(v.String()) < minLength {
				return errors.New("This field cannot be shorter than " + string(minLength) + " characters.")
			}
		}
		return nil
	}
}

func RegexValidator(regex string) ValidatorFunc {
	return func(value interface{}) error {
		v := reflect.ValueOf(value)
		if v.Kind() == reflect.String {
		}
		return nil
	}
}

func EmailValidator(value interface{}) error {
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.String {
	}
	return nil
}

func URLValidator(value interface{}) error {
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.String {
	}
	return nil
}

func MinValueValidator(minValue float64) ValidatorFunc {
	return func(value interface{}) error {
		v := reflect.ValueOf(value)
		switch v.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if float64(v.Int()) < minValue {
				return errors.New("This field must be greater than or equal to " + string(minValue) + ".")
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if float64(v.Uint()) < minValue {
				return errors.New("This field must be greater than or equal to " + string(minValue) + ".")
			}
		case reflect.Float32, reflect.Float64:
			if v.Float() < minValue {
				return errors.New("This field must be greater than or equal to " + string(minValue) + ".")
			}
		}
		return nil
	}
}

func MaxValueValidator(maxValue float64) ValidatorFunc {
	return func(value interface{}) error {
		v := reflect.ValueOf(value)
		switch v.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if float64(v.Int()) > maxValue {
				return errors.New("This field must be less than or equal to " + string(maxValue) + ".")
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if float64(v.Uint()) > maxValue {
				return errors.New("This field must be less than or equal to " + string(maxValue) + ".")
			}
		case reflect.Float32, reflect.Float64:
			if v.Float() > maxValue {
				return errors.New("This field must be less than or equal to " + string(maxValue) + ".")
			}
		}
		return nil
	}
}
