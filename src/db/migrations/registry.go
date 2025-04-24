package migrations

import (
	"fmt"
	"sort"
	"sync"
)

type MigrationRegistry struct {
	migrations map[string]*MigrationFunc
	mutex      sync.RWMutex
}

func NewMigrationRegistry() *MigrationRegistry {
	return &MigrationRegistry{
		migrations: make(map[string]*MigrationFunc),
		mutex:      sync.RWMutex{},
	}
}

func (r *MigrationRegistry) Register(migration *MigrationFunc) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, ok := r.migrations[migration.Name]; ok {
		panic(fmt.Sprintf("migration %s already registered", migration.Name))
	}

	r.migrations[migration.Name] = migration
}

func (r *MigrationRegistry) Get(name string) (*MigrationFunc, bool) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	migration, ok := r.migrations[name]
	return migration, ok
}

func (r *MigrationRegistry) GetAll() []*MigrationFunc {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	migrations := make([]*MigrationFunc, 0, len(r.migrations))
	for _, migration := range r.migrations {
		migrations = append(migrations, migration)
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Name < migrations[j].Name
	})

	return migrations
}

func (r *MigrationRegistry) Count() int {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return len(r.migrations)
}

func (r *MigrationRegistry) Clear() {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.migrations = make(map[string]*MigrationFunc)
}

var DefaultRegistry = NewMigrationRegistry()

func Register(migration *MigrationFunc) {
	DefaultRegistry.Register(migration)
}

func GetMigration(name string) (*MigrationFunc, bool) {
	return DefaultRegistry.Get(name)
}

func GetAllMigrations() []*MigrationFunc {
	return DefaultRegistry.GetAll()
}

func CountMigrations() int {
	return DefaultRegistry.Count()
}

func ClearMigrations() {
	DefaultRegistry.Clear()
}
