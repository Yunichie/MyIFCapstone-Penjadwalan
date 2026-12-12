package penjadwalan

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

type Layanan struct {
	DB  *sql.DB
	Jam clock.WorkHours
}

type JadwalBaru struct {
	KodeKelompok string    `json:"kode_kelompok"`
	Jenis        string    `json:"jenis"`
	KodeRuang    string    `json:"kode_ruang"`
	Mulai        time.Time `json:"mulai"`
	Panel        []string  `json:"panel"`
}

type JadwalUbah struct {
	KodeRuang *string    `json:"kode_ruang"`
	Mulai     *time.Time `json:"mulai"`
	Panel     []string   `json:"panel"`
}

type Jadwal struct {
	ID           int64     `json:"id"`
	KodeKelompok string    `json:"kode_kelompok"`
	NamaKelompok string    `json:"nama_kelompok"`
	Jenis        string    `json:"jenis"`
	KodeRuang    string    `json:"kode_ruang"`
	Mulai        time.Time `json:"mulai"`
	Selesai      time.Time `json:"selesai"`
	Panel        []string  `json:"panel"`
	Status       string    `json:"status"`
	DibuatPada   time.Time `json:"dibuat_pada"`
	DiubahPada   time.Time `json:"diubah_pada"`
}

func (l Layanan) Schedule(ctx context.Context, b JadwalBaru) (Jadwal, error) {
	if err := validate(b); err != nil {
		return Jadwal{}, err
	}
	j := b.toSchedule()
	err := store.InTx(ctx, l.DB, func(tx *sql.Tx) error {
		if err := l.check(ctx, tx, &j, nil); err != nil {
			return err
		}
		var err error
		j.ID, j.DibuatPada, err = store.InsertSchedule(ctx, tx, j.KodeKelompok, j.Jenis, j.KodeRuang, j.Mulai, j.Selesai)
		if err != nil {
			return mapConflict(err, j)
		}
		j.DibuatPada = j.DibuatPada.In(clock.WIB)
		j.DiubahPada = j.DibuatPada
		return savePanel(ctx, tx, j)
	})
	if err != nil {
		return Jadwal{}, err
	}
	return j, nil
}

func (l Layanan) check(ctx context.Context, tx *sql.Tx, j *Jadwal, lama []string) error {
	ruang, err := store.LockRoom(ctx, tx, j.KodeRuang)
	if err != nil {
		return notFound(err, "Ruang "+j.KodeRuang+" tidak ditemukan")
	}
	jenis, err := store.DefenseTypeByCode(ctx, tx, j.Jenis)
	if err != nil {
		return notFound(err, "Jenis sidang "+j.Jenis+" tidak ditemukan")
	}
	kel, err := store.GroupByCode(ctx, tx, j.KodeKelompok)
	if err != nil {
		return notFound(err, "Kelompok "+j.KodeKelompok+" tidak ditemukan")
	}
	dosen, err := store.LockLecturers(ctx, tx, append(slices.Clone(j.Panel), lama...))
	if err != nil {
		return err
	}
	j.NamaKelompok = kel.Nama
	j.Selesai = j.Mulai.Add(time.Duration(jenis.DurasiMenit) * time.Minute)

	if err := l.checkRules(*j, jenis, kel, dosen); err != nil {
		return err
	}
	if orang := kel.JumlahAnggota + len(j.Panel); ruang.Kapasitas.Valid && ruang.Kapasitas.Int64 < int64(orang) {
		return apperr.Conflict("KAPASITAS_RUANG_KURANG",
			fmt.Sprintf("Kapasitas %s (%d) kurang dari %d orang", j.KodeRuang, ruang.Kapasitas.Int64, orang))
	}
	ok, err := store.RoomAvailable(ctx, tx, j.KodeRuang, j.Mulai, j.Selesai)
	if err != nil {
		return err
	}
	if !ok || !ruang.Aktif {
		return apperr.Conflict("RUANG_TIDAK_TERSEDIA", "Ruang "+j.KodeRuang+" tidak tersedia pada waktu itu")
	}
	ok, err = store.GroupAvailable(ctx, tx, j.KodeKelompok, j.Jenis, j.Mulai, j.Selesai)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.Conflict("KELOMPOK_TIDAK_TERSEDIA", "Kelompok "+j.KodeKelompok+" tidak menandai waktu itu sebagai tersedia")
	}
	for _, d := range j.Panel {
		ok, err := store.LecturerAvailable(ctx, tx, d, j.Jenis, j.Mulai, j.Selesai)
		if err != nil {
			return err
		}
		if !ok {
			return apperr.Conflict("DOSEN_TIDAK_TERSEDIA", "Dosen "+d+" tidak menandai waktu itu sebagai tersedia").
				With("kode_dosen", d)
		}
	}
	return nil
}

func savePanel(ctx context.Context, tx *sql.Tx, j Jadwal) error {
	for _, d := range j.Panel {
		if err := store.InsertPanel(ctx, tx, j.ID, d); err != nil {
			if store.Constraint(err) == "panel_bentrok_penguji" {
				return apperr.Conflict("BENTROK_PENGUJI", "Dosen "+d+" sudah menguji pada waktu itu").With("kode_dosen", d)
			}
			return err
		}
	}
	return nil
}

func (b JadwalBaru) toSchedule() Jadwal {
	return Jadwal{
		KodeKelompok: b.KodeKelompok,
		Jenis:        b.Jenis,
		KodeRuang:    b.KodeRuang,
		Mulai:        b.Mulai.In(clock.WIB),
		Panel:        slices.Sorted(slices.Values(b.Panel)),
		Status:       "terjadwal",
	}
}

func validate(b JadwalBaru) error {
	d := map[string]string{}
	if b.KodeKelompok == "" {
		d["kode_kelompok"] = "wajib diisi"
	}
	if b.Jenis != "proposal" && b.Jenis != "akhir" {
		d["jenis"] = "harus proposal atau akhir"
	}
	if b.KodeRuang == "" {
		d["kode_ruang"] = "wajib diisi"
	}
	if b.Mulai.IsZero() {
		d["mulai"] = "wajib diisi"
	} else if !clock.AlignedTo30(b.Mulai.In(clock.WIB)) {
		d["mulai"] = "harus pada menit :00 atau :30"
	}
	if len(b.Panel) == 0 {
		d["panel"] = "wajib diisi"
	} else if len(slices.Compact(slices.Sorted(slices.Values(b.Panel)))) != len(b.Panel) {
		d["panel"] = "tidak boleh berisi dosen ganda"
	}
	if len(d) > 0 {
		return apperr.Validation(d)
	}
	return nil
}

func (l Layanan) checkRules(j Jadwal, jenis store.JenisSidang, kel store.Kelompok, dosen []string) error {
	d := map[string]string{}
	hari := time.Date(j.Mulai.Year(), j.Mulai.Month(), j.Mulai.Day(), 0, 0, 0, 0, time.UTC)
	if hari.Before(jenis.JendelaMulai) || hari.After(jenis.JendelaSelesai) {
		d["mulai"] = "di luar jendela tanggal sidang " + j.Jenis
	} else if !l.Jam.Covers(j.Mulai, j.Selesai) {
		d["mulai"] = "di luar jam kerja"
	}
	switch {
	case len(j.Panel) < jenis.PanelMin || len(j.Panel) > jenis.PanelMaks:
		d["panel"] = fmt.Sprintf("harus berisi %d sampai %d dosen", jenis.PanelMin, jenis.PanelMaks)
	case !slices.Contains(j.Panel, kel.Pembimbing):
		d["panel"] = "wajib memuat pembimbing " + kel.Pembimbing
	case slices.ContainsFunc(j.Panel, func(d string) bool { return !slices.Contains(dosen, d) }):
		d["panel"] = "hanya boleh berisi akun dosen"
	}
	if len(d) > 0 {
		return apperr.Validation(d)
	}
	return nil
}

func mapConflict(err error, j Jadwal) error {
	switch store.Constraint(err) {
	case "jadwal_bentrok_ruang":
		return apperr.Conflict("BENTROK_RUANG", "Ruang "+j.KodeRuang+" sudah dipakai pada waktu itu")
	case "jadwal_satu_per_jenis":
		return apperr.Conflict("KELOMPOK_SUDAH_TERJADWAL", j.KodeKelompok+" sudah terjadwal untuk sidang "+j.Jenis)
	}
	return err
}

func notFound(err error, pesan string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.NotFound(pesan)
	}
	return err
}

func (l Layanan) Cancel(ctx context.Context, id int64) (Jadwal, error) {
	var j Jadwal
	err := store.InTx(ctx, l.DB, func(tx *sql.Tx) error {
		b, err := lockSchedule(ctx, tx, id)
		if err != nil {
			return err
		}
		if b.DiubahPada, err = store.CancelSchedule(ctx, tx, id); err != nil {
			return err
		}
		b.Status = "dibatalkan"
		j = fromRow(b)
		return nil
	})
	return j, err
}

func lockSchedule(ctx context.Context, tx *sql.Tx, id int64) (store.BarisJadwal, error) {
	b, err := store.LockSchedule(ctx, tx, id)
	if err != nil {
		return b, notFound(err, fmt.Sprintf("Jadwal %d tidak ditemukan", id))
	}
	if b.Status == "dibatalkan" {
		return b, apperr.Conflict("JADWAL_DIBATALKAN", "Jadwal sudah dibatalkan dan tidak dapat diubah")
	}
	return b, nil
}

func fromRow(b store.BarisJadwal) Jadwal {
	return Jadwal{
		ID:           b.ID,
		KodeKelompok: b.KodeKelompok,
		NamaKelompok: b.NamaKelompok,
		Jenis:        b.Jenis,
		KodeRuang:    b.KodeRuang,
		Mulai:        b.Mulai.In(clock.WIB),
		Selesai:      b.Selesai.In(clock.WIB),
		Panel:        b.Panel,
		Status:       b.Status,
		DibuatPada:   b.DibuatPada.In(clock.WIB),
		DiubahPada:   b.DiubahPada.In(clock.WIB),
	}
}

func (l Layanan) Move(ctx context.Context, id int64, u JadwalUbah) (Jadwal, error) {
	if u.KodeRuang == nil && u.Mulai == nil && u.Panel == nil {
		return Jadwal{}, apperr.Validation(map[string]string{"jadwal": "kirim minimal satu dari kode_ruang, mulai, panel"})
	}
	var j Jadwal
	err := store.InTx(ctx, l.DB, func(tx *sql.Tx) error {
		lama, err := lockSchedule(ctx, tx, id)
		if err != nil {
			return err
		}
		b := JadwalBaru{KodeKelompok: lama.KodeKelompok, Jenis: lama.Jenis, KodeRuang: lama.KodeRuang, Mulai: lama.Mulai, Panel: lama.Panel}
		if u.KodeRuang != nil {
			b.KodeRuang = *u.KodeRuang
		}
		if u.Mulai != nil {
			b.Mulai = *u.Mulai
		}
		if u.Panel != nil {
			b.Panel = u.Panel
		}
		if err := validate(b); err != nil {
			return err
		}
		j = b.toSchedule()
		j.ID = id
		j.DibuatPada = lama.DibuatPada.In(clock.WIB)
		if err := l.check(ctx, tx, &j, lama.Panel); err != nil {
			return err
		}
		if err := store.DeletePanel(ctx, tx, id); err != nil {
			return err
		}
		if j.DiubahPada, err = store.UpdateSchedule(ctx, tx, id, j.KodeRuang, j.Mulai, j.Selesai); err != nil {
			return mapConflict(err, j)
		}
		j.DiubahPada = j.DiubahPada.In(clock.WIB)
		return savePanel(ctx, tx, j)
	})
	if err != nil {
		return Jadwal{}, err
	}
	return j, nil
}

func FromRows(rows []store.BarisJadwal) []Jadwal {
	out := make([]Jadwal, len(rows))
	for i, b := range rows {
		out[i] = fromRow(b)
	}
	return out
}
