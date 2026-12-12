package store

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

type BarisJadwal struct {
	ID           int64
	KodeKelompok string
	NamaKelompok string
	Jenis        string
	KodeRuang    string
	Mulai        time.Time
	Selesai      time.Time
	Panel        []string
	Status       string
	DibuatPada   time.Time
	DiubahPada   time.Time
}

// Panel is read with string_agg because database/sql + pgx cannot scan arrays.
const kolomJadwal = `
SELECT j.id, j.kode_kelompok, k.nama, j.jenis, j.kode_ruang,
       lower(j.rentang), upper(j.rentang), j.status, j.dibuat_pada, j.diubah_pada,
       (SELECT string_agg(p2.kode_dosen, ',' ORDER BY p2.kode_dosen)
          FROM panel_jadwal p2 WHERE p2.jadwal_id = j.id)
FROM jadwal j
JOIN kelompok k ON k.kode_kelompok = j.kode_kelompok`

const pilihJadwalSaya = kolomJadwal + `
WHERE j.status = 'terjadwal'
  AND ($2::text = '' OR j.jenis = $2::text)
  AND `

const urutJadwalSaya = `
ORDER BY lower(j.rentang), j.id`

const milikDosen = `EXISTS (SELECT 1 FROM panel_jadwal p WHERE p.jadwal_id = j.id AND p.kode_dosen = $1)`

const milikMahasiswa = `j.kode_kelompok IN (SELECT a.kode_kelompok FROM anggota_kelompok a WHERE a.nrp = $1)`

func LecturerSchedules(ctx context.Context, q Querier, kodeDosen, jenis string) ([]BarisJadwal, error) {
	return mySchedules(ctx, q, pilihJadwalSaya+milikDosen+urutJadwalSaya, kodeDosen, jenis)
}

func StudentSchedules(ctx context.Context, q Querier, nrp, jenis string) ([]BarisJadwal, error) {
	return mySchedules(ctx, q, pilihJadwalSaya+milikMahasiswa+urutJadwalSaya, nrp, jenis)
}

func mySchedules(ctx context.Context, q Querier, query, identitas, jenis string) ([]BarisJadwal, error) {
	rows, err := q.QueryContext(ctx, query, identitas, jenis)
	if err != nil {
		return nil, err
	}
	return scanSchedules(rows)
}

// scanSchedules reads every row (columns as in kolomJadwal), then closes rows.
func scanSchedules(rows *sql.Rows) ([]BarisJadwal, error) {
	defer rows.Close()
	hasil := []BarisJadwal{}
	for rows.Next() {
		var b BarisJadwal
		var panel sql.NullString
		if err := rows.Scan(&b.ID, &b.KodeKelompok, &b.NamaKelompok, &b.Jenis, &b.KodeRuang,
			&b.Mulai, &b.Selesai, &b.Status, &b.DibuatPada, &b.DiubahPada, &panel); err != nil {
			return nil, err
		}
		b.Panel = []string{}
		if panel.Valid && panel.String != "" {
			b.Panel = strings.Split(panel.String, ",")
		}
		hasil = append(hasil, b)
	}
	return hasil, rows.Err()
}

func ExportSchedules(ctx context.Context, q Querier, jenis string) ([]BarisJadwal, error) {
	rows, err := q.QueryContext(ctx, kolomJadwal+`
WHERE j.jenis = $1
ORDER BY lower(j.rentang), j.id`, jenis)
	if err != nil {
		return nil, err
	}
	return scanSchedules(rows)
}

// FilterJadwal holds the optional filters of GET /jadwal; zero values mean
type FilterJadwal struct {
	Jenis     string
	KodeRuang string
	Status    string
	Dari      sql.NullTime
	Sampai    sql.NullTime
}

const saringJadwal = `
WHERE ($1::text = '' OR j.jenis = $1::text)
  AND ($2::text = '' OR j.kode_ruang = $2::text)
  AND ($3::text = '' OR j.status = $3::text)
  AND ($4::timestamptz IS NULL OR lower(j.rentang) >= $4::timestamptz)
  AND ($5::timestamptz IS NULL OR lower(j.rentang) < $5::timestamptz)`

// ListSchedules returns one page of the coordinator calendar, ordered by mulai, kode_ruang, and the total number of matching rows.
func ListSchedules(ctx context.Context, q Querier, f FilterJadwal, page, perPage int) ([]BarisJadwal, int, error) {
	args := []any{f.Jenis, f.KodeRuang, f.Status, f.Dari, f.Sampai}
	var total int
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM jadwal j`+saringJadwal, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := q.QueryContext(ctx, kolomJadwal+saringJadwal+`
ORDER BY lower(j.rentang), j.kode_ruang, j.id
LIMIT $6 OFFSET $7`, append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		return nil, 0, err
	}
	list, err := scanSchedules(rows)
	return list, total, err
}
