package auth

import (
	"errors"
	"time"

	"github.com/spectrumwebco/django-go/src/core/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	models.Model
	Username        string    `json:"username" gorm:"unique;index;not null"`
	Email           string    `json:"email" gorm:"unique;index"`
	Password        string    `json:"-" gorm:"not null"`
	FirstName       string    `json:"first_name"`
	LastName        string    `json:"last_name"`
	IsActive        bool      `json:"is_active" gorm:"default:true"`
	IsStaff         bool      `json:"is_staff" gorm:"default:false"`
	IsSuperuser     bool      `json:"is_superuser" gorm:"default:false"`
	LastLogin       time.Time `json:"last_login"`
	DateJoined      time.Time `json:"date_joined" gorm:"autoCreateTime"`
	Groups          []Group   `json:"groups" gorm:"many2many:user_groups"`
	UserPermissions []Permission `json:"user_permissions" gorm:"many2many:user_permissions"`
}

func (User) TableName() string {
	return "auth_user"
}

func (u *User) BeforeSave(tx *gorm.DB) error {
	if u.Password != "" && len(u.Password) < 60 {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hashedPassword)
	}
	return nil
}

func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}

func (u *User) SetPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

type Group struct {
	models.Model
	Name        string       `json:"name" gorm:"unique;index;not null"`
	Permissions []Permission `json:"permissions" gorm:"many2many:group_permissions"`
}

func (Group) TableName() string {
	return "auth_group"
}

type Permission struct {
	models.Model
	Name         string `json:"name" gorm:"not null"`
	ContentType  string `json:"content_type" gorm:"not null"`
	CodeName     string `json:"codename" gorm:"not null"`
}

func (Permission) TableName() string {
	return "auth_permission"
}

type UserManager struct {
	db *gorm.DB
}

func NewUserManager(db *gorm.DB) *UserManager {
	return &UserManager{db: db}
}

func (m *UserManager) CreateUser(username, email, password string) (*User, error) {
	if username == "" {
		return nil, errors.New("username cannot be empty")
	}

	if password == "" {
		return nil, errors.New("password cannot be empty")
	}

	user := &User{
		Username:   username,
		Email:      email,
		Password:   password,
		IsActive:   true,
		DateJoined: time.Now(),
	}

	if err := m.db.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

func (m *UserManager) CreateSuperuser(username, email, password string) (*User, error) {
	user, err := m.CreateUser(username, email, password)
	if err != nil {
		return nil, err
	}

	user.IsStaff = true
	user.IsSuperuser = true

	if err := m.db.Save(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

func (m *UserManager) GetUserByUsername(username string) (*User, error) {
	var user User
	if err := m.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (m *UserManager) GetUserByEmail(email string) (*User, error) {
	var user User
	if err := m.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (m *UserManager) Authenticate(usernameOrEmail, password string) (*User, error) {
	var user User
	if err := m.db.Where("username = ? OR email = ?", usernameOrEmail, usernameOrEmail).First(&user).Error; err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, errors.New("user is not active")
	}

	if !user.CheckPassword(password) {
		return nil, errors.New("incorrect password")
	}

	user.LastLogin = time.Now()
	if err := m.db.Save(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func AddUserToGroup(db *gorm.DB, user User, group Group) error {
	return db.Model(&user).Association("Groups").Append(&group)
}

func RemoveUserFromGroup(db *gorm.DB, user User, group Group) error {
	return db.Model(&user).Association("Groups").Delete(&group)
}

func AddPermissionToUser(db *gorm.DB, user User, permission Permission) error {
	return db.Model(&user).Association("UserPermissions").Append(&permission)
}

func RemovePermissionFromUser(db *gorm.DB, user User, permission Permission) error {
	return db.Model(&user).Association("UserPermissions").Delete(&permission)
}

func AddPermissionToGroup(db *gorm.DB, group Group, permission Permission) error {
	return db.Model(&group).Association("Permissions").Append(&permission)
}

func RemovePermissionFromGroup(db *gorm.DB, group Group, permission Permission) error {
	return db.Model(&group).Association("Permissions").Delete(&permission)
}

func UserHasPermission(db *gorm.DB, user User, codeName string) (bool, error) {
	var count int64
	if err := db.Model(&Permission{}).
		Joins("JOIN user_permissions ON user_permissions.permission_id = auth_permission.id").
		Where("user_permissions.user_id = ? AND auth_permission.codename = ?", user.ID, codeName).
		Count(&count).Error; err != nil {
		return false, err
	}

	if count > 0 {
		return true, nil
	}

	if err := db.Model(&Permission{}).
		Joins("JOIN group_permissions ON group_permissions.permission_id = auth_permission.id").
		Joins("JOIN user_groups ON user_groups.group_id = group_permissions.group_id").
		Where("user_groups.user_id = ? AND auth_permission.codename = ?", user.ID, codeName).
		Count(&count).Error; err != nil {
		return false, err
	}

	return count > 0, nil
}

func UserInGroup(db *gorm.DB, user User, groupName string) (bool, error) {
	var count int64
	if err := db.Model(&Group{}).
		Joins("JOIN user_groups ON user_groups.group_id = auth_group.id").
		Where("user_groups.user_id = ? AND auth_group.name = ?", user.ID, groupName).
		Count(&count).Error; err != nil {
		return false, err
	}

	return count > 0, nil
}
