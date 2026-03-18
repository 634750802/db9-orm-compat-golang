package pgx_smoke

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/634750802/db9-orm-compat-golang/internal/testutil"
	"github.com/jackc/pgx/v5"
)

func TestPgxSmoke(t *testing.T) {
	dsn := testutil.RequireDSN(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("pgx.Connect: %v", err)
	}
	t.Cleanup(func() {
		conn.Close(ctx)
	})

	schemaName := fmt.Sprintf("pgx_smoke_%s_%d", testutil.RandomHex(t, 4), time.Now().Unix())
	if _, err := conn.Exec(ctx, "CREATE SCHEMA "+testutil.QuoteIdent(schemaName)); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, "DROP SCHEMA IF EXISTS "+testutil.QuoteIdent(schemaName)+" CASCADE")
	})

	if _, err := conn.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE %s.events (
			id BIGSERIAL PRIMARY KEY,
			name TEXT NOT NULL UNIQUE,
			payload JSONB NOT NULL,
			happened_at TIMESTAMPTZ NOT NULL
		)`, testutil.QuoteIdent(schemaName))); err != nil {
		t.Fatalf("create table: %v", err)
	}

	happenedAt := testutil.MicrosecondNow()
	var eventID int64
	if err := conn.QueryRow(
		ctx,
		fmt.Sprintf(
			"INSERT INTO %s.events (name, payload, happened_at) VALUES ($1, $2::jsonb, $3) RETURNING id",
			testutil.QuoteIdent(schemaName),
		),
		"evt_1",
		`{"hello":"world","n":1}`,
		happenedAt,
	).Scan(&eventID); err != nil {
		t.Fatalf("insert returning id: %v", err)
	}
	if eventID == 0 {
		t.Fatalf("expected non-zero id")
	}

	var name string
	var payload string
	var gotTime time.Time
	if err := conn.QueryRow(
		ctx,
		fmt.Sprintf("SELECT name, payload::text, happened_at FROM %s.events WHERE id = $1", testutil.QuoteIdent(schemaName)),
		eventID,
	).Scan(&name, &payload, &gotTime); err != nil {
		t.Fatalf("select by id: %v", err)
	}
	if name != "evt_1" {
		t.Fatalf("unexpected name: %q", name)
	}
	if payload == "" {
		t.Fatalf("expected payload text")
	}
	if delta := gotTime.Sub(happenedAt); delta > time.Millisecond || delta < -time.Millisecond {
		t.Fatalf("time roundtrip drift too large: got %v expected %v", gotTime, happenedAt)
	}

	var sum int
	if err := conn.QueryRow(ctx, "SELECT $1::int + $2::int", 1, 2).Scan(&sum); err != nil {
		t.Fatalf("prepared bind #1: %v", err)
	}
	if sum != 3 {
		t.Fatalf("unexpected prepared result: %d", sum)
	}
	if err := conn.QueryRow(ctx, "SELECT $1::int + $2::int", 3, 4).Scan(&sum); err != nil {
		t.Fatalf("prepared bind #2: %v", err)
	}
	if sum != 7 {
		t.Fatalf("unexpected prepared result: %d", sum)
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if _, err := tx.Exec(
		ctx,
		fmt.Sprintf("INSERT INTO %s.events (name, payload, happened_at) VALUES ($1, $2::jsonb, $3)", testutil.QuoteIdent(schemaName)),
		"evt_rollback",
		`{"rolled":true}`,
		happenedAt.Add(2*time.Second),
	); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("insert in tx: %v", err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("rollback: %v", err)
	}

	var rollbackCount int
	if err := conn.QueryRow(
		ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM %s.events WHERE name = $1", testutil.QuoteIdent(schemaName)),
		"evt_rollback",
	).Scan(&rollbackCount); err != nil {
		t.Fatalf("count rolled back row: %v", err)
	}
	if rollbackCount != 0 {
		t.Fatalf("rollback row should not exist, found %d", rollbackCount)
	}

	tx, err = conn.Begin(ctx)
	if err != nil {
		t.Fatalf("begin savepoint tx: %v", err)
	}
	if _, err := tx.Exec(ctx, "SAVEPOINT sp_pgx"); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("savepoint: %v", err)
	}
	if _, err := tx.Exec(
		ctx,
		fmt.Sprintf("INSERT INTO %s.events (name, payload, happened_at) VALUES ($1, $2::jsonb, $3)", testutil.QuoteIdent(schemaName)),
		"evt_savepoint",
		`{"savepoint":true}`,
		happenedAt.Add(3*time.Second),
	); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("insert inside savepoint: %v", err)
	}
	if _, err := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT sp_pgx"); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("rollback to savepoint: %v", err)
	}
	if _, err := tx.Exec(ctx, "RELEASE SAVEPOINT sp_pgx"); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("release savepoint: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit after savepoint: %v", err)
	}

	if err := conn.QueryRow(
		ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM %s.events WHERE name = $1", testutil.QuoteIdent(schemaName)),
		"evt_savepoint",
	).Scan(&rollbackCount); err != nil {
		t.Fatalf("count savepoint row: %v", err)
	}
	if rollbackCount != 0 {
		t.Fatalf("savepoint row should not exist, found %d", rollbackCount)
	}
}

