package db

import (
	"context"
	"database/sql"
	"io/fs"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL belum diatur")
	}
	d, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if _, err := d.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	return d
}

func count(t *testing.T, d *sql.DB, query string) int {
	t.Helper()
	var n int
	if err := d.QueryRow(query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMigrateIdempotent(t *testing.T) {
	d := openTestDB(t)
	ctx := context.Background()

	for range 2 {
		if err := Migrate(ctx, d); err != nil {
			t.Fatal(err)
		}
	}

	files, _ := fs.Glob(migrations, "migrations/*.sql")
	if got := count(t, d, `SELECT count(*) FROM schema_migrations`); got != len(files) {
		t.Fatalf("schema_migrations = %d, want %d", got, len(files))
	}
	if got := count(t, d, `SELECT count(*) FROM jenis_sidang`); got != 2 {
		t.Fatalf("jenis_sidang = %d, want 2", got)
	}
	if got := count(t, d, `SELECT count(*) FROM ruang`); got != 2 {
		t.Fatalf("ruang = %d, want 2", got)
	}
}
