package store

import (
	"context"
	"time"
)

type JenisSidangRecord struct {
	Kode           string
	JendelaMulai   time.Time
	JendelaSelesai time.Time
	DurasiMenit    int
	PanelMin       int
	PanelMaks      int
}

const jenisColumns = `kode, jendela_mulai, jendela_selesai, durasi_menit, panel_min, panel_maks`

func scanJenisSidang(row interface{ Scan(...any) error }) (JenisSidangRecord, error) {
	var j JenisSidangRecord
	err := row.Scan(&j.Kode, &j.JendelaMulai, &j.JendelaSelesai, &j.DurasiMenit, &j.PanelMin, &j.PanelMaks)
	return j, err
}

func ListJenisSidang(ctx context.Context, q Querier) ([]JenisSidangRecord, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT `+jenisColumns+` FROM jenis_sidang ORDER BY CASE kode WHEN 'proposal' THEN 0 ELSE 1 END`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []JenisSidangRecord{}
	for rows.Next() {
		j, err := scanJenisSidang(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, j)
	}
	return list, rows.Err()
}

// LockJenisSidang must run inside a transaction; it returns sql.ErrNoRows when
// kode does not exist.
func LockJenisSidang(ctx context.Context, q Querier, kode string) (JenisSidangRecord, error) {
	return scanJenisSidang(q.QueryRowContext(ctx, `SELECT `+jenisColumns+` FROM jenis_sidang WHERE kode = $1 FOR UPDATE`, kode))
}

func HasActiveSchedules(ctx context.Context, q Querier, jenis string) (bool, error) {
	var ok bool
	err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM jadwal WHERE jenis = $1 AND status = 'terjadwal')`, jenis).Scan(&ok)
	return ok, err
}

func UpdateJenisSidang(ctx context.Context, q Querier, j JenisSidangRecord) error {
	_, err := q.ExecContext(ctx,
		`UPDATE jenis_sidang SET jendela_mulai = $2, jendela_selesai = $3, durasi_menit = $4, panel_min = $5, panel_maks = $6
		 WHERE kode = $1`,
		j.Kode, j.JendelaMulai.Format(time.DateOnly), j.JendelaSelesai.Format(time.DateOnly), j.DurasiMenit, j.PanelMin, j.PanelMaks)
	return err
}
