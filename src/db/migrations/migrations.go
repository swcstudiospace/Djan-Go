package migrations

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spectrumwebco/django-go/src/core/settings"
	"github.com/spectrumwebco/django-go/src/db"
)

type Migration struct {
	ID string

	Name string

	App string

	Dependencies []string

	Operations []Operation

	Applied bool

	AppliedAt time.Time
}

type Operation interface {
	Apply(db.Database) error

	Reverse(db.Database) error

	Describe() string
}

type CreateModel struct {
	Name string

	Fields map[string]Field

	Options map[string]interface{}
}

func (o *CreateModel) Apply(db db.Database) error {
	return nil
}

func (o *CreateModel) Reverse(db db.Database) error {
	return nil
}

func (o *CreateModel) Describe() string {
	return fmt.Sprintf("Create model %s", o.Name)
}

type DeleteModel struct {
	Name string
}

func (o *DeleteModel) Apply(db db.Database) error {
	return nil
}

func (o *DeleteModel) Reverse(db db.Database) error {
	return nil
}

func (o *DeleteModel) Describe() string {
	return fmt.Sprintf("Delete model %s", o.Name)
}

type RenameModel struct {
	OldName string

	NewName string
}

func (o *RenameModel) Apply(db db.Database) error {
	return nil
}

func (o *RenameModel) Reverse(db db.Database) error {
	return nil
}

func (o *RenameModel) Describe() string {
	return fmt.Sprintf("Rename model %s to %s", o.OldName, o.NewName)
}

type AlterModelTable struct {
	Name string

	Table string
}

func (o *AlterModelTable) Apply(db db.Database) error {
	return nil
}

func (o *AlterModelTable) Reverse(db db.Database) error {
	return nil
}

func (o *AlterModelTable) Describe() string {
	return fmt.Sprintf("Alter model %s table to %s", o.Name, o.Table)
}

type AlterModelOptions struct {
	Name string

	Options map[string]interface{}
}

func (o *AlterModelOptions) Apply(db db.Database) error {
	return nil
}

func (o *AlterModelOptions) Reverse(db db.Database) error {
	return nil
}

func (o *AlterModelOptions) Describe() string {
	return fmt.Sprintf("Alter model %s options", o.Name)
}

type AddField struct {
	Model string

	Name string

	Field Field
}

func (o *AddField) Apply(db db.Database) error {
	return nil
}

func (o *AddField) Reverse(db db.Database) error {
	return nil
}

func (o *AddField) Describe() string {
	return fmt.Sprintf("Add field %s to %s", o.Name, o.Model)
}

type RemoveField struct {
	Model string

	Name string
}

func (o *RemoveField) Apply(db db.Database) error {
	return nil
}

func (o *RemoveField) Reverse(db db.Database) error {
	return nil
}

func (o *RemoveField) Describe() string {
	return fmt.Sprintf("Remove field %s from %s", o.Name, o.Model)
}

type AlterField struct {
	Model string

	Name string

	Field Field
}

func (o *AlterField) Apply(db db.Database) error {
	return nil
}

func (o *AlterField) Reverse(db db.Database) error {
	return nil
}

func (o *AlterField) Describe() string {
	return fmt.Sprintf("Alter field %s on %s", o.Name, o.Model)
}

type RenameField struct {
	Model string

	OldName string

	NewName string
}

func (o *RenameField) Apply(db db.Database) error {
	return nil
}

func (o *RenameField) Reverse(db db.Database) error {
	return nil
}

func (o *RenameField) Describe() string {
	return fmt.Sprintf("Rename field %s on %s to %s", o.OldName, o.Model, o.NewName)
}

type AddIndex struct {
	Model string

	Name string

	Fields []string

	Unique bool
}

func (o *AddIndex) Apply(db db.Database) error {
	return nil
}

func (o *AddIndex) Reverse(db db.Database) error {
	return nil
}

func (o *AddIndex) Describe() string {
	return fmt.Sprintf("Add index %s on %s", o.Name, o.Model)
}

type RemoveIndex struct {
	Model string

	Name string
}

func (o *RemoveIndex) Apply(db db.Database) error {
	return nil
}

func (o *RemoveIndex) Reverse(db db.Database) error {
	return nil
}

func (o *RemoveIndex) Describe() string {
	return fmt.Sprintf("Remove index %s from %s", o.Name, o.Model)
}

type AddConstraint struct {
	Model string

	Name string

	Constraint Constraint
}

func (o *AddConstraint) Apply(db db.Database) error {
	return nil
}

func (o *AddConstraint) Reverse(db db.Database) error {
	return nil
}

func (o *AddConstraint) Describe() string {
	return fmt.Sprintf("Add constraint %s to %s", o.Name, o.Model)
}

type RemoveConstraint struct {
	Model string

	Name string
}

func (o *RemoveConstraint) Apply(db db.Database) error {
	return nil
}

func (o *RemoveConstraint) Reverse(db db.Database) error {
	return nil
}

func (o *RemoveConstraint) Describe() string {
	return fmt.Sprintf("Remove constraint %s from %s", o.Name, o.Model)
}

type RunSQL struct {
	SQL string

	Reverse string
}

func (o *RunSQL) Apply(db db.Database) error {
	return nil
}

func (o *RunSQL) Reverse(db db.Database) error {
	return nil
}

func (o *RunSQL) Describe() string {
	return "Run SQL"
}

type RunPython struct {
	Code string

	Reverse string
}

func (o *RunPython) Apply(db db.Database) error {
	return nil
}

func (o *RunPython) Reverse(db db.Database) error {
	return nil
}

func (o *RunPython) Describe() string {
	return "Run Python code"
}

type SeparateDatabaseAndState struct {
	Database []Operation

	State []Operation
}

func (o *SeparateDatabaseAndState) Apply(db db.Database) error {
	for _, op := range o.Database {
		if err := op.Apply(db); err != nil {
			return err
		}
	}

	for _, op := range o.State {
		if err := op.Apply(db); err != nil {
			return err
		}
	}

	return nil
}

func (o *SeparateDatabaseAndState) Reverse(db db.Database) error {
	for i := len(o.State) - 1; i >= 0; i-- {
		if err := o.State[i].Reverse(db); err != nil {
			return err
		}
	}

	for i := len(o.Database) - 1; i >= 0; i-- {
		if err := o.Database[i].Reverse(db); err != nil {
			return err
		}
	}

	return nil
}

func (o *SeparateDatabaseAndState) Describe() string {
	return "Separate database and state operations"
}

type Field interface {
	GetType() string

	GetOptions() map[string]interface{}
}

type BaseField struct {
	Type string

	Options map[string]interface{}
}

func (f *BaseField) GetType() string {
	return f.Type
}

func (f *BaseField) GetOptions() map[string]interface{} {
	return f.Options
}

type Constraint interface {
	GetType() string

	GetOptions() map[string]interface{}
}

type BaseConstraint struct {
	Type string

	Options map[string]interface{}
}

func (c *BaseConstraint) GetType() string {
	return c.Type
}

func (c *BaseConstraint) GetOptions() map[string]interface{} {
	return c.Options
}

type Migrator struct {
	Config settings.Config

	DB db.Database

	Migrations map[string]*Migration

	Apps map[string][]*Migration
}

func NewMigrator(config settings.Config, db db.Database) *Migrator {
	return &Migrator{
		Config:     config,
		DB:         db,
		Migrations: make(map[string]*Migration),
		Apps:       make(map[string][]*Migration),
	}
}

func (m *Migrator) LoadMigrations() error {
	apps := m.Config.GetInstalledApps()

	for _, app := range apps {
		appName := filepath.Base(app)

		migrationsDir := filepath.Join(app, "migrations")

		if _, err := os.Stat(migrationsDir); os.IsNotExist(err) {
			continue
		}

		files, err := ioutil.ReadDir(migrationsDir)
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

			if file.Name() == "__init__.go" {
				continue
			}

			migrationID := strings.TrimSuffix(file.Name(), ".go")

			if !isValidMigrationID(migrationID) {
				continue
			}

			migration, err := m.LoadMigration(app, appName, migrationID)
			if err != nil {
				return fmt.Errorf("failed to load migration: %v", err)
			}

			m.Migrations[migration.ID] = migration
			m.Apps[appName] = append(m.Apps[appName], migration)
		}

		sort.Slice(m.Apps[appName], func(i, j int) bool {
			return m.Apps[appName][i].ID < m.Apps[appName][j].ID
		})
	}

	if err := m.LoadAppliedMigrations(); err != nil {
		return fmt.Errorf("failed to load applied migrations: %v", err)
	}

	return nil
}

func (m *Migrator) LoadMigration(app, appName, migrationID string) (*Migration, error) {
	return &Migration{
		ID:           migrationID,
		Name:         migrationID,
		App:          appName,
		Dependencies: []string{},
		Operations:   []Operation{},
	}, nil
}

func (m *Migrator) LoadAppliedMigrations() error {
	return nil
}

func (m *Migrator) Migrate(app string, target string) error {
	migrations, ok := m.Apps[app]
	if !ok {
		return fmt.Errorf("app not found: %s", app)
	}

	var targetMigration *Migration
	if target != "" {
		var ok bool
		targetMigration, ok = m.Migrations[target]
		if !ok {
			return fmt.Errorf("migration not found: %s", target)
		}
	} else {
		targetMigration = migrations[len(migrations)-1]
	}

	var unappliedMigrations []*Migration
	for _, migration := range migrations {
		if !migration.Applied && migration.ID <= targetMigration.ID {
			unappliedMigrations = append(unappliedMigrations, migration)
		}
	}

	for _, migration := range unappliedMigrations {
		if err := m.ApplyMigration(migration); err != nil {
			return fmt.Errorf("failed to apply migration: %v", err)
		}
	}

	return nil
}

func (m *Migrator) Rollback(app string, target string) error {
	migrations, ok := m.Apps[app]
	if !ok {
		return fmt.Errorf("app not found: %s", app)
	}

	var targetMigration *Migration
	if target != "" {
		var ok bool
		targetMigration, ok = m.Migrations[target]
		if !ok {
			return fmt.Errorf("migration not found: %s", target)
		}
	} else {
		for i := len(migrations) - 1; i >= 0; i-- {
			if migrations[i].Applied {
				if i > 0 {
					targetMigration = migrations[i-1]
				} else {
					targetMigration = nil
				}
				break
			}
		}
	}

	var appliedMigrations []*Migration
	for i := len(migrations) - 1; i >= 0; i-- {
		migration := migrations[i]
		if migration.Applied && (targetMigration == nil || migration.ID > targetMigration.ID) {
			appliedMigrations = append(appliedMigrations, migration)
		}
	}

	for _, migration := range appliedMigrations {
		if err := m.ReverseMigration(migration); err != nil {
			return fmt.Errorf("failed to reverse migration: %v", err)
		}
	}

	return nil
}

func (m *Migrator) ApplyMigration(migration *Migration) error {
	for _, operation := range migration.Operations {
		if err := operation.Apply(m.DB); err != nil {
			return fmt.Errorf("failed to apply operation: %v", err)
		}
	}

	migration.Applied = true
	migration.AppliedAt = time.Now()

	if err := m.SaveMigration(migration); err != nil {
		return fmt.Errorf("failed to save migration: %v", err)
	}

	return nil
}

func (m *Migrator) ReverseMigration(migration *Migration) error {
	for i := len(migration.Operations) - 1; i >= 0; i-- {
		operation := migration.Operations[i]
		if err := operation.Reverse(m.DB); err != nil {
			return fmt.Errorf("failed to reverse operation: %v", err)
		}
	}

	migration.Applied = false
	migration.AppliedAt = time.Time{}

	if err := m.SaveMigration(migration); err != nil {
		return fmt.Errorf("failed to save migration: %v", err)
	}

	return nil
}

func (m *Migrator) SaveMigration(migration *Migration) error {
	return nil
}

func (m *Migrator) CreateMigration(app, name string, operations []Operation) (*Migration, error) {
	migrations, ok := m.Apps[app]
	if !ok {
		return nil, fmt.Errorf("app not found: %s", app)
	}

	var nextID string
	if len(migrations) > 0 {
		lastID := migrations[len(migrations)-1].ID
		parts := strings.Split(lastID, "_")
		if len(parts) > 0 {
			number, err := strconv.Atoi(parts[0])
			if err == nil {
				nextID = fmt.Sprintf("%04d_%s", number+1, name)
			}
		}
	}
	if nextID == "" {
		nextID = fmt.Sprintf("0001_%s", name)
	}

	migration := &Migration{
		ID:           nextID,
		Name:         name,
		App:          app,
		Dependencies: []string{},
		Operations:   operations,
	}

	m.Migrations[migration.ID] = migration
	m.Apps[app] = append(m.Apps[app], migration)

	if err := m.SaveMigrationFile(migration); err != nil {
		return nil, fmt.Errorf("failed to save migration file: %v", err)
	}

	return migration, nil
}

func (m *Migrator) SaveMigrationFile(migration *Migration) error {
	return nil
}

func isValidMigrationID(id string) bool {
	if len(id) < 1 || id[0] < '0' || id[0] > '9' {
		return false
	}

	if !strings.Contains(id, "_") {
		return false
	}

	return true
}
