package csvimport

import (
	"fmt"
	"io"
	"net/mail"
	"regexp"
	"unicode/utf8"
)

type AkunRow struct {
	Row       int
	Identitas string
	Nama      string
	Email     string
	Peran     string
}

var (
	akunHeader = []string{"identitas", "nama", "email", "peran"}
	nrpPattern = regexp.MustCompile(`^[0-9]{10}$`)
	kodeDosen  = regexp.MustCompile(`^[A-Za-z0-9]{2,10}$`)
	kodeMitra  = regexp.MustCompile(`^MTR-[0-9]{3}$`)
)

// ParseAccounts keeps going past bad rows: they land in the failures with their
// file line number, and total counts every data record seen.
func ParseAccounts(r io.Reader) (rows []AkunRow, failures []Failure, total int, err error) {
	cr, _, err := newReader(r, akunHeader)
	if err != nil {
		return nil, nil, 0, err
	}
	seen := map[string]bool{}
	failures, total, err = readRecords(cr, func(line int, rec []string) string {
		row, reason := accountFromRecord(line, rec)
		if reason == "" && seen[row.Identitas] {
			reason = "identitas ganda dalam berkas"
		}
		if reason == "" {
			seen[row.Identitas] = true
			rows = append(rows, row)
		}
		return reason
	})
	if err != nil {
		return nil, nil, 0, err
	}
	return rows, failures, total, nil
}

func accountFromRecord(line int, rec []string) (AkunRow, string) {
	if len(rec) != len(akunHeader) {
		return AkunRow{}, fmt.Sprintf("jumlah kolom harus %d", len(akunHeader))
	}
	f := trimAll(rec)
	a := AkunRow{Row: line, Identitas: f[0], Nama: f[1], Email: f[2], Peran: f[3]}
	if reason := checkIdentity(a.Identitas, a.Peran); reason != "" {
		return a, reason
	}
	switch n := utf8.RuneCountInString(a.Nama); {
	case n == 0:
		return a, "nama wajib diisi"
	case n > 200:
		return a, "nama maksimal 200 karakter"
	}
	if addr, err := mail.ParseAddress(a.Email); err != nil || addr.Address != a.Email {
		return a, "email tidak valid"
	}
	return a, ""
}

func checkIdentity(identitas, peran string) string {
	switch peran {
	case "mahasiswa":
		if !nrpPattern.MatchString(identitas) {
			return "NRP harus 10 digit"
		}
	case "dosen":
		if !kodeDosen.MatchString(identitas) {
			return "kode dosen harus 2–10 huruf atau angka"
		}
	case "mitra":
		if !kodeMitra.MatchString(identitas) {
			return "kode mitra harus berformat MTR-nnn"
		}
	case "koordinator":
		switch n := utf8.RuneCountInString(identitas); {
		case n == 0:
			return "identitas wajib diisi"
		case n > 50:
			return "identitas maksimal 50 karakter"
		}
	default:
		return "peran harus mahasiswa, dosen, mitra, atau koordinator"
	}
	return ""
}
