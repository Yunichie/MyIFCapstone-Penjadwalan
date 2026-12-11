package store

import (
	"context"
	"database/sql"
)

type Akun struct {
	Identitas       string
	Peran           string
	Nama            string
	Email           string
	HashSandi       string
	WajibGantiSandi bool
}

// GetAccount returns sql.ErrNoRows when the account does not exist.
func GetAccount(ctx context.Context, q Querier, identitas string) (Akun, error) {
	var a Akun
	err := q.QueryRowContext(ctx,
		`SELECT identitas, peran, nama, email, hash_sandi, wajib_ganti_sandi FROM akun WHERE identitas = $1`, identitas,
	).Scan(&a.Identitas, &a.Peran, &a.Nama, &a.Email, &a.HashSandi, &a.WajibGantiSandi)
	return a, err
}

// SetPassword also clears wajib_ganti_sandi; it returns sql.ErrNoRows when the account does not exist.
func SetPassword(ctx context.Context, q Querier, identitas, hash string) error {
	res, err := q.ExecContext(ctx, `UPDATE akun SET hash_sandi = $2, wajib_ganti_sandi = false WHERE identitas = $1`, identitas, hash)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// UpsertAccount updates only nama and email of an existing account, never its
// password; it reports false when the existing account has a different peran.
func UpsertAccount(ctx context.Context, q Querier, a Akun) (bool, error) {
	res, err := q.ExecContext(ctx,
		`INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (identitas) DO UPDATE SET nama = EXCLUDED.nama, email = EXCLUDED.email
		 WHERE akun.peran = EXCLUDED.peran`,
		a.Identitas, a.Peran, a.Nama, a.Email, a.HashSandi)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// CreateAccountIfMissing leaves an existing account untouched and reports whether it inserted one.
func CreateAccountIfMissing(ctx context.Context, q Querier, a Akun) (bool, error) {
	res, err := q.ExecContext(ctx,
		`INSERT INTO akun (identitas, peran, nama, email, hash_sandi) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (identitas) DO NOTHING`,
		a.Identitas, a.Peran, a.Nama, a.Email, a.HashSandi)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
