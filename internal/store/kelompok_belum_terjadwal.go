package store

import (
	"context"
	"strings"
)

// Kelompok whose only jadwal for that jenis is 'dibatalkan' are included.
func ListUnscheduledGroups(ctx context.Context, q Querier, jenis string, page, perPage int) ([]KelompokRecord, int, error) {
	const belumTerjadwal = `NOT EXISTS (
		SELECT 1 FROM jadwal j
		WHERE j.kode_kelompok = k.kode_kelompok AND j.jenis = $1 AND j.status = 'terjadwal')`

	var total int
	if err := q.QueryRowContext(ctx,
		`SELECT count(*) FROM kelompok k WHERE `+belumTerjadwal, jenis,
	).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := q.QueryContext(ctx,
		`SELECT k.kode_kelompok, k.nama, k.pembimbing,
		        COALESCE((SELECT string_agg(a.nrp, ',' ORDER BY a.nrp) FROM anggota_kelompok a
		                  WHERE a.kode_kelompok = k.kode_kelompok), '')
		 FROM kelompok k
		 WHERE `+belumTerjadwal+`
		 ORDER BY k.kode_kelompok LIMIT $2 OFFSET $3`,
		jenis, perPage, (page-1)*perPage)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []KelompokRecord{}
	for rows.Next() {
		var k KelompokRecord
		var anggota string
		if err := rows.Scan(&k.KodeKelompok, &k.Nama, &k.Pembimbing, &anggota); err != nil {
			return nil, 0, err
		}
		k.Anggota = []string{}
		if anggota != "" {
			k.Anggota = strings.Split(anggota, ",")
		}
		list = append(list, k)
	}
	return list, total, rows.Err()
}
