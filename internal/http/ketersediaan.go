package http

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/availability"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

type lecturerAvailabilityBody struct {
	KodeDosen string              `json:"kode_dosen"`
	Jenis     string              `json:"jenis"`
	Blok      []availability.Blok `json:"blok"`
}

type putAvailabilityRequest struct {
	Blok *[]availability.Blok `json:"blok"`
}

var errUncovered = errors.New("availability no longer covers a schedule")

func isJenisSidang(jenis string) bool { return jenis == "proposal" || jenis == "akhir" }

func (s *Server) getMyAvailability(w http.ResponseWriter, r *http.Request) {
	s.writeLecturerAvailability(w, r, userFrom(r.Context()).Identitas)
}

func (s *Server) getLecturerAvailability(w http.ResponseWriter, r *http.Request) {
	kode := r.URL.Query().Get("kode_dosen")
	if kode == "" {
		writeError(w, r, apperr.Validation(map[string]string{"kode_dosen": "wajib diisi"}))
		return
	}
	s.writeLecturerAvailability(w, r, kode)
}

func (s *Server) writeLecturerAvailability(w http.ResponseWriter, r *http.Request, kodeDosen string) {
	jenis := r.URL.Query().Get("jenis")
	if !isJenisSidang(jenis) {
		writeError(w, r, apperr.Validation(map[string]string{"jenis": "harus proposal atau akhir"}))
		return
	}
	blok, err := store.GetLecturerAvailability(r.Context(), s.db, kodeDosen, jenis)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, lecturerAvailabilityBody{KodeDosen: kodeDosen, Jenis: jenis, Blok: blok})
}

func (s *Server) putMyAvailability(w http.ResponseWriter, r *http.Request) {
	jenis := r.PathValue("jenis")
	if !isJenisSidang(jenis) {
		writeError(w, r, apperr.NotFound("Jenis sidang "+jenis+" tidak ditemukan"))
		return
	}
	var req putAvailabilityRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	if req.Blok == nil {
		writeError(w, r, apperr.Validation(map[string]string{"blok": "wajib diisi"}))
		return
	}
	js, err := store.DefenseTypeByCode(r.Context(), s.db, jenis)
	if err != nil {
		writeError(w, r, err)
		return
	}
	blok, detail := availability.Normalize(*req.Blok, s.cfg.WorkHours, &availability.Window{Start: js.JendelaMulai, End: js.JendelaSelesai})
	if detail != nil {
		writeError(w, r, apperr.Validation(detail))
		return
	}

	kodeDosen := userFrom(r.Context()).Identitas
	var usedBy int64
	err = store.InTx(r.Context(), s.db, func(tx *sql.Tx) error {
		var err error
		usedBy, err = store.ReplaceLecturerAvailability(r.Context(), tx, kodeDosen, jenis, blok)
		if err == nil && usedBy != 0 {
			return errUncovered
		}
		return err
	})
	if errors.Is(err, errUncovered) {
		err = apperr.Conflict("KETERSEDIAAN_DIPAKAI", "Waktu yang dihapus sudah dipakai jadwal sidang").With("jadwal_id", usedBy)
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, lecturerAvailabilityBody{KodeDosen: kodeDosen, Jenis: jenis, Blok: blok})
}

type roomAvailabilityBody struct {
	KodeRuang string              `json:"kode_ruang"`
	Blok      []availability.Blok `json:"blok"`
}

func roomNotFound(kode string) error { return apperr.NotFound("Ruang " + kode + " tidak ditemukan") }

func (s *Server) getRoomAvailability(w http.ResponseWriter, r *http.Request) {
	kode := r.PathValue("kode")
	_, err := store.GetRoom(r.Context(), s.db, kode)
	if errors.Is(err, sql.ErrNoRows) {
		err = roomNotFound(kode)
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	blok, err := store.GetRoomAvailability(r.Context(), s.db, kode)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, roomAvailabilityBody{KodeRuang: kode, Blok: blok})
}

func (s *Server) putRoomAvailability(w http.ResponseWriter, r *http.Request) {
	kode := r.PathValue("kode")
	var req putAvailabilityRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	if req.Blok == nil {
		writeError(w, r, apperr.Validation(map[string]string{"blok": "wajib diisi"}))
		return
	}
	blok, detail := availability.Normalize(*req.Blok, s.cfg.WorkHours, nil)
	if detail != nil {
		writeError(w, r, apperr.Validation(detail))
		return
	}

	var usedBy int64
	err := store.InTx(r.Context(), s.db, func(tx *sql.Tx) error {
		var err error
		usedBy, err = store.ReplaceRoomAvailability(r.Context(), tx, kode, blok)
		if err == nil && usedBy != 0 {
			return errUncovered
		}
		return err
	})
	switch {
	case errors.Is(err, errUncovered):
		err = apperr.Conflict("KETERSEDIAAN_DIPAKAI", "Waktu yang dihapus sudah dipakai jadwal sidang").With("jadwal_id", usedBy)
	case errors.Is(err, sql.ErrNoRows):
		err = roomNotFound(kode)
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, roomAvailabilityBody{KodeRuang: kode, Blok: blok})
}
