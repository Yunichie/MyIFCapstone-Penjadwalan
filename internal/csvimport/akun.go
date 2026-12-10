package csvimport

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
)

type Failure struct {
	Row    int    `json:"baris"`
	Reason string `json:"alasan"`
}

type Report struct {
	Processed int       `json:"diproses"`
	Succeeded int       `json:"berhasil"`
	Failed    []Failure `json:"gagal"`
}

func NewReport(processed int, failures []Failure) Report {
	if failures == nil {
		failures = []Failure{}
	}
	return Report{Processed: processed, Failed: failures}
}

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

// ParseAkun keeps going past bad rows: they land in the failures with their
// file line number, and total counts every data record seen.
func ParseAkun(r io.Reader) (rows []AkunRow, failures []Failure, total int, err error) {
	cr, err := newReader(r, akunHeader)
	if err != nil {
		return nil, nil, 0, err
	}
	seen := map[string]bool{}
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return rows, failures, total, nil
		}
		total++
		var pe *csv.ParseError
		if errors.As(err, &pe) {
			failures = append(failures, Failure{Row: pe.StartLine, Reason: "format CSV tidak valid"})
			continue
		}
		if err != nil {
			return nil, nil, 0, fmt.Errorf("read csv: %w", err)
		}
		line, _ := cr.FieldPos(0)
		row, reason := akunFromRecord(line, rec)
		if reason == "" && seen[row.Identitas] {
			reason = "identitas ganda dalam berkas"
		}
		if reason != "" {
			failures = append(failures, Failure{Row: line, Reason: reason})
			continue
		}
		seen[row.Identitas] = true
		rows = append(rows, row)
	}
}

func newReader(r io.Reader, header []string) (*csv.Reader, error) {
	br := bufio.NewReader(r)
	if b, err := br.Peek(3); err == nil && bytes.Equal(b, []byte{0xEF, 0xBB, 0xBF}) {
		br.Discard(3)
	}
	cr := csv.NewReader(br)
	cr.FieldsPerRecord = -1
	got, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, apperr.BadRequest("Berkas CSV kosong")
	}
	var pe *csv.ParseError
	if err != nil && !errors.As(err, &pe) {
		return nil, fmt.Errorf("read csv: %w", err)
	}
	if err != nil || !slices.Equal(trimAll(got), header) {
		return nil, apperr.BadRequest("Baris judul harus " + strings.Join(header, ","))
	}
	return cr, nil
}

func trimAll(rec []string) []string {
	out := make([]string, len(rec))
	for i, v := range rec {
		out[i] = strings.TrimSpace(v)
	}
	return out
}

func akunFromRecord(line int, rec []string) (AkunRow, string) {
	if len(rec) != len(akunHeader) {
		return AkunRow{}, fmt.Sprintf("jumlah kolom harus %d", len(akunHeader))
	}
	f := trimAll(rec)
	a := AkunRow{Row: line, Identitas: f[0], Nama: f[1], Email: f[2], Peran: f[3]}
	if reason := checkIdentitas(a.Identitas, a.Peran); reason != "" {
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

func checkIdentitas(identitas, peran string) string {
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
