package db

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/spectrumwebco/django-go/src/core/settings"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ConnectionManager struct {
	connections map[string]*gorm.DB
	configs     map[string]*settings.DatabaseConfig
	mutex       sync.RWMutex
}

func NewConnectionManager() *ConnectionManager {
	return &ConnectionManager{
		connections: make(map[string]*gorm.DB),
		configs:     make(map[string]*settings.DatabaseConfig),
	}
}

var defaultConnectionManager = NewConnectionManager()

func GetConnectionManager() *ConnectionManager {
	return defaultConnectionManager
}

func (cm *ConnectionManager) RegisterDatabase(name string, config *settings.DatabaseConfig) {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()
	cm.configs[name] = config
}

func (cm *ConnectionManager) GetConnection(name string) (*gorm.DB, error) {
	cm.mutex.RLock()
	db, ok := cm.connections[name]
	cm.mutex.RUnlock()
	if ok {
		return db, nil
	}

	cm.mutex.Lock()
	defer cm.mutex.Unlock()

	db, ok = cm.connections[name]
	if ok {
		return db, nil
	}

	config, ok := cm.configs[name]
	if !ok {
		return nil, fmt.Errorf("database configuration not found: %s", name)
	}

	var err error
	db, err = cm.createConnection(config)
	if err != nil {
		return nil, err
	}

	cm.connections[name] = db
	return db, nil
}

func (cm *ConnectionManager) createConnection(config *settings.DatabaseConfig) (*gorm.DB, error) {
	logLevel := logger.Silent
	if config.LogLevel == "info" {
		logLevel = logger.Info
	} else if config.LogLevel == "warn" {
		logLevel = logger.Warn
	} else if config.LogLevel == "error" {
		logLevel = logger.Error
	}

	gormConfig := &gorm.Config{
		Logger: logger.New(
			log.New(config.LogOutput, "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold:             time.Duration(config.SlowThreshold) * time.Millisecond,
				LogLevel:                  logLevel,
				IgnoreRecordNotFoundError: config.IgnoreRecordNotFoundError,
				Colorful:                  config.ColorfulLog,
			},
		),
		PrepareStmt:            config.PrepareStmt,
		DisableAutomaticPing:   config.DisableAutomaticPing,
		DisableForeignKeyConstraintWhenMigrating: config.DisableForeignKeyConstraintWhenMigrating,
	}

	var db *gorm.DB
	var err error

	switch config.Engine {
	case "postgres", "postgresql":
		dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
			config.Host, config.Port, config.User, config.Password, config.Name, config.SSLMode, config.TimeZone)
		db, err = gorm.Open(postgres.Open(dsn), gormConfig)
	case "mysql", "mariadb":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=%s",
			config.User, config.Password, config.Host, config.Port, config.Name, config.Charset, config.TimeZone)
		db, err = gorm.Open(mysql.Open(dsn), gormConfig)
	case "sqlite", "sqlite3":
		db, err = gorm.Open(sqlite.Open(config.Name), gormConfig)
	default:
		return nil, fmt.Errorf("unsupported database engine: %s", config.Engine)
	}

	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(config.ConnMaxLifetime) * time.Second)
	sqlDB.SetConnMaxIdleTime(time.Duration(config.ConnMaxIdleTime) * time.Second)

	return db, nil
}

func (cm *ConnectionManager) CloseConnection(name string) error {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()

	db, ok := cm.connections[name]
	if !ok {
		return nil
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	err = sqlDB.Close()
	if err != nil {
		return err
	}

	delete(cm.connections, name)
	return nil
}

func (cm *ConnectionManager) CloseAllConnections() error {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()

	var lastErr error
	for name, db := range cm.connections {
		sqlDB, err := db.DB()
		if err != nil {
			lastErr = err
			continue
		}

		err = sqlDB.Close()
		if err != nil {
			lastErr = err
		}

		delete(cm.connections, name)
	}

	return lastErr
}

func RegisterDatabase(name string, config *settings.DatabaseConfig) {
	defaultConnectionManager.RegisterDatabase(name, config)
}

func GetConnection(name string) (*gorm.DB, error) {
	return defaultConnectionManager.GetConnection(name)
}

func CloseConnection(name string) error {
	return defaultConnectionManager.CloseConnection(name)
}

func CloseAllConnections() error {
	return defaultConnectionManager.CloseAllConnections()
}

func DefaultConnection() (*gorm.DB, error) {
	return GetConnection("default")
}
