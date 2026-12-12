package store

import (
	"context"
	"database/sql"
	"time"
)

type JenisSidang struct {
	JendelaMulai, JendelaSelesai     time.Time
	DurasiMenit, PanelMin, PanelMaks int
}

func DefenseTypeByCode(ctx context.Context, q Querier, kode string) (JenisSidang, error) {
	var j JenisSidang
	err := q.QueryRowContext(ctx,
		`SELECT jendela_mulai, jendela_selesai, durasi_menit, panel_min, panel_maks FROM jenis_sidang WHERE kode = $1`, kode).
		Scan(&j.JendelaMulai, &j.JendelaSelesai, &j.DurasiMenit, &j.PanelMin, &j.PanelMaks)
	return j, err
}

type Kelompok struct {
	Nama, Pembimbing string
	JumlahAnggota    int
}

func GroupByCode(ctx context.Context, q Querier, kode string) (Kelompok, error) {
	var k Kelompok
	err := q.QueryRowContext(ctx,
		`SELECT nama, pembimbing, (SELECT count(*) FROM anggota_kelompok a WHERE a.kode_kelompok = k.kode_kelompok)
		 FROM kelompok k WHERE kode_kelompok = $1 FOR SHARE OF k`, kode).
		Scan(&k.Nama, &k.Pembimbing, &k.JumlahAnggota)
	return k, err
}

type Ruang struct {
	Kapasitas sql.NullInt64
	Aktif     bool
}

func LockRoom(ctx context.Context, q Querier, kode string) (Ruang, error) {
	var r Ruang
	err := q.QueryRowContext(ctx, `SELECT kapasitas, aktif FROM ruang WHERE kode = $1 FOR NO KEY UPDATE`, kode).
		Scan(&r.Kapasitas, &r.Aktif)
	return r, err
}

func LockLecturers(ctx context.Context, q Querier, kode []string) ([]string, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT identitas FROM akun WHERE identitas = ANY($1) AND peran = 'dosen' ORDER BY identitas FOR NO KEY UPDATE`, kode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var dosen []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		dosen = append(dosen, d)
	}
	return dosen, rows.Err()
}

func LecturerAvailable(ctx context.Context, q Querier, kode, jenis string, mulai, selesai time.Time) (bool, error) {
	var ok bool
	err := q.QueryRowContext(ctx,
		`SELECT coalesce(range_agg(rentang) @> tstzrange($3, $4), false)
		 FROM (SELECT rentang FROM ketersediaan_dosen
		       WHERE kode_dosen = $1 AND jenis = $2 AND rentang && tstzrange($3, $4) FOR SHARE) k`,
		kode, jenis, mulai, selesai).Scan(&ok)
	return ok, err
}

func RoomAvailable(ctx context.Context, q Querier, kode string, mulai, selesai time.Time) (bool, error) {
	var ok bool
	err := q.QueryRowContext(ctx,
		`SELECT NOT EXISTS (SELECT 1 FROM ketersediaan_ruang WHERE kode_ruang = $1)
		     OR coalesce((SELECT range_agg(rentang)
		                  FROM (SELECT rentang FROM ketersediaan_ruang
		                        WHERE kode_ruang = $1 AND rentang && tstzrange($2, $3) FOR SHARE) k)
		                 @> tstzrange($2, $3), false)`,
		kode, mulai, selesai).Scan(&ok)
	return ok, err
}

func GroupAvailable(ctx context.Context, q Querier, kode, jenis string, mulai, selesai time.Time) (bool, error) {
	var ok bool
	err := q.QueryRowContext(ctx,
		`SELECT NOT EXISTS (SELECT 1 FROM ketersediaan_kelompok WHERE kode_kelompok = $1 AND jenis = $2)
		     OR coalesce((SELECT range_agg(rentang)
		                  FROM (SELECT rentang FROM ketersediaan_kelompok
		                        WHERE kode_kelompok = $1 AND jenis = $2 AND rentang && tstzrange($3, $4) FOR SHARE) k)
		                 @> tstzrange($3, $4), false)`,
		kode, jenis, mulai, selesai).Scan(&ok)
	return ok, err
}

func InsertSchedule(ctx context.Context, q Querier, kelompok, jenis, ruang string, mulai, selesai time.Time) (int64, time.Time, error) {
	var id int64
	var dibuat time.Time
	err := q.QueryRowContext(ctx,
		`INSERT INTO jadwal (kode_kelompok, jenis, kode_ruang, rentang) VALUES ($1, $2, $3, tstzrange($4, $5))
		 RETURNING id, dibuat_pada`,
		kelompok, jenis, ruang, mulai, selesai).Scan(&id, &dibuat)
	return id, dibuat, err
}

func InsertPanel(ctx context.Context, q Querier, jadwalID int64, kodeDosen string) error {
	_, err := q.ExecContext(ctx,
		`INSERT INTO panel_jadwal (jadwal_id, kode_dosen, rentang, status)
		 SELECT id, $2, rentang, status FROM jadwal WHERE id = $1`, jadwalID, kodeDosen)
	return err
}

func LockSchedule(ctx context.Context, q Querier, id int64) (BarisJadwal, error) {
	rows, err := q.QueryContext(ctx, kolomJadwal+` WHERE j.id = $1 FOR UPDATE OF j`, id)
	if err != nil {
		return BarisJadwal{}, err
	}
	hasil, err := scanSchedules(rows)
	if err != nil {
		return BarisJadwal{}, err
	}
	if len(hasil) == 0 {
		return BarisJadwal{}, sql.ErrNoRows
	}
	return hasil[0], nil
}

func CancelSchedule(ctx context.Context, q Querier, id int64) (time.Time, error) {
	var diubah time.Time
	err := q.QueryRowContext(ctx,
		`UPDATE jadwal SET status = 'dibatalkan', diubah_pada = now() WHERE id = $1 RETURNING diubah_pada`, id).
		Scan(&diubah)
	return diubah, err
}

func DeletePanel(ctx context.Context, q Querier, id int64) error {
	_, err := q.ExecContext(ctx, `DELETE FROM panel_jadwal WHERE jadwal_id = $1`, id)
	return err
}

func UpdateSchedule(ctx context.Context, q Querier, id int64, ruang string, mulai, selesai time.Time) (time.Time, error) {
	var diubah time.Time
	err := q.QueryRowContext(ctx,
		`UPDATE jadwal SET kode_ruang = $2, rentang = tstzrange($3, $4), diubah_pada = now() WHERE id = $1 RETURNING diubah_pada`,
		id, ruang, mulai, selesai).Scan(&diubah)
	return diubah, err
}

func IsScheduled(ctx context.Context, q Querier, kelompok, jenis string) (bool, error) {
	var ada bool
	err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM jadwal WHERE kode_kelompok = $1 AND jenis = $2 AND status = 'terjadwal')`,
		kelompok, jenis).Scan(&ada)
	return ada, err
}

func HasClash(ctx context.Context, q Querier, ruang string, panel []string, mulai, selesai time.Time) (bool, error) {
	var ada bool
	err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM jadwal
		                WHERE kode_ruang = $1 AND status = 'terjadwal' AND rentang && tstzrange($3, $4))
		     OR EXISTS (SELECT 1 FROM panel_jadwal
		                WHERE kode_dosen = ANY($2) AND status = 'terjadwal' AND rentang && tstzrange($3, $4))`,
		ruang, panel, mulai, selesai).Scan(&ada)
	return ada, err
}
