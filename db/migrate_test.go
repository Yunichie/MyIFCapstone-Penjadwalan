package db

import (
	"context"
	"io/fs"
	"testing"
)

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
