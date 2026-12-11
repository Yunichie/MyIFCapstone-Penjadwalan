package penjadwalan

import (
	"context"
	"database/sql"
	"net/http"
	"slices"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

type CariSlot struct {
	KodeKelompok string
	Jenis        string
	Tanggal      string
	Panel        []string
}

type Slot struct {
	KodeRuang string    `json:"kode_ruang"`
	Mulai     time.Time `json:"mulai"`
	Selesai   time.Time `json:"selesai"`
}

type SlotKosong struct {
	KodeKelompok string   `json:"kode_kelompok"`
	Jenis        string   `json:"jenis"`
	Tanggal      string   `json:"tanggal"`
	Panel        []string `json:"panel"`
	Slot         []Slot   `json:"slot"`
}

func (l Layanan) FreeSlots(ctx context.Context, c CariSlot) (SlotKosong, error) {
	d := map[string]string{}
	if c.KodeKelompok == "" {
		d["kode_kelompok"] = "wajib diisi"
	}
	if c.Jenis != "proposal" && c.Jenis != "akhir" {
		d["jenis"] = "harus proposal atau akhir"
	}
	hari, err := time.ParseInLocation("2006-01-02", c.Tanggal, clock.WIB)
	if err != nil {
		d["tanggal"] = "harus berformat YYYY-MM-DD"
	}
	if len(c.Panel) == 0 || slices.Contains(c.Panel, "") {
		d["panel"] = "wajib diisi"
	} else if len(slices.Compact(slices.Sorted(slices.Values(c.Panel)))) != len(c.Panel) {
		d["panel"] = "tidak boleh berisi dosen ganda"
	}
	if len(d) > 0 {
		return SlotKosong{}, apperr.Validation(d)
	}

	jenis, err := store.DefenseTypeByCode(ctx, l.DB, c.Jenis)
	if err != nil {
		return SlotKosong{}, notFound(err, "Jenis sidang "+c.Jenis+" tidak ditemukan")
	}
	if _, err := store.GroupByCode(ctx, l.DB, c.KodeKelompok); err != nil {
		return SlotKosong{}, notFound(err, "Kelompok "+c.KodeKelompok+" tidak ditemukan")
	}
	sudah, err := store.IsScheduled(ctx, l.DB, c.KodeKelompok, c.Jenis)
	if err != nil {
		return SlotKosong{}, err
	}
	if sudah {
		return SlotKosong{}, apperr.Conflict("KELOMPOK_SUDAH_TERJADWAL", c.KodeKelompok+" sudah terjadwal untuk sidang "+c.Jenis)
	}
	aktif := true
	rooms, err := store.ListRooms(ctx, l.DB, &aktif)
	if err != nil {
		return SlotKosong{}, err
	}

	durasi := time.Duration(jenis.DurasiMenit) * time.Minute
	slots := []Slot{}
	for m := l.Jam.Start; m < l.Jam.End; m += 30 {
		mulai := hari.Add(time.Duration(m) * time.Minute)
		if !l.Jam.Covers(mulai, mulai.Add(durasi)) {
			continue
		}
		for _, r := range rooms {
			j := JadwalBaru{KodeKelompok: c.KodeKelompok, Jenis: c.Jenis, KodeRuang: r.Kode, Mulai: mulai, Panel: c.Panel}.toSchedule()
			ok, err := l.isFree(ctx, &j)
			if err != nil {
				return SlotKosong{}, err
			}
			if ok {
				slots = append(slots, Slot{KodeRuang: j.KodeRuang, Mulai: j.Mulai, Selesai: j.Selesai})
			}
		}
	}
	return SlotKosong{
		KodeKelompok: c.KodeKelompok,
		Jenis:        c.Jenis,
		Tanggal:      c.Tanggal,
		Panel:        slices.Sorted(slices.Values(c.Panel)),
		Slot:         slots,
	}, nil
}

func (l Layanan) isFree(ctx context.Context, j *Jadwal) (bool, error) {
	ok := false
	err := store.InTx(ctx, l.DB, func(tx *sql.Tx) error {
		if err := l.check(ctx, tx, j, nil); err != nil {
			if e, isApp := apperr.As(err); isApp && e.Status == http.StatusConflict {
				return nil
			}
			return err
		}
		bentrok, err := store.HasClash(ctx, tx, j.KodeRuang, j.Panel, j.Mulai, j.Selesai)
		ok = !bentrok
		return err
	})
	return ok, err
}
