package postgres

import (
	"context"

	"gorm.io/gorm"
)

// txKey is scoped to one database, so a service with several databases never runs a query of one
// inside a transaction of another.
type txKey struct{ db *gorm.DB }

// TxManager runs a function inside one database transaction. The transaction travels in the
// context, so every repository that resolves its connection with Conn on the same db joins it.
type TxManager struct {
	db *gorm.DB
}

func NewTxManager(db *gorm.DB) *TxManager {
	return &TxManager{db: db}
}

// WithinTx commits when fn returns nil and rolls back otherwise. A nested call reuses the
// transaction already in ctx instead of opening a second one.
func (m *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{m.db}).(*gorm.DB); ok {
		return fn(ctx)
	}
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{m.db}, tx))
	})
}

// Conn returns the transaction on db carried by ctx, or db bound to ctx when there is none.
func Conn(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{db}).(*gorm.DB); ok {
		return tx
	}
	return db.WithContext(ctx)
}
