package migrations

import (
	"errors"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
)

type Migration struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Name      string    `gorm:"unique;index" json:"name"`
	Applied   bool      `json:"applied"`
	AppliedAt time.Time `json:"applied_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MigrationFunc struct {
	Name string
	Up   func(*gorm.DB) error
	Down func(*gorm.DB) error
}

type Migrator struct {
	DB         *gorm.DB
	Migrations []*MigrationFunc
	Logger     *log.Logger
}

func NewMigrator(db *gorm.DB) *Migrator {
	return &Migrator{
		DB:         db,
		Migrations: []*MigrationFunc{},
		Logger:     log.New(log.Writer(), "[Migrator] ", log.LstdFlags),
	}
}

func (m *Migrator) AddMigration(name string, up, down func(*gorm.DB) error) {
	m.Migrations = append(m.Migrations, &MigrationFunc{
		Name: name,
		Up:   up,
		Down: down,
	})
}

func (m *Migrator) Initialize() error {
	if !m.DB.Migrator().HasTable(&Migration{}) {
		if err := m.DB.Migrator().CreateTable(&Migration{}); err != nil {
			return fmt.Errorf("failed to create migrations table: %v", err)
		}
	}

	return nil
}

func (m *Migrator) Migrate() error {
	if err := m.Initialize(); err != nil {
		return err
	}

	for _, migration := range m.Migrations {
		var count int64
		if err := m.DB.Model(&Migration{}).Where("name = ?", migration.Name).Count(&count).Error; err != nil {
			return fmt.Errorf("failed to check migration status: %v", err)
		}

		if count > 0 {
			var migrationRecord Migration
			if err := m.DB.Where("name = ?", migration.Name).First(&migrationRecord).Error; err != nil {
				return fmt.Errorf("failed to get migration record: %v", err)
			}

			if migrationRecord.Applied {
				m.Logger.Printf("Migration %s already applied, skipping", migration.Name)
				continue
			}
		}

		m.Logger.Printf("Applying migration: %s", migration.Name)

		tx := m.DB.Begin()
		if tx.Error != nil {
			return fmt.Errorf("failed to begin transaction: %v", tx.Error)
		}

		if err := migration.Up(tx); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to apply migration %s: %v", migration.Name, err)
		}

		migrationRecord := Migration{
			Name:      migration.Name,
			Applied:   true,
			AppliedAt: time.Now(),
		}

		if err := tx.Create(&migrationRecord).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to create migration record: %v", err)
		}

		if err := tx.Commit().Error; err != nil {
			return fmt.Errorf("failed to commit transaction: %v", err)
		}

		m.Logger.Printf("Migration applied: %s", migration.Name)
	}

	return nil
}

func (m *Migrator) Rollback() error {
	if err := m.Initialize(); err != nil {
		return err
	}

	var lastMigration Migration
	if err := m.DB.Order("applied_at desc").First(&lastMigration).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.Logger.Println("No migrations to rollback")
			return nil
		}
		return fmt.Errorf("failed to get last migration: %v", err)
	}

	var migration *MigrationFunc
	for _, m := range m.Migrations {
		if m.Name == lastMigration.Name {
			migration = m
			break
		}
	}

	if migration == nil {
		return fmt.Errorf("migration %s not found", lastMigration.Name)
	}

	m.Logger.Printf("Rolling back migration: %s", migration.Name)

	tx := m.DB.Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %v", tx.Error)
	}

	if err := migration.Down(tx); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to rollback migration %s: %v", migration.Name, err)
	}

	if err := tx.Delete(&lastMigration).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete migration record: %v", err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	m.Logger.Printf("Migration rolled back: %s", migration.Name)

	return nil
}

func (m *Migrator) RollbackTo(name string) error {
	if err := m.Initialize(); err != nil {
		return err
	}

	var migrations []Migration
	if err := m.DB.Order("applied_at desc").Find(&migrations).Error; err != nil {
		return fmt.Errorf("failed to get migrations: %v", err)
	}

	found := false
	for _, migration := range migrations {
		if migration.Name == name {
			found = true
			break
		}

		if err := m.Rollback(); err != nil {
			return err
		}
	}

	if !found {
		return fmt.Errorf("migration %s not found", name)
	}

	return nil
}

func (m *Migrator) Reset() error {
	if err := m.Initialize(); err != nil {
		return err
	}

	for {
		var count int64
		if err := m.DB.Model(&Migration{}).Count(&count).Error; err != nil {
			return fmt.Errorf("failed to count migrations: %v", err)
		}

		if count == 0 {
			break
		}

		if err := m.Rollback(); err != nil {
			return err
		}
	}

	return nil
}

func (m *Migrator) Status() ([]Migration, error) {
	if err := m.Initialize(); err != nil {
		return nil, err
	}

	var migrations []Migration
	if err := m.DB.Order("applied_at asc").Find(&migrations).Error; err != nil {
		return nil, fmt.Errorf("failed to get migrations: %v", err)
	}

	return migrations, nil
}

func (m *Migrator) PrintStatus() error {
	migrations, err := m.Status()
	if err != nil {
		return err
	}

	if len(migrations) == 0 {
		m.Logger.Println("No migrations found")
		return nil
	}

	m.Logger.Println("Migration status:")
	for _, migration := range migrations {
		status := "Pending"
		if migration.Applied {
			status = fmt.Sprintf("Applied at %s", migration.AppliedAt.Format(time.RFC3339))
		}
		m.Logger.Printf("  %s: %s", migration.Name, status)
	}

	return nil
}
