package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/availability"
)

func GetLecturerAvailability(ctx context.Context, q Querier, kodeDosen, jenis string) ([]availability.Blok, error) {
	return queryBlocks(ctx, q,
		`SELECT lower(rentang), upper(rentang) FROM ketersediaan_dosen
		 WHERE kode_dosen = $1 AND jenis = $2 ORDER BY lower(rentang)`, kodeDosen, jenis)
}

func ReplaceLecturerAvailability(ctx context.Context, q Querier, kodeDosen, jenis string, blok []availability.Blok) (usedBy int64, err error) {
	if _, err := q.ExecContext(ctx, `SELECT 1 FROM akun WHERE identitas = $1 FOR NO KEY UPDATE`, kodeDosen); err != nil {
		return 0, err
	}
	if _, err := q.ExecContext(ctx, `DELETE FROM ketersediaan_dosen WHERE kode_dosen = $1 AND jenis = $2`, kodeDosen, jenis); err != nil {
		return 0, err
	}
	for _, b := range blok {
		_, err := q.ExecContext(ctx,
			`INSERT INTO ketersediaan_dosen (kode_dosen, jenis, rentang) VALUES ($1, $2, tstzrange($3, $4, '[)'))`,
			kodeDosen, jenis, b.Mulai, b.Selesai)
		if err != nil {
			return 0, err
		}
	}
	return firstID(q.QueryRowContext(ctx,
		`SELECT pj.jadwal_id FROM panel_jadwal pj JOIN jadwal j ON j.id = pj.jadwal_id
		 WHERE pj.kode_dosen = $1 AND j.jenis = $2 AND pj.status = 'terjadwal'
		   AND NOT coalesce((SELECT range_agg(k.rentang) FROM ketersediaan_dosen k
		                     WHERE k.kode_dosen = $1 AND k.jenis = $2) @> pj.rentang, false)
		 ORDER BY pj.jadwal_id LIMIT 1`, kodeDosen, jenis))
}

func GetRoomAvailability(ctx context.Context, q Querier, kodeRuang string) ([]availability.Blok, error) {
	return queryBlocks(ctx, q,
		`SELECT lower(rentang), upper(rentang) FROM ketersediaan_ruang
		 WHERE kode_ruang = $1 ORDER BY lower(rentang)`, kodeRuang)
}

func ReplaceRoomAvailability(ctx context.Context, q Querier, kodeRuang string, blok []availability.Blok) (usedBy int64, err error) {
	var one int
	if err := q.QueryRowContext(ctx, `SELECT 1 FROM ruang WHERE kode = $1 FOR NO KEY UPDATE`, kodeRuang).Scan(&one); err != nil {
		return 0, err
	}
	if _, err := q.ExecContext(ctx, `DELETE FROM ketersediaan_ruang WHERE kode_ruang = $1`, kodeRuang); err != nil {
		return 0, err
	}
	for _, b := range blok {
		_, err := q.ExecContext(ctx,
			`INSERT INTO ketersediaan_ruang (kode_ruang, rentang) VALUES ($1, tstzrange($2, $3, '[)'))`,
			kodeRuang, b.Mulai, b.Selesai)
		if err != nil {
			return 0, err
		}
	}
	return firstID(q.QueryRowContext(ctx,
		`SELECT j.id FROM jadwal j
		 WHERE j.kode_ruang = $1 AND j.status = 'terjadwal'
		   AND EXISTS (SELECT 1 FROM ketersediaan_ruang WHERE kode_ruang = $1)
		   AND NOT coalesce((SELECT range_agg(k.rentang) FROM ketersediaan_ruang k
		                     WHERE k.kode_ruang = $1) @> j.rentang, false)
		 ORDER BY j.id LIMIT 1`, kodeRuang))
}

func GetGroupAvailability(ctx context.Context, q Querier, kodeKelompok, jenis string) ([]availability.Blok, error) {
	return queryBlocks(ctx, q,
		`SELECT lower(rentang), upper(rentang) FROM ketersediaan_kelompok
		 WHERE kode_kelompok = $1 AND jenis = $2 ORDER BY lower(rentang)`, kodeKelompok, jenis)
}

func ReplaceGroupAvailability(ctx context.Context, q Querier, kodeKelompok, jenis string, blok []availability.Blok) (usedBy int64, err error) {
	var one int
	if err := q.QueryRowContext(ctx, `SELECT 1 FROM kelompok WHERE kode_kelompok = $1 FOR NO KEY UPDATE`, kodeKelompok).Scan(&one); err != nil {
		return 0, err
	}
	if _, err := q.ExecContext(ctx, `DELETE FROM ketersediaan_kelompok WHERE kode_kelompok = $1 AND jenis = $2`, kodeKelompok, jenis); err != nil {
		return 0, err
	}
	for _, b := range blok {
		_, err := q.ExecContext(ctx,
			`INSERT INTO ketersediaan_kelompok (kode_kelompok, jenis, rentang) VALUES ($1, $2, tstzrange($3, $4, '[)'))`,
			kodeKelompok, jenis, b.Mulai, b.Selesai)
		if err != nil {
			return 0, err
		}
	}
	return firstID(q.QueryRowContext(ctx,
		`SELECT j.id FROM jadwal j
		 WHERE j.kode_kelompok = $1 AND j.jenis = $2 AND j.status = 'terjadwal'
		   AND EXISTS (SELECT 1 FROM ketersediaan_kelompok WHERE kode_kelompok = $1 AND jenis = $2)
		   AND NOT coalesce((SELECT range_agg(k.rentang) FROM ketersediaan_kelompok k
		                     WHERE k.kode_kelompok = $1 AND k.jenis = $2) @> j.rentang, false)
		 ORDER BY j.id LIMIT 1`, kodeKelompok, jenis))
}

func queryBlocks(ctx context.Context, q Querier, query string, args ...any) ([]availability.Blok, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	blok := []availability.Blok{}
	for rows.Next() {
		var b availability.Blok
		if err := rows.Scan(&b.Mulai, &b.Selesai); err != nil {
			return nil, err
		}
		blok = append(blok, b)
	}
	return blok, rows.Err()
}

func firstID(row *sql.Row) (int64, error) {
	var id int64
	err := row.Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}
