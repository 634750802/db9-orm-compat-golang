package stdlib_smoke

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/634750802/db9-orm-compat-golang/internal/testutil"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestDatabaseSQLSmoke(t *testing.T) {
	dsn := testutil.RequireDSN(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("PingContext: %v", err)
	}

	schemaName := fmt.Sprintf("stdlib_smoke_%s_%d", testutil.RandomHex(t, 4), time.Now().Unix())
	if _, err := db.ExecContext(ctx, "CREATE SCHEMA "+testutil.QuoteIdent(schemaName)); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(ctx, "DROP SCHEMA IF EXISTS "+testutil.QuoteIdent(schemaName)+" CASCADE")
	})

	if _, err := db.ExecContext(ctx, fmt.Sprintf(`
		CREATE TABLE %s.todos (
			id BIGSERIAL PRIMARY KEY,
			title TEXT NOT NULL,
			done BOOLEAN NOT NULL DEFAULT false
		)`, testutil.QuoteIdent(schemaName))); err != nil {
		t.Fatalf("create table: %v", err)
	}

	var todoID int64
	if err := db.QueryRowContext(
		ctx,
		fmt.Sprintf("INSERT INTO %s.todos (title) VALUES ($1) RETURNING id", testutil.QuoteIdent(schemaName)),
		"first",
	).Scan(&todoID); err != nil {
		t.Fatalf("insert returning: %v", err)
	}
	if todoID == 0 {
		t.Fatalf("expected non-zero id")
	}

	var title string
	var done bool
	if err := db.QueryRowContext(
		ctx,
		fmt.Sprintf("SELECT title, done FROM %s.todos WHERE id = $1", testutil.QuoteIdent(schemaName)),
		todoID,
	).Scan(&title, &done); err != nil {
		t.Fatalf("select by id: %v", err)
	}
	if title != "first" || done {
		t.Fatalf("unexpected row title=%q done=%v", title, done)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("BeginTx: %v", err)
	}
	if _, err := tx.ExecContext(
		ctx,
		fmt.Sprintf("INSERT INTO %s.todos (title, done) VALUES ($1, $2)", testutil.QuoteIdent(schemaName)),
		"rolled back",
		true,
	); err != nil {
		_ = tx.Rollback()
		t.Fatalf("insert in tx: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("Rollback: %v", err)
	}

	var count int
	if err := db.QueryRowContext(
		ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM %s.todos WHERE title = $1", testutil.QuoteIdent(schemaName)),
		"rolled back",
	).Scan(&count); err != nil {
		t.Fatalf("count rolled back rows: %v", err)
	}
	if count != 0 {
		t.Fatalf("rolled back row should not exist, found %d", count)
	}

	var sum int
	if err := db.QueryRowContext(ctx, "SELECT $1::int + $2::int", 8, 9).Scan(&sum); err != nil {
		t.Fatalf("positional bind query: %v", err)
	}
	if sum != 17 {
		t.Fatalf("unexpected sum: %d", sum)
	}
}

