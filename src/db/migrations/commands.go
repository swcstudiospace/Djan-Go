package migrations

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"gorm.io/gorm"
)

type CommandHandler struct {
	DB            *gorm.DB
	Migrator      *Migrator
	MigrationsDir string
}

func NewCommandHandler(db *gorm.DB, migrator *Migrator, migrationsDir string) *CommandHandler {
	return &CommandHandler{
		DB:            db,
		Migrator:      migrator,
		MigrationsDir: migrationsDir,
	}
}

func (h *CommandHandler) MakeMigrations(name string) error {
	if name == "" {
		return fmt.Errorf("migration name is required")
	}

	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("%s_%s.go", timestamp, strings.ToLower(name))
	path := filepath.Join(h.MigrationsDir, filename)

	if err := os.MkdirAll(h.MigrationsDir, 0755); err != nil {
		return fmt.Errorf("failed to create migrations directory: %v", err)
	}

	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("migration file already exists: %s", path)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create migration file: %v", err)
	}
	defer file.Close()

	tmpl, err := template.New("migration").Parse(migrationTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse migration template: %v", err)
	}

	packageName := filepath.Base(h.MigrationsDir)
	if packageName == "" {
		packageName = "migrations"
	}

	data := struct {
		PackageName string
		Name        string
		Timestamp   string
	}{
		PackageName: packageName,
		Name:        name,
		Timestamp:   timestamp,
	}

	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("failed to write migration file: %v", err)
	}

	fmt.Printf("Created migration file: %s\n", path)

	return nil
}

func (h *CommandHandler) Migrate() error {
	return h.Migrator.Migrate()
}

func (h *CommandHandler) Rollback() error {
	return h.Migrator.Rollback()
}

func (h *CommandHandler) RollbackTo(name string) error {
	return h.Migrator.RollbackTo(name)
}

func (h *CommandHandler) Reset() error {
	return h.Migrator.Reset()
}

func (h *CommandHandler) Status() error {
	return h.Migrator.PrintStatus()
}

func (h *CommandHandler) LoadMigrations() error {
	if err := os.MkdirAll(h.MigrationsDir, 0755); err != nil {
		return fmt.Errorf("failed to create migrations directory: %v", err)
	}

	files, err := os.ReadDir(h.MigrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %v", err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		if !strings.HasSuffix(file.Name(), ".go") {
			continue
		}

		parts := strings.SplitN(file.Name(), "_", 2)
		if len(parts) != 2 {
			continue
		}

		timestamp := parts[0]
		name := strings.TrimSuffix(parts[1], ".go")

		h.Migrator.AddMigration(fmt.Sprintf("%s_%s", timestamp, name), nil, nil)
	}

	return nil
}

const migrationTemplate = `package {{.PackageName}}

import (
	"gorm.io/gorm"
)

func Migration{{.Name}}{{.Timestamp}}() *MigrationFunc {
	return &MigrationFunc{
		Name: "{{.Timestamp}}_{{.Name}}",
		Up: func(db *gorm.DB) error {
			return nil
		},
		Down: func(db *gorm.DB) error {
			return nil
		},
	}
}

func init() {
	RegisterMigration(Migration{{.Name}}{{.Timestamp}}())
}
`

var RegisterMigration = func(migration *MigrationFunc) {
}

func SetupMigrationRegistry(migrator *Migrator) {
	RegisterMigration = func(migration *MigrationFunc) {
		migrator.AddMigration(migration.Name, migration.Up, migration.Down)
	}
}
