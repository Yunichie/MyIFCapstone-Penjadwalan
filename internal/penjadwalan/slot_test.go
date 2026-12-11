package penjadwalan_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/penjadwalan"
)

func cari(kelompok, tanggal string, panel ...string) penjadwalan.CariSlot {
	return penjadwalan.CariSlot{KodeKelompok: kelompok, Jenis: "proposal", Tanggal: tanggal, Panel: panel}
}

func TestSlotKosong(t *testing.T) {
	l, _ := setup(t)
	ctx := context.Background()
	s, err := l.SlotKosong(ctx, cari("CP-2026-1-01", "2026-12-14", "D02", "D01"))
	if err != nil || len(s.Slot) != 56 || fmt.Sprint(s.Panel) != "[D01 D02]" || s.Tanggal != "2026-12-14" {
		t.Fatalf("got %d slots, %+v, %v", len(s.Slot), s, err)
	}
	first := s.Slot[0]
	if first.KodeRuang != "IF-101" || !first.Mulai.Equal(jam("2026-12-14", "07:00")) || !first.Selesai.Equal(jam("2026-12-14", "07:30")) {
		t.Fatalf("first slot %+v", first)
	}
	jadwalkan(t, l, baru("CP-2026-1-02", "IF-101", "09:00", "D01", "D04"))
	s, err = l.SlotKosong(ctx, cari("CP-2026-1-01", "2026-12-14", "D01", "D02"))
	if err != nil || len(s.Slot) != 54 {
		t.Fatalf("after D01 busy at 09:00: got %d slots, %v", len(s.Slot), err)
	}
	for _, sl := range s.Slot {
		if sl.Mulai.Equal(jam("2026-12-14", "09:00")) {
			t.Fatalf("09:00 offered while D01 examines: %+v", sl)
		}
	}
}

func TestSlotKosongKosong(t *testing.T) {
	l, _ := setup(t)
	ctx := context.Background()
	cases := map[string]penjadwalan.CariSlot{
		"sabtu":            cari("CP-2026-1-01", "2026-12-19", "D01", "D02"),
		"dosen tanpa blok": cari("CP-2026-1-01", "2026-12-14", "D01", "D03"),
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s, err := l.SlotKosong(ctx, c)
			if err != nil || s.Slot == nil || len(s.Slot) != 0 {
				t.Fatalf("got %+v, %v", s, err)
			}
		})
	}
	s, err := l.SlotKosong(ctx, cari("CP-2026-1-51", "2026-12-14", "D01", "D02"))
	if err != nil || len(s.Slot) != 6 {
		t.Fatalf("group block 13:00-14:00, 0 members so KECIL fits: got %+v, %v", s.Slot, err)
	}
}

func TestSlotKosongDitolak(t *testing.T) {
	l, _ := setup(t)
	ctx := context.Background()
	jadwalkan(t, l, baru("CP-2026-1-02", "IF-101", "09:00", "D01", "D02"))
	cases := []struct {
		name string
		c    penjadwalan.CariSlot
		want string
	}{
		{"tanggal rusak", cari("CP-2026-1-01", "14-12-2026", "D01", "D02"), "VALIDASI_GAGAL"},
		{"panel kosong", cari("CP-2026-1-01", "2026-12-14"), "VALIDASI_GAGAL"},
		{"panel item kosong", cari("CP-2026-1-01", "2026-12-14", "D01", ""), "VALIDASI_GAGAL"},
		{"dosen ganda", cari("CP-2026-1-01", "2026-12-14", "D01", "D01"), "VALIDASI_GAGAL"},
		{"jenis salah", penjadwalan.CariSlot{KodeKelompok: "CP-2026-1-01", Jenis: "x", Tanggal: "2026-12-14", Panel: []string{"D01", "D02"}}, "VALIDASI_GAGAL"},
		{"tanpa pembimbing", cari("CP-2026-1-01", "2026-12-14", "D02", "D04"), "VALIDASI_GAGAL"},
		{"luar jendela", cari("CP-2026-1-01", "2026-12-21", "D01", "D02"), "VALIDASI_GAGAL"},
		{"kelompok tidak ada", cari("CP-2026-1-99", "2026-12-14", "D01", "D02"), "TIDAK_DITEMUKAN"},
		{"sudah terjadwal", cari("CP-2026-1-02", "2026-12-14", "D01", "D02"), "KELOMPOK_SUDAH_TERJADWAL"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := l.SlotKosong(ctx, c.c); kode(err) != c.want {
				t.Fatalf("got %v, want %s", err, c.want)
			}
		})
	}
}

func TestSlotKosongBisaDijadwalkan(t *testing.T) {
	l, _ := setup(t)
	ctx := context.Background()
	jadwalkan(t, l, baru("CP-2026-1-02", "IF-102", "10:00", "D01", "D04"))
	s, err := l.SlotKosong(ctx, cari("CP-2026-1-01", "2026-12-14", "D01", "D02"))
	if err != nil || len(s.Slot) == 0 {
		t.Fatalf("got %+v, %v", s, err)
	}
	for _, sl := range s.Slot {
		b := baru("CP-2026-1-01", sl.KodeRuang, "07:00", "D01", "D02")
		b.Mulai = sl.Mulai
		j, err := l.Jadwalkan(ctx, b)
		if err != nil {
			t.Fatalf("slot %+v rejected: %v", sl, err)
		}
		if _, err := l.Batalkan(ctx, j.ID); err != nil {
			t.Fatal(err)
		}
	}
}
