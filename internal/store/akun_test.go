package store_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

func TestGetAccount(t *testing.T) {
	d := testdb.Open(t, "store_akun")
	ctx := context.Background()
	_, err := d.Exec(`INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES ('D01', 'dosen', 'Dosen Satu', 'd01@contoh.test', 'h1')`)
	if err != nil {
		t.Fatal(err)
	}

	a, err := store.GetAccount(ctx, d, "D01")
	want := store.Akun{Identitas: "D01", Peran: "dosen", Nama: "Dosen Satu", Email: "d01@contoh.test", HashSandi: "h1", WajibGantiSandi: true}
	if err != nil || a != want {
		t.Fatalf("GetAkun = %+v, %v", a, err)
	}
	if _, err := store.GetAccount(ctx, d, "D99"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing akun err = %v, want sql.ErrNoRows", err)
	}
}

func TestSetPassword(t *testing.T) {
	d := testdb.Open(t, "store_akun_sandi")
	ctx := context.Background()
	_, err := d.Exec(`INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES ('D01', 'dosen', 'Dosen Satu', 'd01@contoh.test', 'h1')`)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.SetPassword(ctx, d, "D01", "h2"); err != nil {
		t.Fatal(err)
	}
	a, _ := store.GetAccount(ctx, d, "D01")
	if a.HashSandi != "h2" || a.WajibGantiSandi {
		t.Fatalf("after SetPassword: %+v", a)
	}
	if err := store.SetPassword(ctx, d, "D99", "h"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing akun err = %v, want sql.ErrNoRows", err)
	}
}

func TestCreateAccountIfMissing(t *testing.T) {
	d := testdb.Open(t, "store_akun_buat")
	ctx := context.Background()
	a := store.Akun{Identitas: "KOOR1", Peran: "koordinator", Nama: "Koordinator", Email: "koordinator@contoh.test", HashSandi: "h1"}

	created, err := store.CreateAccountIfMissing(ctx, d, a)
	if err != nil || !created {
		t.Fatalf("first create = %v, %v", created, err)
	}
	a.HashSandi = "h2"
	created, err = store.CreateAccountIfMissing(ctx, d, a)
	if err != nil || created {
		t.Fatalf("second create = %v, %v", created, err)
	}
	got, _ := store.GetAccount(ctx, d, "KOOR1")
	if got.HashSandi != "h1" || !got.WajibGantiSandi {
		t.Fatalf("existing akun changed: %+v", got)
	}
}

func TestUpsertAccount(t *testing.T) {
	d := testdb.Open(t, "store_akun_upsert")
	ctx := context.Background()
	a := store.Akun{Identitas: "D01", Peran: "dosen", Nama: "Dosen Satu", Email: "d1@contoh.test", HashSandi: "awal"}

	if ok, err := store.UpsertAccount(ctx, d, a); err != nil || !ok {
		t.Fatalf("insert = %v, %v", ok, err)
	}
	if err := store.SetPassword(ctx, d, "D01", "pribadi"); err != nil {
		t.Fatal(err)
	}

	a.Nama, a.Email, a.HashSandi = "Dosen Baru", "baru@contoh.test", "awal-lagi"
	if ok, err := store.UpsertAccount(ctx, d, a); err != nil || !ok {
		t.Fatalf("update = %v, %v", ok, err)
	}
	got, _ := store.GetAccount(ctx, d, "D01")
	want := store.Akun{Identitas: "D01", Peran: "dosen", Nama: "Dosen Baru", Email: "baru@contoh.test", HashSandi: "pribadi"}
	if got != want {
		t.Fatalf("after update: %+v", got)
	}

	a.Peran = "koordinator"
	if ok, err := store.UpsertAccount(ctx, d, a); err != nil || ok {
		t.Fatalf("different peran = %v, %v", ok, err)
	}
	if got, _ := store.GetAccount(ctx, d, "D01"); got.Peran != "dosen" {
		t.Fatalf("peran changed: %+v", got)
	}
}
