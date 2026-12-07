package testdb

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"regexp"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"

	migrasi "github.com/Yunichie/MyIFCapstone-Penjadwalan/db"
)

// PrepareExtensions moves btree_gist into its own schema so that dropping a
// test schema (or public) cannot cascade into another package's constraints.
// The advisory lock serialises packages racing to create it on a fresh DB.
const PrepareExtensions = `
SELECT pg_advisory_xact_lock(20261207);
CREATE SCHEMA IF NOT EXISTS ext;
CREATE EXTENSION IF NOT EXISTS btree_gist SCHEMA ext;
DO $$ BEGIN
  IF (SELECT extnamespace::regnamespace::text FROM pg_extension WHERE extname = 'btree_gist') <> 'ext' THEN
    ALTER EXTENSION btree_gist SET SCHEMA ext;
  END IF;
END $$;`

var validName = regexp.MustCompile(`^[a-z0-9_]+$`)

// Open returns a migrated database whose search_path is test_<name>; it skips
// the test when TEST_DATABASE_URL is unset.
func Open(t *testing.T, name string) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL belum diatur")
	}
	if !validName.MatchString(name) {
		t.Fatalf("testdb: invalid name %q", name)
	}
	schema := "test_" + name

	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	if _, err := admin.Exec(PrepareExtensions); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(`DROP SCHEMA IF EXISTS ` + schema + ` CASCADE; CREATE SCHEMA ` + schema); err != nil {
		t.Fatal(err)
	}

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()

	d, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	d.SetMaxOpenConns(4)
	if err := migrasi.Migrate(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	return d
}
