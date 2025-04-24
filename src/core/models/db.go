package models

import (
	"fmt"

	"github.com/spectrumwebco/django-go/src/core/settings"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func InitDBFromConfig(config settings.Database) (*GormDatabase, error) {
	var db *gorm.DB
	var err error

	switch config.Engine {
	case "sqlite":
		db, err = gorm.Open(sqlite.Open(config.Name), &gorm.Config{})
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			config.User, config.Password, config.Host, config.Port, config.Name)
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	case "postgres":
		dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			config.Host, config.Port, config.User, config.Password, config.Name)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	default:
		return nil, fmt.Errorf("unsupported database engine: %s", config.Engine)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return &GormDatabase{db: db}, nil
}

type Manager struct {
	db    Database
	model interface{}
}

func NewManager(db Database, model interface{}) *Manager {
	return &Manager{
		db:    db,
		model: model,
	}
}

func (m *Manager) All() *QuerySet {
	return NewQuerySet(m.db, m.model)
}

func (m *Manager) Filter(query interface{}, args ...interface{}) *QuerySet {
	return NewQuerySet(m.db, m.model).Filter(query, args...)
}

func (m *Manager) Exclude(query interface{}, args ...interface{}) *QuerySet {
	return NewQuerySet(m.db, m.model).Exclude(query, args...)
}

func (m *Manager) Get(query interface{}, args ...interface{}) (interface{}, error) {
	dest := m.model
	err := m.db.Where(query, args...).First(dest).Error
	return dest, err
}

func (m *Manager) Create(value interface{}) error {
	return m.db.Create(value).Error
}

func (m *Manager) Update(value interface{}) error {
	return m.db.Save(value).Error
}

func (m *Manager) Delete(value interface{}) error {
	return m.db.Delete(value).Error
}

func (m *Manager) Count() (int64, error) {
	var count int64
	err := m.db.Model(m.model).Count(&count).Error
	return count, err
}
