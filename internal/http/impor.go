package http

import (
	"cmp"
	"errors"
	"net/http"
	"slices"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/csvimport"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

const maxCSVBody = 5 << 20

func (s *Server) importAkun(w http.ResponseWriter, r *http.Request) {
	rows, failures, total, err := csvimport.ParseAkun(http.MaxBytesReader(w, r.Body, maxCSVBody))
	if err != nil {
		writeError(w, r, csvError(err))
		return
	}
	hash, err := auth.HashPassword(s.cfg.InitialPassword)
	if err != nil {
		writeError(w, r, err)
		return
	}
	report := csvimport.NewReport(total, failures)
	for _, row := range rows {
		ok, err := store.UpsertAkun(r.Context(), s.db, store.Akun{
			Identitas: row.Identitas,
			Peran:     row.Peran,
			Nama:      row.Nama,
			Email:     row.Email,
			HashSandi: hash,
		})
		if err != nil {
			writeError(w, r, err)
			return
		}
		if !ok {
			report.Failed = append(report.Failed, csvimport.Failure{Row: row.Row, Reason: "peran berbeda dengan akun yang sudah ada"})
			continue
		}
		report.Succeeded++
	}
	slices.SortFunc(report.Failed, func(a, b csvimport.Failure) int { return cmp.Compare(a.Row, b.Row) })
	writeJSON(w, http.StatusOK, report)
}

func csvError(err error) error {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return apperr.BadRequest("Berkas melebihi 5 MB")
	}
	return err
}
