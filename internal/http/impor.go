package http

import (
	"cmp"
	"database/sql"
	"errors"
	"net/http"
	"slices"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/csvimport"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

const maxCSVBody = 5 << 20

func (s *Server) importAccounts(w http.ResponseWriter, r *http.Request) {
	rows, failures, total, err := csvimport.ParseAccounts(http.MaxBytesReader(w, r.Body, maxCSVBody))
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
		ok, err := store.UpsertAccount(r.Context(), s.db, store.Akun{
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
	writeReport(w, report)
}

var errRowRejected = errors.New("row rejected")

// importGroups saves each row in its own transaction, so one bad row
// leaves no partial kelompok behind and does not undo the others.
func (s *Server) importGroups(w http.ResponseWriter, r *http.Request) {
	rows, failures, total, err := csvimport.ParseGroups(http.MaxBytesReader(w, r.Body, maxCSVBody))
	if err != nil {
		writeError(w, r, csvError(err))
		return
	}
	report := csvimport.NewReport(total, failures)
	for _, row := range rows {
		var reason string
		err := store.InTx(r.Context(), s.db, func(tx *sql.Tx) error {
			var err error
			reason, err = store.SaveGroup(r.Context(), tx, store.KelompokRecord{
				KodeKelompok: row.KodeKelompok,
				Nama:         row.Nama,
				Pembimbing:   row.Pembimbing,
				Anggota:      row.Anggota,
			}, row.ReplaceAnggota)
			if err == nil && reason != "" {
				return errRowRejected
			}
			return err
		})
		switch {
		case errors.Is(err, errRowRejected):
			report.Failed = append(report.Failed, csvimport.Failure{Row: row.Row, Reason: reason})
		case err != nil:
			writeError(w, r, err)
			return
		default:
			report.Succeeded++
		}
	}
	writeReport(w, report)
}

func writeReport(w http.ResponseWriter, report csvimport.Report) {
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
