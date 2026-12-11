package store

import "context"

type RuangRecord struct {
	Kode      string
	Nama      string
	Kapasitas *int
	Aktif     bool
}

// RuangPatch leaves nil fields unchanged; SetKapasitas distinguishes clearing
// kapasitas (nil) from not touching it.
type RuangPatch struct {
	Nama         *string
	SetKapasitas bool
	Kapasitas    *int
	Aktif        *bool
}

const ruangColumns = `kode, nama, kapasitas, aktif`

func scanRoom(row interface{ Scan(...any) error }) (RuangRecord, error) {
	var r RuangRecord
	err := row.Scan(&r.Kode, &r.Nama, &r.Kapasitas, &r.Aktif)
	return r, err
}

func ListRooms(ctx context.Context, q Querier, aktif *bool) ([]RuangRecord, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT `+ruangColumns+` FROM ruang WHERE $1::boolean IS NULL OR aktif = $1 ORDER BY kode`, aktif)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []RuangRecord{}
	for rows.Next() {
		r, err := scanRoom(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

// GetRoom returns sql.ErrNoRows when the room does not exist.
func GetRoom(ctx context.Context, q Querier, kode string) (RuangRecord, error) {
	return scanRoom(q.QueryRowContext(ctx, `SELECT `+ruangColumns+` FROM ruang WHERE kode = $1`, kode))
}

// CreateRoom fails with a unique violation (see IsUniqueViolation) when kode is taken.
func CreateRoom(ctx context.Context, q Querier, r RuangRecord) error {
	_, err := q.ExecContext(ctx,
		`INSERT INTO ruang (kode, nama, kapasitas, aktif) VALUES ($1, $2, $3, $4)`, r.Kode, r.Nama, r.Kapasitas, r.Aktif)
	return err
}

// UpdateRoom returns sql.ErrNoRows when the room does not exist.
func UpdateRoom(ctx context.Context, q Querier, kode string, p RuangPatch) (RuangRecord, error) {
	return scanRoom(q.QueryRowContext(ctx,
		`UPDATE ruang SET
		   nama = COALESCE($2::text, nama),
		   kapasitas = CASE WHEN $3::boolean THEN $4::int ELSE kapasitas END,
		   aktif = COALESCE($5::boolean, aktif)
		 WHERE kode = $1 RETURNING `+ruangColumns,
		kode, p.Nama, p.SetKapasitas, p.Kapasitas, p.Aktif))
}
