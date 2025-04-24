package db

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type QuerySet struct {
	db        *gorm.DB
	model     interface{}
	tableName string
	fields    []string
	exclude   map[string]interface{}
	filter    map[string]interface{}
	orderBy   []string
	limit     int
	offset    int
	distinct  bool
	forUpdate bool
	joins     []string
	preloads  []string
	ctx       context.Context
}

func NewQuerySet(db *gorm.DB, model interface{}) *QuerySet {
	return &QuerySet{
		db:        db,
		model:     model,
		tableName: db.Statement.Table,
		fields:    []string{},
		exclude:   make(map[string]interface{}),
		filter:    make(map[string]interface{}),
		orderBy:   []string{},
		limit:     -1,
		offset:    -1,
		distinct:  false,
		forUpdate: false,
		joins:     []string{},
		preloads:  []string{},
		ctx:       context.Background(),
	}
}

func (q *QuerySet) WithContext(ctx context.Context) *QuerySet {
	q.ctx = ctx
	return q
}

func (q *QuerySet) Clone() *QuerySet {
	clone := &QuerySet{
		db:        q.db,
		model:     q.model,
		tableName: q.tableName,
		fields:    make([]string, len(q.fields)),
		exclude:   make(map[string]interface{}),
		filter:    make(map[string]interface{}),
		orderBy:   make([]string, len(q.orderBy)),
		limit:     q.limit,
		offset:    q.offset,
		distinct:  q.distinct,
		forUpdate: q.forUpdate,
		joins:     make([]string, len(q.joins)),
		preloads:  make([]string, len(q.preloads)),
		ctx:       q.ctx,
	}

	copy(clone.fields, q.fields)
	copy(clone.orderBy, q.orderBy)
	copy(clone.joins, q.joins)
	copy(clone.preloads, q.preloads)

	for k, v := range q.exclude {
		clone.exclude[k] = v
	}

	for k, v := range q.filter {
		clone.filter[k] = v
	}

	return clone
}

func (q *QuerySet) Filter(query interface{}, args ...interface{}) *QuerySet {
	clone := q.Clone()
	if query == nil {
		return clone
	}

	switch v := query.(type) {
	case string:
		if len(args) > 0 {
			clone.db = clone.db.Where(v, args...)
		} else {
			clone.db = clone.db.Where(v)
		}
	case map[string]interface{}:
		for k, val := range v {
			clone.filter[k] = val
		}
	default:
		clone.db = clone.db.Where(query, args...)
	}

	return clone
}

func (q *QuerySet) Exclude(query interface{}, args ...interface{}) *QuerySet {
	clone := q.Clone()
	if query == nil {
		return clone
	}

	switch v := query.(type) {
	case string:
		if len(args) > 0 {
			clone.db = clone.db.Not(v, args...)
		} else {
			clone.db = clone.db.Not(v)
		}
	case map[string]interface{}:
		for k, val := range v {
			clone.exclude[k] = val
		}
	default:
		clone.db = clone.db.Not(query, args...)
	}

	return clone
}

func (q *QuerySet) OrderBy(fields ...string) *QuerySet {
	clone := q.Clone()
	clone.orderBy = append(clone.orderBy, fields...)
	return clone
}

func (q *QuerySet) Limit(limit int) *QuerySet {
	clone := q.Clone()
	clone.limit = limit
	return clone
}

func (q *QuerySet) Offset(offset int) *QuerySet {
	clone := q.Clone()
	clone.offset = offset
	return clone
}

func (q *QuerySet) Distinct(fields ...string) *QuerySet {
	clone := q.Clone()
	clone.distinct = true
	if len(fields) > 0 {
		clone.fields = append(clone.fields, fields...)
	}
	return clone
}

func (q *QuerySet) ForUpdate() *QuerySet {
	clone := q.Clone()
	clone.forUpdate = true
	return clone
}

func (q *QuerySet) Join(query string, args ...interface{}) *QuerySet {
	clone := q.Clone()
	joinQuery := fmt.Sprintf(query, args...)
	clone.joins = append(clone.joins, joinQuery)
	return clone
}

func (q *QuerySet) Preload(query string, args ...interface{}) *QuerySet {
	clone := q.Clone()
	if len(args) > 0 {
		clone.db = clone.db.Preload(query, args...)
	} else {
		clone.db = clone.db.Preload(query)
	}
	return clone
}

func (q *QuerySet) Select(fields ...string) *QuerySet {
	clone := q.Clone()
	clone.fields = append(clone.fields, fields...)
	return clone
}

func (q *QuerySet) First(dest interface{}) error {
	db := q.buildQuery()
	return db.First(dest).Error
}

func (q *QuerySet) Last(dest interface{}) error {
	db := q.buildQuery()
	return db.Last(dest).Error
}

func (q *QuerySet) Find(dest interface{}) error {
	db := q.buildQuery()
	return db.Find(dest).Error
}

func (q *QuerySet) Count() (int64, error) {
	var count int64
	db := q.buildQuery()
	err := db.Count(&count).Error
	return count, err
}

func (q *QuerySet) Exists() (bool, error) {
	count, err := q.Count()
	return count > 0, err
}

func (q *QuerySet) Create(value interface{}) error {
	return q.db.WithContext(q.ctx).Create(value).Error
}

func (q *QuerySet) Save(value interface{}) error {
	return q.db.WithContext(q.ctx).Save(value).Error
}

func (q *QuerySet) Update(column string, value interface{}) error {
	db := q.buildQuery()
	return db.Update(column, value).Error
}

func (q *QuerySet) Updates(values map[string]interface{}) error {
	db := q.buildQuery()
	return db.Updates(values).Error
}

func (q *QuerySet) Delete(value interface{}, args ...interface{}) error {
	db := q.buildQuery()
	if value != nil {
		return db.Delete(value, args...).Error
	}
	return db.Delete(q.model).Error
}

func (q *QuerySet) Pluck(column string, dest interface{}) error {
	db := q.buildQuery()
	return db.Pluck(column, dest).Error
}

func (q *QuerySet) Raw(sql string, values ...interface{}) *gorm.DB {
	return q.db.WithContext(q.ctx).Raw(sql, values...)
}

func (q *QuerySet) Exec(sql string, values ...interface{}) error {
	return q.db.WithContext(q.ctx).Exec(sql, values...).Error
}

func (q *QuerySet) Scan(dest interface{}) error {
	db := q.buildQuery()
	return db.Scan(dest).Error
}

func (q *QuerySet) buildQuery() *gorm.DB {
	db := q.db.WithContext(q.ctx).Model(q.model)

	for k, v := range q.filter {
		db = db.Where(k, v)
	}

	for k, v := range q.exclude {
		db = db.Not(k, v)
	}

	for _, field := range q.orderBy {
		db = db.Order(field)
	}

	if q.limit > 0 {
		db = db.Limit(q.limit)
	}

	if q.offset > 0 {
		db = db.Offset(q.offset)
	}

	if q.distinct {
		db = db.Distinct()
	}

	if q.forUpdate {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}

	for _, join := range q.joins {
		db = db.Joins(join)
	}

	if len(q.fields) > 0 {
		db = db.Select(q.fields)
	}

	return db
}

type Manager struct {
	db    *gorm.DB
	model interface{}
}

func NewManager(db *gorm.DB, model interface{}) *Manager {
	return &Manager{
		db:    db,
		model: model,
	}
}

func (m *Manager) All() *QuerySet {
	return NewQuerySet(m.db, m.model)
}

func (m *Manager) Filter(query interface{}, args ...interface{}) *QuerySet {
	return m.All().Filter(query, args...)
}

func (m *Manager) Exclude(query interface{}, args ...interface{}) *QuerySet {
	return m.All().Exclude(query, args...)
}

func (m *Manager) Get(id interface{}) (interface{}, error) {
	dest := reflect.New(reflect.TypeOf(m.model).Elem()).Interface()
	err := m.db.First(dest, id).Error
	return dest, err
}

func (m *Manager) Create(value interface{}) error {
	return m.db.Create(value).Error
}

func (m *Manager) Save(value interface{}) error {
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

func (m *Manager) Exists() (bool, error) {
	count, err := m.Count()
	return count > 0, err
}

func (m *Manager) GetOrCreate(dest interface{}, where ...interface{}) (bool, error) {
	if len(where) == 0 {
		return false, errors.New("where condition required")
	}

	err := m.db.Where(where[0], where[1:]...).First(dest).Error
	if err == nil {
		return false, nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = m.db.Create(dest).Error
		return true, err
	}

	return false, err
}

func (m *Manager) UpdateOrCreate(dest interface{}, where map[string]interface{}, update map[string]interface{}) (bool, error) {
	if len(where) == 0 {
		return false, errors.New("where condition required")
	}

	db := m.db.Model(m.model)
	for k, v := range where {
		db = db.Where(k, v)
	}

	err := db.First(dest).Error
	if err == nil {
		err = db.Updates(update).Error
		return false, err
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		for k, v := range update {
			where[k] = v
		}
		err = m.db.Create(dest).Error
		return true, err
	}

	return false, err
}

func (m *Manager) BulkCreate(values interface{}) error {
	return m.db.Create(values).Error
}

func (m *Manager) BulkUpdate(values interface{}, columns ...string) error {
	return m.db.Select(columns).Save(values).Error
}

func (m *Manager) Raw(sql string, values ...interface{}) *gorm.DB {
	return m.db.Raw(sql, values...)
}

func (m *Manager) Exec(sql string, values ...interface{}) error {
	return m.db.Exec(sql, values...).Error
}

func (m *Manager) Transaction(fn func(tx *gorm.DB) error) error {
	return m.db.Transaction(fn)
}

func (m *Manager) WithContext(ctx context.Context) *Manager {
	return &Manager{
		db:    m.db.WithContext(ctx),
		model: m.model,
	}
}

func Q(db *gorm.DB, model interface{}) *QuerySet {
	return NewQuerySet(db, model)
}

func M(db *gorm.DB, model interface{}) *Manager {
	return NewManager(db, model)
}
