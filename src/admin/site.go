package admin

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spectrumwebco/django-go/src/auth"
	"github.com/spectrumwebco/django-go/src/core"
	"gorm.io/gorm"
)

type Site struct {
	AdminSite
	Router      *gin.Engine
	Context     *core.Context
	AuthBackend auth.Backend
}

func NewSite(app *core.App) *Site {
	site := &Site{
		AdminSite: *NewAdminSite(app.DB),
		Router:    app.Router,
		Context:   app.Context,
	}

	site.registerRoutes()

	return site
}

func (s *Site) registerRoutes() {
	adminGroup := s.Router.Group(s.SiteURL)
	adminGroup.Use(s.adminMiddleware())

	adminGroup.GET("/", s.indexHandler())

	adminGroup.GET("/login/", s.loginHandler())
	adminGroup.POST("/login/", s.loginPostHandler())
	adminGroup.GET("/logout/", s.logoutHandler())

	adminGroup.GET("/password_change/", s.passwordChangeHandler())
	adminGroup.POST("/password_change/", s.passwordChangePostHandler())

	adminGroup.GET("/:model/", s.modelListHandler())

	adminGroup.GET("/:model/add/", s.modelAddHandler())
	adminGroup.POST("/:model/add/", s.modelAddPostHandler())

	adminGroup.GET("/:model/:id/", s.modelChangeHandler())
	adminGroup.POST("/:model/:id/", s.modelChangePostHandler())

	adminGroup.GET("/:model/:id/delete/", s.modelDeleteHandler())
	adminGroup.POST("/:model/:id/delete/", s.modelDeletePostHandler())

	adminGroup.GET("/:model/:id/history/", s.modelHistoryHandler())
	adminGroup.GET("/:model/:id/history/:log_id/", s.modelHistoryDetailHandler())

	adminGroup.Static("/static/", filepath.Join(s.TemplateDir, "static"))
}

func (s *Site) adminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == s.SiteURL+"login/" {
			c.Next()
			return
		}

		session := c.MustGet("session").(*auth.Session)
		userID, ok := session.Values["user_id"].(uint)
		if !ok {
			c.Redirect(http.StatusFound, s.SiteURL+"login/?next="+c.Request.URL.Path)
			c.Abort()
			return
		}

		var user auth.User
		if err := s.DB.First(&user, userID).Error; err != nil {
			c.Redirect(http.StatusFound, s.SiteURL+"login/?next="+c.Request.URL.Path)
			c.Abort()
			return
		}

		if !user.IsStaff {
			c.Redirect(http.StatusFound, s.SiteURL+"login/?next="+c.Request.URL.Path)
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func (s *Site) indexHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)

		c.HTML(http.StatusOK, "admin/index.html", gin.H{
			"site":    s.AdminSite,
			"user":    user,
			"appList": s.AppList,
		})
	}
}

func (s *Site) loginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, "admin/login.html", gin.H{
			"site": s.AdminSite,
			"next": c.Query("next"),
		})
	}
}

func (s *Site) loginPostHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.PostForm("username")
		password := c.PostForm("password")
		next := c.PostForm("next")

		if next == "" {
			next = s.SiteURL
		}

		userManager := auth.NewUserManager(s.DB)
		user, err := userManager.Authenticate(username, password)
		if err != nil {
			c.HTML(http.StatusOK, "admin/login.html", gin.H{
				"site":  s.AdminSite,
				"error": "Invalid username or password",
				"next":  next,
			})
			return
		}

		if !user.IsStaff {
			c.HTML(http.StatusOK, "admin/login.html", gin.H{
				"site":  s.AdminSite,
				"error": "You don't have permission to access the admin site",
				"next":  next,
			})
			return
		}

		session := c.MustGet("session").(*auth.Session)
		session.Values["user_id"] = user.ID
		session.Save(c.Request, c.Writer)

		c.Redirect(http.StatusFound, next)
	}
}

func (s *Site) logoutHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := c.MustGet("session").(*auth.Session)
		session.Values = make(map[interface{}]interface{})
		session.Save(c.Request, c.Writer)

		c.Redirect(http.StatusFound, s.SiteURL+"login/")
	}
}

func (s *Site) passwordChangeHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)

		c.HTML(http.StatusOK, "admin/password_change.html", gin.H{
			"site": s.AdminSite,
			"user": user,
		})
	}
}

func (s *Site) passwordChangePostHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)
		oldPassword := c.PostForm("old_password")
		newPassword1 := c.PostForm("new_password1")
		newPassword2 := c.PostForm("new_password2")

		if !user.CheckPassword(oldPassword) {
			c.HTML(http.StatusOK, "admin/password_change.html", gin.H{
				"site":  s.AdminSite,
				"user":  user,
				"error": "Your old password was entered incorrectly",
			})
			return
		}

		if newPassword1 != newPassword2 {
			c.HTML(http.StatusOK, "admin/password_change.html", gin.H{
				"site":  s.AdminSite,
				"user":  user,
				"error": "The two password fields didn't match",
			})
			return
		}

		if err := user.SetPassword(newPassword1); err != nil {
			c.HTML(http.StatusOK, "admin/password_change.html", gin.H{
				"site":  s.AdminSite,
				"user":  user,
				"error": "Error changing password: " + err.Error(),
			})
			return
		}

		if err := s.DB.Save(&user).Error; err != nil {
			c.HTML(http.StatusOK, "admin/password_change.html", gin.H{
				"site":  s.AdminSite,
				"user":  user,
				"error": "Error saving password: " + err.Error(),
			})
			return
		}

		c.Redirect(http.StatusFound, s.SiteURL+"password_change/done/")
	}
}

func (s *Site) modelListHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)
		modelName := c.Param("model")

		adminModel, ok := s.ModelList[modelName]
		if !ok {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		sliceType := reflect.SliceOf(adminModel.ModelType)
		slice := reflect.MakeSlice(sliceType, 0, 0)
		slicePtr := reflect.New(sliceType)
		slicePtr.Elem().Set(slice)

		query := s.DB.Model(reflect.New(adminModel.ModelType).Interface())

		for _, field := range adminModel.Ordering {
			query = query.Order(field)
		}

		search := c.Query("q")
		if search != "" && len(adminModel.SearchFields) > 0 {
			var conditions []string
			var values []interface{}

			for _, field := range adminModel.SearchFields {
				conditions = append(conditions, fmt.Sprintf("%s LIKE ?", field))
				values = append(values, "%"+search+"%")
			}

			query = query.Where(strings.Join(conditions, " OR "), values...)
		}

		for _, field := range adminModel.ListFilter {
			value := c.Query(field)
			if value != "" {
				query = query.Where(fmt.Sprintf("%s = ?", field), value)
			}
		}

		var count int64
		query.Count(&count)

		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		perPage := 100
		offset := (page - 1) * perPage
		query = query.Limit(perPage).Offset(offset)

		query.Find(slicePtr.Interface())

		var results []map[string]interface{}
		for i := 0; i < slicePtr.Elem().Len(); i++ {
			item := slicePtr.Elem().Index(i)
			result := make(map[string]interface{})

			idField := item.FieldByName("ID")
			if idField.IsValid() {
				result["ID"] = idField.Interface()
			}

			for _, field := range adminModel.ListDisplay {
				f := item.FieldByName(field)
				if f.IsValid() {
					result[field] = f.Interface()
				}
			}

			results = append(results, result)
		}

		c.HTML(http.StatusOK, "admin/model_list.html", gin.H{
			"site":       s.AdminSite,
			"user":       user,
			"model":      adminModel,
			"results":    results,
			"count":      count,
			"page":       page,
			"perPage":    perPage,
			"totalPages": (int(count) + perPage - 1) / perPage,
			"search":     search,
		})
	}
}

func (s *Site) modelAddHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)
		modelName := c.Param("model")

		adminModel, ok := s.ModelList[modelName]
		if !ok {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		var formFields []map[string]interface{}
		for _, field := range adminModel.Fields {
			if field.ReadOnly {
				continue
			}

			formField := map[string]interface{}{
				"name":     field.Name,
				"verbose":  field.Verbose,
				"help":     field.Help,
				"required": field.Required,
				"type":     field.Type.String(),
			}

			if field.Choices != nil {
				formField["choices"] = field.Choices
			}

			formFields = append(formFields, formField)
		}

		c.HTML(http.StatusOK, "admin/model_form.html", gin.H{
			"site":       s.AdminSite,
			"user":       user,
			"model":      adminModel,
			"formFields": formFields,
			"action":     "add",
		})
	}
}

func (s *Site) modelAddPostHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)
		modelName := c.Param("model")

		adminModel, ok := s.ModelList[modelName]
		if !ok {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		modelPtr := reflect.New(adminModel.ModelType)
		model := modelPtr.Elem()

		for _, field := range adminModel.Fields {
			if field.ReadOnly {
				continue
			}

			formValue := c.PostForm(field.Name)
			if formValue == "" && field.Required {
				c.HTML(http.StatusOK, "admin/model_form.html", gin.H{
					"site":   s.AdminSite,
					"user":   user,
					"model":  adminModel,
					"action": "add",
					"error":  fmt.Sprintf("Field %s is required", field.Verbose),
				})
				return
			}

			modelField := model.FieldByName(field.Name)
			if modelField.IsValid() && modelField.CanSet() {
				switch field.Type.Kind() {
				case reflect.String:
					modelField.SetString(formValue)
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					if formValue != "" {
						intValue, err := strconv.ParseInt(formValue, 10, 64)
						if err == nil {
							modelField.SetInt(intValue)
						}
					}
				case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
					if formValue != "" {
						uintValue, err := strconv.ParseUint(formValue, 10, 64)
						if err == nil {
							modelField.SetUint(uintValue)
						}
					}
				case reflect.Float32, reflect.Float64:
					if formValue != "" {
						floatValue, err := strconv.ParseFloat(formValue, 64)
						if err == nil {
							modelField.SetFloat(floatValue)
						}
					}
				case reflect.Bool:
					modelField.SetBool(formValue == "on" || formValue == "true" || formValue == "1")
				}
			}
		}

		if err := s.DB.Create(modelPtr.Interface()).Error; err != nil {
			c.HTML(http.StatusOK, "admin/model_form.html", gin.H{
				"site":   s.AdminSite,
				"user":   user,
				"model":  adminModel,
				"action": "add",
				"error":  "Error saving model: " + err.Error(),
			})
			return
		}

		idField := model.FieldByName("ID")
		if idField.IsValid() {
			s.LogAction(
				user.ID,
				modelName,
				fmt.Sprintf("%v", idField.Interface()),
				fmt.Sprintf("%v", model),
				ActionAddition,
				"Added.",
			)
		}

		c.Redirect(http.StatusFound, s.SiteURL+modelName+"/")
	}
}

func (s *Site) modelChangeHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)
		modelName := c.Param("model")
		id := c.Param("id")

		adminModel, ok := s.ModelList[modelName]
		if !ok {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		modelPtr := reflect.New(adminModel.ModelType)
		if err := s.DB.First(modelPtr.Interface(), id).Error; err != nil {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		model := modelPtr.Elem()

		var formFields []map[string]interface{}
		for _, field := range adminModel.Fields {
			formField := map[string]interface{}{
				"name":     field.Name,
				"verbose":  field.Verbose,
				"help":     field.Help,
				"required": field.Required,
				"type":     field.Type.String(),
				"readonly": field.ReadOnly,
			}

			modelField := model.FieldByName(field.Name)
			if modelField.IsValid() {
				formField["value"] = modelField.Interface()
			}

			if field.Choices != nil {
				formField["choices"] = field.Choices
			}

			formFields = append(formFields, formField)
		}

		c.HTML(http.StatusOK, "admin/model_form.html", gin.H{
			"site":       s.AdminSite,
			"user":       user,
			"model":      adminModel,
			"formFields": formFields,
			"action":     "change",
			"id":         id,
		})
	}
}

func (s *Site) modelChangePostHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)
		modelName := c.Param("model")
		id := c.Param("id")

		adminModel, ok := s.ModelList[modelName]
		if !ok {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		modelPtr := reflect.New(adminModel.ModelType)
		if err := s.DB.First(modelPtr.Interface(), id).Error; err != nil {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		model := modelPtr.Elem()

		for _, field := range adminModel.Fields {
			if field.ReadOnly {
				continue
			}

			formValue := c.PostForm(field.Name)
			if formValue == "" && field.Required {
				c.HTML(http.StatusOK, "admin/model_form.html", gin.H{
					"site":   s.AdminSite,
					"user":   user,
					"model":  adminModel,
					"action": "change",
					"id":     id,
					"error":  fmt.Sprintf("Field %s is required", field.Verbose),
				})
				return
			}

			modelField := model.FieldByName(field.Name)
			if modelField.IsValid() && modelField.CanSet() {
				switch field.Type.Kind() {
				case reflect.String:
					modelField.SetString(formValue)
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					if formValue != "" {
						intValue, err := strconv.ParseInt(formValue, 10, 64)
						if err == nil {
							modelField.SetInt(intValue)
						}
					}
				case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
					if formValue != "" {
						uintValue, err := strconv.ParseUint(formValue, 10, 64)
						if err == nil {
							modelField.SetUint(uintValue)
						}
					}
				case reflect.Float32, reflect.Float64:
					if formValue != "" {
						floatValue, err := strconv.ParseFloat(formValue, 64)
						if err == nil {
							modelField.SetFloat(floatValue)
						}
					}
				case reflect.Bool:
					modelField.SetBool(formValue == "on" || formValue == "true" || formValue == "1")
				}
			}
		}

		if err := s.DB.Save(modelPtr.Interface()).Error; err != nil {
			c.HTML(http.StatusOK, "admin/model_form.html", gin.H{
				"site":   s.AdminSite,
				"user":   user,
				"model":  adminModel,
				"action": "change",
				"id":     id,
				"error":  "Error saving model: " + err.Error(),
			})
			return
		}

		s.LogAction(
			user.ID,
			modelName,
			id,
			fmt.Sprintf("%v", model),
			ActionChange,
			"Changed.",
		)

		c.Redirect(http.StatusFound, s.SiteURL+modelName+"/")
	}
}

func (s *Site) modelDeleteHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)
		modelName := c.Param("model")
		id := c.Param("id")

		adminModel, ok := s.ModelList[modelName]
		if !ok {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		modelPtr := reflect.New(adminModel.ModelType)
		if err := s.DB.First(modelPtr.Interface(), id).Error; err != nil {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		model := modelPtr.Elem()

		c.HTML(http.StatusOK, "admin/model_delete.html", gin.H{
			"site":   s.AdminSite,
			"user":   user,
			"model":  adminModel,
			"id":     id,
			"object": model,
		})
	}
}

func (s *Site) modelDeletePostHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)
		modelName := c.Param("model")
		id := c.Param("id")

		adminModel, ok := s.ModelList[modelName]
		if !ok {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		modelPtr := reflect.New(adminModel.ModelType)
		if err := s.DB.First(modelPtr.Interface(), id).Error; err != nil {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		model := modelPtr.Elem()
		objectRepr := fmt.Sprintf("%v", model)

		if err := s.DB.Delete(modelPtr.Interface()).Error; err != nil {
			c.HTML(http.StatusOK, "admin/model_delete.html", gin.H{
				"site":   s.AdminSite,
				"user":   user,
				"model":  adminModel,
				"id":     id,
				"object": model,
				"error":  "Error deleting model: " + err.Error(),
			})
			return
		}

		s.LogAction(
			user.ID,
			modelName,
			id,
			objectRepr,
			ActionDeletion,
			"Deleted.",
		)

		c.Redirect(http.StatusFound, s.SiteURL+modelName+"/")
	}
}

func (s *Site) modelHistoryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)
		modelName := c.Param("model")
		id := c.Param("id")

		adminModel, ok := s.ModelList[modelName]
		if !ok {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		modelPtr := reflect.New(adminModel.ModelType)
		if err := s.DB.First(modelPtr.Interface(), id).Error; err != nil {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		model := modelPtr.Elem()

		var logEntries []LogEntry
		if err := s.DB.Where("content_type = ? AND object_id = ?", modelName, id).Order("action_time DESC").Find(&logEntries).Error; err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}

		c.HTML(http.StatusOK, "admin/model_history.html", gin.H{
			"site":       s.AdminSite,
			"user":       user,
			"model":      adminModel,
			"id":         id,
			"object":     model,
			"logEntries": logEntries,
		})
	}
}

func (s *Site) modelHistoryDetailHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(auth.User)
		modelName := c.Param("model")
		id := c.Param("id")
		logID := c.Param("log_id")

		adminModel, ok := s.ModelList[modelName]
		if !ok {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		modelPtr := reflect.New(adminModel.ModelType)
		if err := s.DB.First(modelPtr.Interface(), id).Error; err != nil {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		model := modelPtr.Elem()

		var logEntry LogEntry
		if err := s.DB.First(&logEntry, logID).Error; err != nil {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		c.HTML(http.StatusOK, "admin/model_history_detail.html", gin.H{
			"site":     s.AdminSite,
			"user":     user,
			"model":    adminModel,
			"id":       id,
			"object":   model,
			"logEntry": logEntry,
		})
	}
}
