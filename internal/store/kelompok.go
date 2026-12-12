package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

type KelompokRecord struct {
	KodeKelompok string
	Nama         string
	Pembimbing   string
	Anggota      []string
}

// SaveGroup returns a non-empty reason when the row is rejected; the caller
// must then roll back tx. Locking each member's akun row serialises imports
// that try to put the same mahasiswa into two kelompok.
func SaveGroup(ctx context.Context, tx *sql.Tx, k KelompokRecord, replaceAnggota bool) (string, error) {
	if ok, err := hasRole(ctx, tx, k.Pembimbing, "dosen", false); err != nil || !ok {
		return "pembimbing harus dosen terdaftar", err
	}
	if replaceAnggota {
		for _, nrp := range k.Anggota {
			if ok, err := hasRole(ctx, tx, nrp, "mahasiswa", true); err != nil || !ok {
				return nrp + " bukan mahasiswa terdaftar", err
			}
			var other string
			err := tx.QueryRowContext(ctx,
				`SELECT kode_kelompok FROM anggota_kelompok WHERE nrp = $1 AND kode_kelompok <> $2`, nrp, k.KodeKelompok,
			).Scan(&other)
			if err == nil {
				return nrp + " sudah anggota " + other, nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return "", err
			}
		}
	}

	_, err := tx.ExecContext(ctx,
		`INSERT INTO kelompok (kode_kelompok, nama, pembimbing) VALUES ($1, $2, $3)
		 ON CONFLICT (kode_kelompok) DO UPDATE SET nama = EXCLUDED.nama, pembimbing = EXCLUDED.pembimbing`,
		k.KodeKelompok, k.Nama, k.Pembimbing)
	if err != nil || !replaceAnggota {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM anggota_kelompok WHERE kode_kelompok = $1`, k.KodeKelompok); err != nil {
		return "", err
	}
	for _, nrp := range k.Anggota {
		if _, err := tx.ExecContext(ctx, `INSERT INTO anggota_kelompok (kode_kelompok, nrp) VALUES ($1, $2)`, k.KodeKelompok, nrp); err != nil {
			return "", err
		}
	}
	return "", nil
}

func hasRole(ctx context.Context, tx *sql.Tx, identitas, peran string, lock bool) (bool, error) {
	query := `SELECT peran FROM akun WHERE identitas = $1`
	if lock {
		query += ` FOR UPDATE`
	}
	var got string
	err := tx.QueryRowContext(ctx, query, identitas).Scan(&got)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return got == peran, err
}

func ListGroups(ctx context.Context, q Querier, page, perPage int) ([]KelompokRecord, int, error) {
	var total int
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM kelompok`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := q.QueryContext(ctx,
		`SELECT k.kode_kelompok, k.nama, k.pembimbing,
		        COALESCE((SELECT string_agg(a.nrp, ',' ORDER BY a.nrp) FROM anggota_kelompok a
		                  WHERE a.kode_kelompok = k.kode_kelompok), '')
		 FROM kelompok k ORDER BY k.kode_kelompok LIMIT $1 OFFSET $2`,
		perPage, (page-1)*perPage)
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

func GroupOfStudent(ctx context.Context, q Querier, nrp string) (string, error) {
	var kode string
	err := q.QueryRowContext(ctx, `SELECT kode_kelompok FROM anggota_kelompok WHERE nrp = $1 ORDER BY kode_kelompok LIMIT 1`, nrp).Scan(&kode)
	return kode, err
}
