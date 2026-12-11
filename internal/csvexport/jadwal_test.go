package csvexport_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/csvexport"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

func TestSafeCell(t *testing.T) {
	for in, want := range map[string]string{
		"=1+1":       "'=1+1",
		"+62":        "'+62",
		"-5":         "'-5",
		"@SUM(A1)":   "'@SUM(A1)",
		"\tx":        "'\tx",
		"\rx":        "'\rx",
		"Kelompok":   "Kelompok",
		"":           "",
		"Satu = Dua": "Satu = Dua",
	} {
		if got := csvexport.SafeCell(in); got != want {
			t.Errorf("SafeCell(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWriteSchedules(t *testing.T) {
	utc := func(s string) time.Time {
		v, _ := time.Parse(time.RFC3339, s)
		return v
	}
	rows := []store.BarisJadwal{
		{ID: 7, KodeKelompok: "CP-2026-1-01", NamaKelompok: `=HYPERLINK("x")`, Jenis: "proposal", KodeRuang: "IF-101",
			Mulai: utc("2026-12-14T02:00:00Z"), Selesai: utc("2026-12-14T02:30:00Z"), Panel: []string{"D01", "D04"}, Status: "terjadwal"},
		{ID: 9, KodeKelompok: "CP-2026-1-02", NamaKelompok: "Dua, Tiga", Jenis: "proposal", KodeRuang: "IF-102",
			Mulai: utc("2026-12-15T01:00:00Z"), Selesai: utc("2026-12-15T01:30:00Z"), Panel: []string{}, Status: "dibatalkan"},
	}
	var sb strings.Builder
	if err := csvexport.WriteSchedules(&sb, rows); err != nil {
		t.Fatal(err)
	}
	want := "id,kode_kelompok,nama_kelompok,jenis,kode_ruang,mulai,selesai,panel,status\n" +
		`7,CP-2026-1-01,"'=HYPERLINK(""x"")",proposal,IF-101,2026-12-14T09:00:00+07:00,2026-12-14T09:30:00+07:00,D01;D04,terjadwal` + "\n" +
		`9,CP-2026-1-02,"Dua, Tiga",proposal,IF-102,2026-12-15T08:00:00+07:00,2026-12-15T08:30:00+07:00,,dibatalkan` + "\n"
	if sb.String() != want {
		t.Fatalf("got\n%s\nwant\n%s", sb.String(), want)
	}
}

func TestWriteSchedulesEmpty(t *testing.T) {
	var sb strings.Builder
	if err := csvexport.WriteSchedules(&sb, nil); err != nil || sb.String() != "id,kode_kelompok,nama_kelompok,jenis,kode_ruang,mulai,selesai,panel,status\n" {
		t.Fatalf("got %q, %v", sb.String(), err)
	}
}
