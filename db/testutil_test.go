package db

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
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
	d.SetMaxOpenConns(20)
	if _, err := d.Exec(prepareExtensions); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	return d
}

// prepareExtensions mirrors testdb.PrepareExtensions (importing it would be a
// cycle): btree_gist must not live in public, which this package drops.
const prepareExtensions = `
SELECT pg_advisory_xact_lock(20261207);
CREATE SCHEMA IF NOT EXISTS ext;
CREATE EXTENSION IF NOT EXISTS btree_gist SCHEMA ext;
DO $$ BEGIN
  IF (SELECT extnamespace::regnamespace::text FROM pg_extension WHERE extname = 'btree_gist') <> 'ext' THEN
    ALTER EXTENSION btree_gist SET SCHEMA ext;
  END IF;
END $$;`

func migratedDB(t *testing.T) *sql.DB {
	t.Helper()
	d := openTestDB(t)
	if err := Migrate(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	_, err := d.Exec(`
		INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES
		  ('D01', 'dosen', 'Dosen Satu', 'd01@contoh.test', 'x'),
		  ('D02', 'dosen', 'Dosen Dua',  'd02@contoh.test', 'x');
		INSERT INTO kelompok (kode_kelompok, nama, pembimbing)
		  SELECT format('CP-2026-1-%s', lpad(i::text, 2, '0')), 'Kelompok ' || i, 'D01'
		  FROM generate_series(1, 50) i;`)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func slot(mulai, selesai string) string {
	return "[2026-12-14 " + mulai + "+07, 2026-12-14 " + selesai + "+07)"
}

func insertSchedule(d *sql.DB, kelompok, jenis, ruang, rentang string, dosen ...string) error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`SELECT 1 FROM ruang WHERE kode = $1 FOR NO KEY UPDATE`, ruang); err != nil {
		return err
	}
	if _, err := tx.Exec(`SELECT 1 FROM akun WHERE identitas = ANY($1) ORDER BY identitas FOR NO KEY UPDATE`, dosen); err != nil {
		return err
	}

	var id int64
	err = tx.QueryRow(`INSERT INTO jadwal (kode_kelompok, jenis, kode_ruang, rentang) VALUES ($1, $2, $3, $4) RETURNING id`,
		kelompok, jenis, ruang, rentang).Scan(&id)
	if err != nil {
		return err
	}
	for _, kode := range dosen {
		_, err := tx.Exec(`INSERT INTO panel_jadwal (jadwal_id, kode_dosen, rentang, status) SELECT id, $2, rentang, status FROM jadwal WHERE id = $1`, id, kode)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func pgErr(err error) (code, constraint string) {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		return pe.Code, pe.ConstraintName
	}
	return "", ""
}

func expectErr(t *testing.T, err error, code, constraint string) {
	t.Helper()
	gotCode, gotConstraint := pgErr(err)
	if gotCode != code || (constraint != "" && gotConstraint != constraint) {
		t.Fatalf("got %v (code %q, constraint %q), want code %q constraint %q", err, gotCode, gotConstraint, code, constraint)
	}
}

func count(t *testing.T, d *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := d.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
