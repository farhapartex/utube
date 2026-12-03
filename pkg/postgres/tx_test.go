package postgres

import (
	"context"
	"database/sql"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// openUnconnected returns a handle that never dials, which is enough to compare connections.
func openUnconnected(t *testing.T) *gorm.DB {
	t.Helper()
	pool, err := sql.Open("pgx", "host=127.0.0.1 port=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })

	db, err := gorm.Open(gormpostgres.New(gormpostgres.Config{Conn: pool}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestConnOnlyJoinsTransactionOfSameDB(t *testing.T) {
	write, read := openUnconnected(t), openUnconnected(t)
	tx := write.Session(&gorm.Session{})
	ctx := context.WithValue(context.Background(), txKey{write}, tx)

	if Conn(ctx, write) != tx {
		t.Error("a repository on the write db must join its transaction")
	}
	if got := Conn(ctx, read); got == tx || got.Statement.ConnPool != read.Statement.ConnPool {
		t.Error("a repository on another db must never use the write transaction")
	}
}
