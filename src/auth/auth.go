package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spectrumwebco/django-go/src/core/models"
	"github.com/spectrumwebco/django-go/src/db"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	models.Model
	Username        string `gorm:"size:150;uniqueIndex"`
	Email           string `gorm:"size:254"`
	Password        string `gorm:"size:128"`
	FirstName       string `gorm:"size:150"`
	LastName        string `gorm:"size:150"`
	IsActive        bool   `gorm:"default:true"`
	IsStaff         bool   `gorm:"default:false"`
	IsSuperuser     bool   `gorm:"default:false"`
	LastLogin       *time.Time
	DateJoined      time.Time `gorm:"autoCreateTime"`
	Groups          []Group   `gorm:"many2many:user_groups;"`
	UserPermissions []Permission `gorm:"many2many:user_permissions;"`
}

type Group struct {
	models.Model
	Name        string       `gorm:"size:150;uniqueIndex"`
	Permissions []Permission `gorm:"many2many:group_permissions;"`
}

type Permission struct {
	models.Model
	Name         string `gorm:"size:255"`
	ContentType  string `gorm:"size:100"`
	CodeName     string `gorm:"size:100"`
	ContentModel string `gorm:"size:100"`
}

type Session struct {
	models.Model
	SessionKey  string    `gorm:"size:40;primaryKey"`
	SessionData string    `gorm:"type:text"`
	ExpireDate  time.Time
	UserID      uint
	User        User `gorm:"foreignKey:UserID"`
}

type Backend interface {
	Authenticate(username, password string) (*User, error)
	GetUser(userID uint) (*User, error)
	HasPermission(c *gin.Context, model interface{}, permission string) bool
	HasModule(c *gin.Context, module string) bool
}

type ModelBackend struct {
	DB db.Database
}

var DefaultBackend Backend = &ModelBackend{}

func (b *ModelBackend) Authenticate(username, password string) (*User, error) {
	var user User
	if err := b.DB.GetDB().Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, errors.New("user is not active")
	}

	if !checkPassword(password, user.Password) {
		return nil, errors.New("incorrect password")
	}

	return &user, nil
}

func (b *ModelBackend) GetUser(userID uint) (*User, error) {
	var user User
	if err := b.DB.GetDB().First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (b *ModelBackend) HasPermission(c *gin.Context, model interface{}, permission string) bool {
	userID, exists := c.Get("user_id")
	if !exists {
		return false
	}

	var user User
	if err := b.DB.GetDB().First(&user, userID).Error; err != nil {
		return false
	}

	if user.IsSuperuser {
		return true
	}

	return false
}

func (b *ModelBackend) HasModule(c *gin.Context, module string) bool {
	userID, exists := c.Get("user_id")
	if !exists {
		return false
	}

	var user User
	if err := b.DB.GetDB().First(&user, userID).Error; err != nil {
		return false
	}

	if user.IsSuperuser {
		return true
	}

	if user.IsStaff && module == "admin" {
		return true
	}

	return false
}

func Login(c *gin.Context, user *User) error {
	sessionKey, err := createSession(c, user)
	if err != nil {
		return err
	}

	c.SetCookie("sessionid", sessionKey, 86400*14, "/", "", false, true)

	now := time.Now()
	user.LastLogin = &now
	if err := DefaultBackend.(*ModelBackend).DB.GetDB().Save(user).Error; err != nil {
		return err
	}

	return nil
}

func Logout(c *gin.Context) error {
	sessionKey, err := c.Cookie("sessionid")
	if err != nil {
		return nil
	}

	if err := DefaultBackend.(*ModelBackend).DB.GetDB().Where("session_key = ?", sessionKey).Delete(&Session{}).Error; err != nil {
		return err
	}

	c.SetCookie("sessionid", "", -1, "/", "", false, true)

	return nil
}

func GetCurrentUser(c *gin.Context) (*User, error) {
	userID, exists := c.Get("user_id")
	if !exists {
		return nil, errors.New("user not authenticated")
	}

	return DefaultBackend.(*ModelBackend).GetUser(userID.(uint))
}

func IsAuthenticated(c *gin.Context) bool {
	_, exists := c.Get("user_id")
	return exists
}

func createSession(c *gin.Context, user *User) (string, error) {
	sessionKey, err := generateSessionKey()
	if err != nil {
		return "", err
	}

	session := Session{
		SessionKey:  sessionKey,
		SessionData: "{}",
		ExpireDate:  time.Now().Add(time.Hour * 24 * 14),
		UserID:      user.ID,
	}

	if err := DefaultBackend.(*ModelBackend).DB.GetDB().Create(&session).Error; err != nil {
		return "", err
	}

	return sessionKey, nil
}

func generateSessionKey() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(b), nil
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func CreateUser(username, email, password string) (*User, error) {
	hashedPassword, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	user := User{
		Username:   username,
		Email:      email,
		Password:   hashedPassword,
		IsActive:   true,
		DateJoined: time.Now(),
	}

	if err := DefaultBackend.(*ModelBackend).DB.GetDB().Create(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func CreateSuperUser(username, email, password string) (*User, error) {
	user, err := CreateUser(username, email, password)
	if err != nil {
		return nil, err
	}

	user.IsStaff = true
	user.IsSuperuser = true

	if err := DefaultBackend.(*ModelBackend).DB.GetDB().Save(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

func AuthenticationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionKey, err := c.Cookie("sessionid")
		if err != nil {
			c.Next()
			return
		}

		var session Session
		if err := DefaultBackend.(*ModelBackend).DB.GetDB().Where("session_key = ?", sessionKey).First(&session).Error; err != nil {
			c.Next()
			return
		}

		if session.ExpireDate.Before(time.Now()) {
			DefaultBackend.(*ModelBackend).DB.GetDB().Delete(&session)
			c.Next()
			return
		}

		c.Set("user_id", session.UserID)

		c.Next()
	}
}

func LoginRequiredMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !IsAuthenticated(c) {
			c.Redirect(http.StatusFound, "/login/?next="+c.Request.URL.Path)
			c.Abort()
			return
		}

		c.Next()
	}
}

func PermissionRequiredMiddleware(model interface{}, permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !DefaultBackend.HasPermission(c, model, permission) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}

		c.Next()
	}
}

func LoginView(c *gin.Context) {
	if IsAuthenticated(c) {
		next := c.Query("next")
		if next == "" {
			next = "/"
		}
		c.Redirect(http.StatusFound, next)
		return
	}

	if c.Request.Method == http.MethodPost {
		username := c.PostForm("username")
		password := c.PostForm("password")

		user, err := DefaultBackend.Authenticate(username, password)
		if err != nil {
			c.HTML(http.StatusOK, "auth/login.html", gin.H{
				"error": "Invalid username or password",
			})
			return
		}

		if err := Login(c, user); err != nil {
			c.HTML(http.StatusOK, "auth/login.html", gin.H{
				"error": "Failed to log in",
			})
			return
		}

		next := c.Query("next")
		if next == "" {
			next = "/"
		}
		c.Redirect(http.StatusFound, next)
	} else {
		c.HTML(http.StatusOK, "auth/login.html", gin.H{})
	}
}

func LogoutView(c *gin.Context) {
	Logout(c)

	c.Redirect(http.StatusFound, "/")
}

func RegisterView(c *gin.Context) {
	if IsAuthenticated(c) {
		c.Redirect(http.StatusFound, "/")
		return
	}

	if c.Request.Method == http.MethodPost {
		username := c.PostForm("username")
		email := c.PostForm("email")
		password := c.PostForm("password")
		passwordConfirm := c.PostForm("password_confirm")

		if username == "" || email == "" || password == "" || passwordConfirm == "" {
			c.HTML(http.StatusOK, "auth/register.html", gin.H{
				"error": "All fields are required",
			})
			return
		}

		if password != passwordConfirm {
			c.HTML(http.StatusOK, "auth/register.html", gin.H{
				"error": "Passwords do not match",
			})
			return
		}

		var count int64
		if err := DefaultBackend.(*ModelBackend).DB.GetDB().Model(&User{}).Where("username = ?", username).Count(&count).Error; err != nil {
			c.HTML(http.StatusOK, "auth/register.html", gin.H{
				"error": "Failed to check username",
			})
			return
		}
		if count > 0 {
			c.HTML(http.StatusOK, "auth/register.html", gin.H{
				"error": "Username is already taken",
			})
			return
		}

		user, err := CreateUser(username, email, password)
		if err != nil {
			c.HTML(http.StatusOK, "auth/register.html", gin.H{
				"error": fmt.Sprintf("Failed to create user: %v", err),
			})
			return
		}

		if err := Login(c, user); err != nil {
			c.HTML(http.StatusOK, "auth/register.html", gin.H{
				"error": "Failed to log in",
			})
			return
		}

		c.Redirect(http.StatusFound, "/")
	} else {
		c.HTML(http.StatusOK, "auth/register.html", gin.H{})
	}
}

func PasswordChangeView(c *gin.Context) {
	if !IsAuthenticated(c) {
		c.Redirect(http.StatusFound, "/login/?next="+c.Request.URL.Path)
		return
	}

	user, err := GetCurrentUser(c)
	if err != nil {
		c.Redirect(http.StatusFound, "/login/?next="+c.Request.URL.Path)
		return
	}

	if c.Request.Method == http.MethodPost {
		oldPassword := c.PostForm("old_password")
		newPassword := c.PostForm("new_password")
		newPasswordConfirm := c.PostForm("new_password_confirm")

		if oldPassword == "" || newPassword == "" || newPasswordConfirm == "" {
			c.HTML(http.StatusOK, "auth/password_change.html", gin.H{
				"error": "All fields are required",
			})
			return
		}

		if !checkPassword(oldPassword, user.Password) {
			c.HTML(http.StatusOK, "auth/password_change.html", gin.H{
				"error": "Old password is incorrect",
			})
			return
		}

		if newPassword != newPasswordConfirm {
			c.HTML(http.StatusOK, "auth/password_change.html", gin.H{
				"error": "New passwords do not match",
			})
			return
		}

		hashedPassword, err := hashPassword(newPassword)
		if err != nil {
			c.HTML(http.StatusOK, "auth/password_change.html", gin.H{
				"error": "Failed to hash password",
			})
			return
		}

		user.Password = hashedPassword
		if err := DefaultBackend.(*ModelBackend).DB.GetDB().Save(user).Error; err != nil {
			c.HTML(http.StatusOK, "auth/password_change.html", gin.H{
				"error": "Failed to update password",
			})
			return
		}

		c.Redirect(http.StatusFound, "/password/change/done/")
	} else {
		c.HTML(http.StatusOK, "auth/password_change.html", gin.H{})
	}
}

func PasswordChangeDoneView(c *gin.Context) {
	if !IsAuthenticated(c) {
		c.Redirect(http.StatusFound, "/login/?next="+c.Request.URL.Path)
		return
	}

	c.HTML(http.StatusOK, "auth/password_change_done.html", gin.H{})
}

func PasswordResetView(c *gin.Context) {
	if c.Request.Method == http.MethodPost {
		email := c.PostForm("email")

		if email == "" {
			c.HTML(http.StatusOK, "auth/password_reset.html", gin.H{
				"error": "Email is required",
			})
			return
		}


		c.Redirect(http.StatusFound, "/password/reset/done/")
	} else {
		c.HTML(http.StatusOK, "auth/password_reset.html", gin.H{})
	}
}

func PasswordResetDoneView(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/password_reset_done.html", gin.H{})
}

func PasswordResetConfirmView(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/password_reset_confirm.html", gin.H{})
}

func PasswordResetCompleteView(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/password_reset_complete.html", gin.H{})
}
