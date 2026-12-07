package testdb_test

import (
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

func TestOpenSeparateSchemas(t *testing.T) {
	a := testdb.Open(t, "a")
	b := testdb.Open(t, "b")

	if _, err := a.Exec(`INSERT INTO ruang (kode, nama, kapasitas) VALUES ('R-UJI', 'Ruang Uji', 5)`); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := b.QueryRow(`SELECT count(*) FROM ruang`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("ruang in b = %d, %v; want 2", n, err)
	}
	var schema string
	if err := a.QueryRow(`SELECT current_schema()`).Scan(&schema); err != nil || schema != "test_a" {
		t.Fatalf("current_schema = %q, %v", schema, err)
	}
}

func TestOpenKeepsExtensionOutOfDroppedSchemas(t *testing.T) {
	d := testdb.Open(t, "ext")
	var schema string
	err := d.QueryRow(`SELECT extnamespace::regnamespace::text FROM pg_extension WHERE extname = 'btree_gist'`).Scan(&schema)
	if err != nil || schema != "ext" {
		t.Fatalf("btree_gist schema = %q, %v; want ext", schema, err)
	}
}
