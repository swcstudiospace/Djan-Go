package views

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/spectrumwebco/django-go/src/auth"
	"github.com/spectrumwebco/django-go/src/core/models"
	"gorm.io/gorm"
)

type ViewSet struct {
	Model          interface{}
	DB             *gorm.DB
	Serializer     Serializer
	BasePath       string
	Router         *gin.RouterGroup
	Validators     map[string][]ValidatorFunc
	Authentication []AuthenticationFunc
	Permissions    []PermissionFunc
	Pagination     *PaginationConfig
	Filtering      *FilteringConfig
	Ordering       *OrderingConfig
	Search         *SearchConfig
}

type AuthenticationFunc func(*gin.Context) (*auth.User, error)

type PermissionFunc func(*gin.Context, *auth.User) error

type PaginationConfig struct {
	PageSize       int
	MaxPageSize    int
	PageQueryParam string
	Enabled        bool
}

type FilteringConfig struct {
	Fields  []string
	Enabled bool
}

type OrderingConfig struct {
	Fields         []string
	OrderingParam  string
	DefaultOrdering string
	Enabled        bool
}

type SearchConfig struct {
	Fields       []string
	SearchParam  string
	Enabled      bool
}

func NewViewSet(model interface{}, db *gorm.DB, serializer Serializer, router *gin.RouterGroup, basePath string) *ViewSet {
	return &ViewSet{
		Model:          model,
		DB:             db,
		Serializer:     serializer,
		BasePath:       basePath,
		Router:         router,
		Validators:     make(map[string][]ValidatorFunc),
		Authentication: []AuthenticationFunc{},
		Permissions:    []PermissionFunc{},
		Pagination: &PaginationConfig{
			PageSize:       100,
			MaxPageSize:    1000,
			PageQueryParam: "page",
			Enabled:        true,
		},
		Filtering: &FilteringConfig{
			Fields:  []string{},
			Enabled: true,
		},
		Ordering: &OrderingConfig{
			Fields:         []string{},
			OrderingParam:  "ordering",
			DefaultOrdering: "id",
			Enabled:        true,
		},
		Search: &SearchConfig{
			Fields:       []string{},
			SearchParam:  "search",
			Enabled:      true,
		},
	}
}

func (v *ViewSet) Register() {
	v.Router.GET(v.BasePath, v.listHandler())

	v.Router.GET(v.BasePath+"/:id", v.retrieveHandler())

	v.Router.POST(v.BasePath, v.createHandler())

	v.Router.PUT(v.BasePath+"/:id", v.updateHandler())
	v.Router.PATCH(v.BasePath+"/:id", v.partialUpdateHandler())

	v.Router.DELETE(v.BasePath+"/:id", v.destroyHandler())
}

func (v *ViewSet) RegisterCustomAction(method, path string, handler gin.HandlerFunc) {
	v.Router.Handle(method, v.BasePath+path, handler)
}

func (v *ViewSet) AddAuthentication(auth AuthenticationFunc) {
	v.Authentication = append(v.Authentication, auth)
}

func (v *ViewSet) AddPermission(perm PermissionFunc) {
	v.Permissions = append(v.Permissions, perm)
}

func (v *ViewSet) AddValidator(field string, validator ValidatorFunc) {
	if _, ok := v.Validators[field]; !ok {
		v.Validators[field] = []ValidatorFunc{}
	}
	v.Validators[field] = append(v.Validators[field], validator)
}

func (v *ViewSet) SetPagination(pageSize, maxPageSize int, pageQueryParam string, enabled bool) {
	v.Pagination = &PaginationConfig{
		PageSize:       pageSize,
		MaxPageSize:    maxPageSize,
		PageQueryParam: pageQueryParam,
		Enabled:        enabled,
	}
}

func (v *ViewSet) SetFiltering(fields []string, enabled bool) {
	v.Filtering = &FilteringConfig{
		Fields:  fields,
		Enabled: enabled,
	}
}

func (v *ViewSet) SetOrdering(fields []string, orderingParam, defaultOrdering string, enabled bool) {
	v.Ordering = &OrderingConfig{
		Fields:         fields,
		OrderingParam:  orderingParam,
		DefaultOrdering: defaultOrdering,
		Enabled:        enabled,
	}
}

func (v *ViewSet) SetSearch(fields []string, searchParam string, enabled bool) {
	v.Search = &SearchConfig{
		Fields:       fields,
		SearchParam:  searchParam,
		Enabled:      enabled,
	}
}

func (v *ViewSet) authenticate(c *gin.Context) (*auth.User, error) {
	if len(v.Authentication) == 0 {
		return nil, nil
	}

	for _, authFunc := range v.Authentication {
		user, err := authFunc(c)
		if err != nil {
			return nil, err
		}
		if user != nil {
			return user, nil
		}
	}

	return nil, errors.New("authentication required")
}

func (v *ViewSet) checkPermissions(c *gin.Context, user *auth.User) error {
	if len(v.Permissions) == 0 {
		return nil
	}

	for _, permFunc := range v.Permissions {
		if err := permFunc(c, user); err != nil {
			return err
		}
	}

	return nil
}

func (v *ViewSet) getQueryset(c *gin.Context) *gorm.DB {
	query := v.DB.Model(v.Model)

	if v.Filtering.Enabled {
		for _, field := range v.Filtering.Fields {
			value := c.Query(field)
			if value != "" {
				query = query.Where(fmt.Sprintf("%s = ?", field), value)
			}
		}
	}

	if v.Ordering.Enabled {
		ordering := c.DefaultQuery(v.Ordering.OrderingParam, v.Ordering.DefaultOrdering)
		if ordering != "" {
			query = query.Order(ordering)
		}
	}

	if v.Search.Enabled {
		search := c.Query(v.Search.SearchParam)
		if search != "" && len(v.Search.Fields) > 0 {
			var conditions []string
			var values []interface{}
			for _, field := range v.Search.Fields {
				conditions = append(conditions, fmt.Sprintf("%s LIKE ?", field))
				values = append(values, "%"+search+"%")
			}
			query = query.Where(conditions[0], values...)
			for i := 1; i < len(conditions); i++ {
				query = query.Or(conditions[i], values[i])
			}
		}
	}

	return query
}

func (v *ViewSet) listHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := v.authenticate(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := v.checkPermissions(c, user); err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			return
		}

		query := v.getQueryset(c)

		var count int64
		query.Count(&count)

		if v.Pagination.Enabled {
			page, _ := strconv.Atoi(c.DefaultQuery(v.Pagination.PageQueryParam, "1"))
			pageSize := v.Pagination.PageSize
			if page < 1 {
				page = 1
			}
			if pageSize > v.Pagination.MaxPageSize {
				pageSize = v.Pagination.MaxPageSize
			}
			offset := (page - 1) * pageSize
			query = query.Limit(pageSize).Offset(offset)
		}

		modelType := reflect.TypeOf(v.Model)
		if modelType.Kind() == reflect.Ptr {
			modelType = modelType.Elem()
		}
		sliceType := reflect.SliceOf(modelType)
		slice := reflect.MakeSlice(sliceType, 0, 0)
		slicePtr := reflect.New(sliceType)
		slicePtr.Elem().Set(slice)

		if err := query.Find(slicePtr.Interface()).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		results, err := SerializerMany(v.Serializer, slicePtr.Interface())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		if v.Pagination.Enabled {
			page, _ := strconv.Atoi(c.DefaultQuery(v.Pagination.PageQueryParam, "1"))
			pageSize := v.Pagination.PageSize
			if pageSize > v.Pagination.MaxPageSize {
				pageSize = v.Pagination.MaxPageSize
			}
			totalPages := (int(count) + pageSize - 1) / pageSize

			c.JSON(http.StatusOK, gin.H{
				"count":       count,
				"page":        page,
				"page_size":   pageSize,
				"total_pages": totalPages,
				"results":     results,
			})
		} else {
			c.JSON(http.StatusOK, results)
		}
	}
}

func (v *ViewSet) retrieveHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := v.authenticate(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := v.checkPermissions(c, user); err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			return
		}

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "ID is required",
			})
			return
		}

		modelType := reflect.TypeOf(v.Model)
		if modelType.Kind() == reflect.Ptr {
			modelType = modelType.Elem()
		}
		obj := reflect.New(modelType).Interface()

		if err := v.DB.First(obj, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "Object not found",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		result, err := v.Serializer.Serialize(obj)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

func (v *ViewSet) createHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := v.authenticate(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := v.checkPermissions(c, user); err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			return
		}

		var data map[string]interface{}
		if err := c.BindJSON(&data); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		for field, validators := range v.Validators {
			if value, ok := data[field]; ok {
				for _, validator := range validators {
					if err := validator(value); err != nil {
						c.JSON(http.StatusBadRequest, gin.H{
							"error": fmt.Sprintf("Field %s: %s", field, err.Error()),
						})
						return
					}
				}
			}
		}

		obj, err := v.Serializer.Deserialize(data)
		if err != nil {
			if validationErr, ok := err.(*ValidationError); ok {
				c.JSON(http.StatusBadRequest, gin.H{
					"errors": validationErr.Errors,
				})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := v.DB.Create(obj).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		result, err := v.Serializer.Serialize(obj)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, result)
	}
}

func (v *ViewSet) updateHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := v.authenticate(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := v.checkPermissions(c, user); err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			return
		}

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "ID is required",
			})
			return
		}

		modelType := reflect.TypeOf(v.Model)
		if modelType.Kind() == reflect.Ptr {
			modelType = modelType.Elem()
		}
		obj := reflect.New(modelType).Interface()

		if err := v.DB.First(obj, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "Object not found",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		var data map[string]interface{}
		if err := c.BindJSON(&data); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		for field, validators := range v.Validators {
			if value, ok := data[field]; ok {
				for _, validator := range validators {
					if err := validator(value); err != nil {
						c.JSON(http.StatusBadRequest, gin.H{
							"error": fmt.Sprintf("Field %s: %s", field, err.Error()),
						})
						return
					}
				}
			}
		}

		if err := v.DB.Model(obj).Updates(data).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := v.DB.First(obj, id).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		result, err := v.Serializer.Serialize(obj)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

func (v *ViewSet) partialUpdateHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := v.authenticate(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := v.checkPermissions(c, user); err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			return
		}

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "ID is required",
			})
			return
		}

		modelType := reflect.TypeOf(v.Model)
		if modelType.Kind() == reflect.Ptr {
			modelType = modelType.Elem()
		}
		obj := reflect.New(modelType).Interface()

		if err := v.DB.First(obj, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "Object not found",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		var data map[string]interface{}
		if err := c.BindJSON(&data); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		for field, validators := range v.Validators {
			if value, ok := data[field]; ok {
				for _, validator := range validators {
					if err := validator(value); err != nil {
						c.JSON(http.StatusBadRequest, gin.H{
							"error": fmt.Sprintf("Field %s: %s", field, err.Error()),
						})
						return
					}
				}
			}
		}

		if err := v.DB.Model(obj).Updates(data).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := v.DB.First(obj, id).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		result, err := v.Serializer.Serialize(obj)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

func (v *ViewSet) destroyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := v.authenticate(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := v.checkPermissions(c, user); err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			return
		}

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "ID is required",
			})
			return
		}

		modelType := reflect.TypeOf(v.Model)
		if modelType.Kind() == reflect.Ptr {
			modelType = modelType.Elem()
		}
		obj := reflect.New(modelType).Interface()

		if err := v.DB.First(obj, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "Object not found",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := v.DB.Delete(obj).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusNoContent, nil)
	}
}

type ModelViewSet struct {
	ViewSet
	ModelSerializer *ModelSerializer
}

func NewModelViewSet(model interface{}, db *gorm.DB, router *gin.RouterGroup, basePath string) *ModelViewSet {
	serializer := NewModelSerializer(model, db)
	return &ModelViewSet{
		ViewSet:         *NewViewSet(model, db, serializer, router, basePath),
		ModelSerializer: serializer,
	}
}

type ReadOnlyModelViewSet struct {
	ViewSet
}

func (v *ReadOnlyModelViewSet) Register() {
	v.Router.GET(v.BasePath, v.listHandler())

	v.Router.GET(v.BasePath+"/:id", v.retrieveHandler())
}

func NewReadOnlyModelViewSet(model interface{}, db *gorm.DB, serializer Serializer, router *gin.RouterGroup, basePath string) *ReadOnlyModelViewSet {
	return &ReadOnlyModelViewSet{
		ViewSet: *NewViewSet(model, db, serializer, router, basePath),
	}
}
