package store_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/testdb"
)

func ptr[T any](v T) *T { return &v }

func TestRuangCRUD(t *testing.T) {
	d := testdb.Open(t, "store_ruang")
	ctx := context.Background()
	if _, err := d.Exec(`DELETE FROM ruang`); err != nil {
		t.Fatal(err)
	}

	r1 := store.RuangRecord{Kode: "R-101", Nama: "Ruang 101", Kapasitas: ptr(10), Aktif: true}
	r2 := store.RuangRecord{Kode: "R-102", Nama: "Ruang 102", Aktif: false}
	for _, r := range []store.RuangRecord{r2, r1} {
		if err := store.CreateRuang(ctx, d, r); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.CreateRuang(ctx, d, r1); !store.IsUniqueViolation(err) {
		t.Fatalf("duplicate kode err = %v", err)
	}

	all, err := store.ListRuang(ctx, d, nil)
	if err != nil || !reflect.DeepEqual(all, []store.RuangRecord{r1, r2}) {
		t.Fatalf("ListRuang(nil) = %+v, %v", all, err)
	}
	active, _ := store.ListRuang(ctx, d, ptr(true))
	if !reflect.DeepEqual(active, []store.RuangRecord{r1}) {
		t.Fatalf("ListRuang(true) = %+v", active)
	}

	got, err := store.UpdateRuang(ctx, d, "R-101", store.RuangPatch{SetKapasitas: true})
	want := store.RuangRecord{Kode: "R-101", Nama: "Ruang 101", Aktif: true}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("clear kapasitas = %+v, %v", got, err)
	}
	got, _ = store.UpdateRuang(ctx, d, "R-101", store.RuangPatch{Nama: ptr("Baru"), Aktif: ptr(false)})
	want = store.RuangRecord{Kode: "R-101", Nama: "Baru", Aktif: false}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("rename = %+v", got)
	}
	if got, _ := store.GetRuang(ctx, d, "R-101"); !reflect.DeepEqual(got, want) {
		t.Fatalf("GetRuang = %+v", got)
	}

	if _, err := store.UpdateRuang(ctx, d, "X", store.RuangPatch{Aktif: ptr(true)}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing room err = %v", err)
	}
	if _, err := store.GetRuang(ctx, d, "X"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing room err = %v", err)
	}
}
