package csvimport

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// ReplaceAnggota is false when the file has no anggota column, so existing
// members are left as they are.
type KelompokRow struct {
	Row            int
	KodeKelompok   string
	Nama           string
	Pembimbing     string
	Anggota        []string
	ReplaceAnggota bool
}

var (
	kelompokHeader        = []string{"kode_kelompok", "nama", "pembimbing"}
	kelompokAnggotaHeader = []string{"kode_kelompok", "nama", "pembimbing", "anggota"}
	kodeKelompok          = regexp.MustCompile(`^CP-[0-9]{4}-[0-9]-[0-9]{2}$`)
)

func ParseKelompok(r io.Reader) (rows []KelompokRow, failures []Failure, total int, err error) {
	cr, header, err := newReader(r, kelompokHeader, kelompokAnggotaHeader)
	if err != nil {
		return nil, nil, 0, err
	}
	seen := map[string]bool{}
	failures, total, err = readRecords(cr, func(line int, rec []string) string {
		row, reason := kelompokFromRecord(line, rec, len(header))
		if reason == "" && seen[row.KodeKelompok] {
			reason = "kode kelompok ganda dalam berkas"
		}
		if reason == "" {
			seen[row.KodeKelompok] = true
			rows = append(rows, row)
		}
		return reason
	})
	if err != nil {
		return nil, nil, 0, err
	}
	return rows, failures, total, nil
}

func kelompokFromRecord(line int, rec []string, columns int) (KelompokRow, string) {
	if len(rec) != columns {
		return KelompokRow{}, fmt.Sprintf("jumlah kolom harus %d", columns)
	}
	f := trimAll(rec)
	k := KelompokRow{Row: line, KodeKelompok: f[0], Nama: f[1], Pembimbing: f[2]}
	if !kodeKelompok.MatchString(k.KodeKelompok) {
		return k, "kode kelompok harus berformat CP-YYYY-n-nn"
	}
	switch n := utf8.RuneCountInString(k.Nama); {
	case n == 0:
		return k, "nama wajib diisi"
	case n > 200:
		return k, "nama maksimal 200 karakter"
	}
	if !kodeDosen.MatchString(k.Pembimbing) {
		return k, "kode pembimbing harus 2–10 huruf atau angka"
	}
	if columns == len(kelompokAnggotaHeader) {
		k.ReplaceAnggota = true
		k.Anggota = []string{}
		for nrp := range strings.SplitSeq(f[3], ";") {
			nrp = strings.TrimSpace(nrp)
			if nrp == "" {
				continue
			}
			if !nrpPattern.MatchString(nrp) {
				return k, "anggota " + nrp + " bukan NRP 10 digit"
			}
			k.Anggota = append(k.Anggota, nrp)
		}
		slices.Sort(k.Anggota)
		k.Anggota = slices.Compact(k.Anggota)
	}
	return k, ""
}
