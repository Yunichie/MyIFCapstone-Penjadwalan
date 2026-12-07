package store_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

var _ store.Querier = (*sql.DB)(nil)
var _ store.Querier = (*sql.Tx)(nil)

func countRuang(t *testing.T, d *sql.DB) int {
	t.Helper()
	var n int
	if err := d.QueryRow(`SELECT count(*) FROM ruang`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func insertRuang(tx *sql.Tx, kode string) error {
	_, err := tx.Exec(`INSERT INTO ruang (kode, nama) VALUES ($1, 'Ruang')`, kode)
	return err
}

func TestInTx(t *testing.T) {
	d := testdb.Open(t, "store")
	ctx := context.Background()

	if err := store.InTx(ctx, d, func(tx *sql.Tx) error { return insertRuang(tx, "R-OK") }); err != nil {
		t.Fatal(err)
	}
	if n := countRuang(t, d); n != 3 {
		t.Fatalf("after commit ruang = %d, want 3", n)
	}

	boom := errors.New("boom")
	err := store.InTx(ctx, d, func(tx *sql.Tx) error {
		if err := insertRuang(tx, "R-NO"); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if n := countRuang(t, d); n != 3 {
		t.Fatalf("after rollback ruang = %d, want 3", n)
	}
}

func TestIsUniqueViolation(t *testing.T) {
	d := testdb.Open(t, "store_unique")
	ctx := context.Background()
	insert := func(tx *sql.Tx) error { return insertRuang(tx, "R-DUP") }

	if err := store.InTx(ctx, d, insert); err != nil {
		t.Fatal(err)
	}
	err := store.InTx(ctx, d, insert)
	if !store.IsUniqueViolation(fmt.Errorf("wrapped: %w", err)) {
		t.Fatalf("IsUniqueViolation(%v) = false", err)
	}
	if store.IsUniqueViolation(errors.New("23505")) || store.IsUniqueViolation(nil) {
		t.Fatal("non-pg errors must not be unique violations")
	}
}
