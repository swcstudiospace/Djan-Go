package views

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
	"github.com/spectrumwebco/django-go/src/core/models"
)

type View interface {
	Dispatch(*gin.Context)
}

type BaseView struct {
	AllowedMethods []string
}

func (v *BaseView) Dispatch(c *gin.Context) {
	if len(v.AllowedMethods) > 0 {
		methodAllowed := false
		for _, method := range v.AllowedMethods {
			if c.Request.Method == method {
				methodAllowed = true
				break
			}
		}
		if !methodAllowed {
			c.AbortWithStatus(http.StatusMethodNotAllowed)
			return
		}
	}

	switch c.Request.Method {
	case http.MethodGet:
		if method := reflect.ValueOf(v).MethodByName("Get"); method.IsValid() {
			method.Call([]reflect.Value{reflect.ValueOf(c)})
			return
		}
	case http.MethodPost:
		if method := reflect.ValueOf(v).MethodByName("Post"); method.IsValid() {
			method.Call([]reflect.Value{reflect.ValueOf(c)})
			return
		}
	case http.MethodPut:
		if method := reflect.ValueOf(v).MethodByName("Put"); method.IsValid() {
			method.Call([]reflect.Value{reflect.ValueOf(c)})
			return
		}
	case http.MethodPatch:
		if method := reflect.ValueOf(v).MethodByName("Patch"); method.IsValid() {
			method.Call([]reflect.Value{reflect.ValueOf(c)})
			return
		}
	case http.MethodDelete:
		if method := reflect.ValueOf(v).MethodByName("Delete"); method.IsValid() {
			method.Call([]reflect.Value{reflect.ValueOf(c)})
			return
		}
	case http.MethodHead:
		if method := reflect.ValueOf(v).MethodByName("Head"); method.IsValid() {
			method.Call([]reflect.Value{reflect.ValueOf(c)})
			return
		}
	case http.MethodOptions:
		if method := reflect.ValueOf(v).MethodByName("Options"); method.IsValid() {
			method.Call([]reflect.Value{reflect.ValueOf(c)})
			return
		}
	}

	c.AbortWithStatus(http.StatusMethodNotAllowed)
}

type TemplateView struct {
	BaseView
	TemplateName string
	Context      map[string]interface{}
}

func (v *TemplateView) Get(c *gin.Context) {
	c.HTML(http.StatusOK, v.TemplateName, v.GetContext(c))
}

func (v *TemplateView) GetContext(c *gin.Context) map[string]interface{} {
	context := make(map[string]interface{})
	if v.Context != nil {
		for key, value := range v.Context {
			context[key] = value
		}
	}
	return context
}

type RedirectView struct {
	BaseView
	URL         string
	Permanent   bool
	QueryString bool
}

func (v *RedirectView) Get(c *gin.Context) {
	url := v.URL
	if v.QueryString && len(c.Request.URL.RawQuery) > 0 {
		url = fmt.Sprintf("%s?%s", url, c.Request.URL.RawQuery)
	}

	if v.Permanent {
		c.Redirect(http.StatusMovedPermanently, url)
	} else {
		c.Redirect(http.StatusFound, url)
	}
}

type JSONResponse struct {
	Data interface{} `json:"data,omitempty"`
	Meta interface{} `json:"meta,omitempty"`
}

type JSONView struct {
	BaseView
}

func (v *JSONView) Render(c *gin.Context, data interface{}, meta interface{}, status int) {
	response := JSONResponse{
		Data: data,
		Meta: meta,
	}
	c.JSON(status, response)
}

type ListView struct {
	BaseView
	Model          interface{}
	QuerySet       *models.QuerySet
	Paginate       bool
	PageSize       int
	AllowFiltering bool
	AllowOrdering  bool
	OrderingFields []string
	FilterFields   []string
}

func (v *ListView) Get(c *gin.Context) {
	querySet := v.GetQuerySet(c)

	if v.AllowFiltering {
		querySet = v.ApplyFiltering(c, querySet)
	}

	if v.AllowOrdering {
		querySet = v.ApplyOrdering(c, querySet)
	}

	if v.Paginate {
		querySet = v.ApplyPagination(c, querySet)
	}

	objects := querySet.All()

	v.Render(c, objects, nil, http.StatusOK)
}

func (v *ListView) GetQuerySet(c *gin.Context) *models.QuerySet {
	if v.QuerySet != nil {
		return v.QuerySet
	}
	return models.NewQuerySet(nil, v.Model)
}

func (v *ListView) ApplyFiltering(c *gin.Context, querySet *models.QuerySet) *models.QuerySet {
	return querySet
}

func (v *ListView) ApplyOrdering(c *gin.Context, querySet *models.QuerySet) *models.QuerySet {
	return querySet
}

func (v *ListView) ApplyPagination(c *gin.Context, querySet *models.QuerySet) *models.QuerySet {
	return querySet
}

func (v *ListView) Render(c *gin.Context, data interface{}, meta interface{}, status int) {
	response := JSONResponse{
		Data: data,
		Meta: meta,
	}
	c.JSON(status, response)
}

type DetailView struct {
	BaseView
	Model        interface{}
	QuerySet     *models.QuerySet
	LookupField  string
	LookupURL    string
	AllowUpdates bool
	AllowDeletes bool
}

func (v *DetailView) Get(c *gin.Context) {
	object, err := v.GetObject(c)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	v.Render(c, object, nil, http.StatusOK)
}

func (v *DetailView) Put(c *gin.Context) {
	if !v.AllowUpdates {
		c.AbortWithStatus(http.StatusMethodNotAllowed)
		return
	}

	object, err := v.GetObject(c)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	var data map[string]interface{}
	if err := json.NewDecoder(c.Request.Body).Decode(&data); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}


	v.Render(c, object, nil, http.StatusOK)
}

func (v *DetailView) Delete(c *gin.Context) {
	if !v.AllowDeletes {
		c.AbortWithStatus(http.StatusMethodNotAllowed)
		return
	}

	object, err := v.GetObject(c)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}


	v.Render(c, nil, nil, http.StatusNoContent)
}

func (v *DetailView) GetObject(c *gin.Context) (interface{}, error) {
	querySet := v.GetQuerySet(c)

	lookupValue := c.Param(v.LookupURL)
	if lookupValue == "" {
		return nil, fmt.Errorf("lookup value not found")
	}

	query := fmt.Sprintf("%s = ?", v.LookupField)
	return querySet.Filter(query, lookupValue).First()
}

func (v *DetailView) GetQuerySet(c *gin.Context) *models.QuerySet {
	if v.QuerySet != nil {
		return v.QuerySet
	}
	return models.NewQuerySet(nil, v.Model)
}

func (v *DetailView) Render(c *gin.Context, data interface{}, meta interface{}, status int) {
	response := JSONResponse{
		Data: data,
		Meta: meta,
	}
	c.JSON(status, response)
}

type CreateView struct {
	BaseView
	Model interface{}
}

func (v *CreateView) Post(c *gin.Context) {
	var data map[string]interface{}
	if err := json.NewDecoder(c.Request.Body).Decode(&data); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	manager := models.NewManager(nil, v.Model)
	object, err := manager.Create(data)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	v.Render(c, object, nil, http.StatusCreated)
}

func (v *CreateView) Render(c *gin.Context, data interface{}, meta interface{}, status int) {
	response := JSONResponse{
		Data: data,
		Meta: meta,
	}
	c.JSON(status, response)
}

type UpdateView struct {
	BaseView
	Model       interface{}
	QuerySet    *models.QuerySet
	LookupField string
	LookupURL   string
}

func (v *UpdateView) Put(c *gin.Context) {
	object, err := v.GetObject(c)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	var data map[string]interface{}
	if err := json.NewDecoder(c.Request.Body).Decode(&data); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}


	v.Render(c, object, nil, http.StatusOK)
}

func (v *UpdateView) GetObject(c *gin.Context) (interface{}, error) {
	querySet := v.GetQuerySet(c)

	lookupValue := c.Param(v.LookupURL)
	if lookupValue == "" {
		return nil, fmt.Errorf("lookup value not found")
	}

	query := fmt.Sprintf("%s = ?", v.LookupField)
	return querySet.Filter(query, lookupValue).First()
}

func (v *UpdateView) GetQuerySet(c *gin.Context) *models.QuerySet {
	if v.QuerySet != nil {
		return v.QuerySet
	}
	return models.NewQuerySet(nil, v.Model)
}

func (v *UpdateView) Render(c *gin.Context, data interface{}, meta interface{}, status int) {
	response := JSONResponse{
		Data: data,
		Meta: meta,
	}
	c.JSON(status, response)
}

type DeleteView struct {
	BaseView
	Model       interface{}
	QuerySet    *models.QuerySet
	LookupField string
	LookupURL   string
}

func (v *DeleteView) Delete(c *gin.Context) {
	object, err := v.GetObject(c)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}


	v.Render(c, nil, nil, http.StatusNoContent)
}

func (v *DeleteView) GetObject(c *gin.Context) (interface{}, error) {
	querySet := v.GetQuerySet(c)

	lookupValue := c.Param(v.LookupURL)
	if lookupValue == "" {
		return nil, fmt.Errorf("lookup value not found")
	}

	query := fmt.Sprintf("%s = ?", v.LookupField)
	return querySet.Filter(query, lookupValue).First()
}

func (v *DeleteView) GetQuerySet(c *gin.Context) *models.QuerySet {
	if v.QuerySet != nil {
		return v.QuerySet
	}
	return models.NewQuerySet(nil, v.Model)
}

func (v *DeleteView) Render(c *gin.Context, data interface{}, meta interface{}, status int) {
	response := JSONResponse{
		Data: data,
		Meta: meta,
	}
	c.JSON(status, response)
}
