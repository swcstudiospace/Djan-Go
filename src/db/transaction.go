package db

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type TransactionFunc func(tx *gorm.DB) error

func Transaction(db *gorm.DB, fn TransactionFunc) error {
	return db.Transaction(func(tx *gorm.DB) error {
		return fn(tx)
	})
}

func TransactionWithOptions(db *gorm.DB, opts *sql.TxOptions, fn TransactionFunc) error {
	return db.Transaction(func(tx *gorm.DB) error {
		return fn(tx)
	}, opts)
}

func ContextTransaction(ctx context.Context, db *gorm.DB, fn TransactionFunc) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(tx)
	})
}

func ContextTransactionWithOptions(ctx context.Context, db *gorm.DB, opts *sql.TxOptions, fn TransactionFunc) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(tx)
	}, opts)
}

type TransactionManager struct {
	db *gorm.DB
}

func NewTransactionManager(db *gorm.DB) *TransactionManager {
	return &TransactionManager{
		db: db,
	}
}

func (tm *TransactionManager) Begin() *gorm.DB {
	return tm.db.Begin()
}

func (tm *TransactionManager) BeginWithOptions(opts *sql.TxOptions) *gorm.DB {
	return tm.db.Begin(opts)
}

func (tm *TransactionManager) Commit(tx *gorm.DB) error {
	return tx.Commit().Error
}

func (tm *TransactionManager) Rollback(tx *gorm.DB) error {
	return tx.Rollback().Error
}

func (tm *TransactionManager) Execute(fn TransactionFunc) error {
	return Transaction(tm.db, fn)
}

func (tm *TransactionManager) ExecuteWithOptions(opts *sql.TxOptions, fn TransactionFunc) error {
	return TransactionWithOptions(tm.db, opts, fn)
}

func (tm *TransactionManager) ExecuteWithContext(ctx context.Context, fn TransactionFunc) error {
	return ContextTransaction(ctx, tm.db, fn)
}

func (tm *TransactionManager) ExecuteWithContextAndOptions(ctx context.Context, opts *sql.TxOptions, fn TransactionFunc) error {
	return ContextTransactionWithOptions(ctx, tm.db, opts, fn)
}

type SavepointManager struct {
	tx *gorm.DB
}

func NewSavepointManager(tx *gorm.DB) *SavepointManager {
	return &SavepointManager{
		tx: tx,
	}
}

func (sm *SavepointManager) Savepoint(name string) error {
	return sm.tx.SavePoint(name).Error
}

func (sm *SavepointManager) RollbackTo(name string) error {
	return sm.tx.RollbackTo(name).Error
}

func AtomicOperation(db *gorm.DB, fn TransactionFunc) error {
	if db.Statement.ConnPool != nil {
		return fn(db)
	}
	return Transaction(db, fn)
}

func AtomicOperationWithContext(ctx context.Context, db *gorm.DB, fn TransactionFunc) error {
	if db.Statement.ConnPool != nil {
		return fn(db.WithContext(ctx))
	}
	return ContextTransaction(ctx, db, fn)
}

type TransactionMiddleware struct {
	DB *gorm.DB
}

func NewTransactionMiddleware(db *gorm.DB) *TransactionMiddleware {
	return &TransactionMiddleware{
		DB: db,
	}
}

func (tm *TransactionMiddleware) Handle(ctx context.Context, next func(ctx context.Context) error) error {
	return Transaction(tm.DB, func(tx *gorm.DB) error {
		ctx = context.WithValue(ctx, "tx", tx)
		return next(ctx)
	})
}

func GetTransaction(ctx context.Context) (*gorm.DB, error) {
	tx, ok := ctx.Value("tx").(*gorm.DB)
	if !ok {
		return nil, errors.New("transaction not found in context")
	}
	return tx, nil
}

func MustGetTransaction(ctx context.Context) *gorm.DB {
	tx, err := GetTransaction(ctx)
	if err != nil {
		panic(err)
	}
	return tx
}

type TransactionContext struct {
	context.Context
	TX *gorm.DB
}

func NewTransactionContext(ctx context.Context, tx *gorm.DB) *TransactionContext {
	return &TransactionContext{
		Context: ctx,
		TX:      tx,
	}
}

func WithTransaction(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, "tx", tx)
}

func TransactionFromContext(ctx context.Context) (*gorm.DB, bool) {
	tx, ok := ctx.Value("tx").(*gorm.DB)
	return tx, ok
}

func DBFromContext(ctx context.Context) *gorm.DB {
	tx, ok := TransactionFromContext(ctx)
	if ok {
		return tx
	}
	return nil
}
