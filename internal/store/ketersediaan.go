package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/availability"
)

func GetLecturerAvailability(ctx context.Context, q Querier, kodeDosen, jenis string) ([]availability.Blok, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT lower(rentang), upper(rentang) FROM ketersediaan_dosen
		 WHERE kode_dosen = $1 AND jenis = $2 ORDER BY lower(rentang)`, kodeDosen, jenis)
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
	err = q.QueryRowContext(ctx,
		`SELECT pj.jadwal_id FROM panel_jadwal pj JOIN jadwal j ON j.id = pj.jadwal_id
		 WHERE pj.kode_dosen = $1 AND j.jenis = $2 AND pj.status = 'terjadwal'
		   AND NOT coalesce((SELECT range_agg(k.rentang) FROM ketersediaan_dosen k
		                     WHERE k.kode_dosen = $1 AND k.jenis = $2) @> pj.rentang, false)
		 ORDER BY pj.jadwal_id LIMIT 1`, kodeDosen, jenis).Scan(&usedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return usedBy, err
}
