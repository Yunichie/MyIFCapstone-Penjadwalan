package http

import (
	"context"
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

type roomAvailabilityBody struct {
	KodeRuang string              `json:"kode_ruang"`
	Blok      []availability.Blok `json:"blok"`
}

type groupAvailabilityBody struct {
	KodeKelompok string              `json:"kode_kelompok"`
	Jenis        string              `json:"jenis"`
	Blok         []availability.Blok `json:"blok"`
}

type putAvailabilityRequest struct {
	Blok *[]availability.Blok `json:"blok"`
}

var errUncovered = errors.New("availability no longer covers a schedule")

func isJenisSidang(jenis string) bool { return jenis == "proposal" || jenis == "akhir" }

func jenisQuery(r *http.Request) (string, error) {
	jenis := r.URL.Query().Get("jenis")
	if !isJenisSidang(jenis) {
		return "", apperr.Validation(map[string]string{"jenis": "harus proposal atau akhir"})
	}
	return jenis, nil
}

func jenisPath(r *http.Request) (string, error) {
	jenis := r.PathValue("jenis")
	if !isJenisSidang(jenis) {
		return "", apperr.NotFound("Jenis sidang " + jenis + " tidak ditemukan")
	}
	return jenis, nil
}

func (s *Server) decodeBlocks(w http.ResponseWriter, r *http.Request, window *availability.Window) ([]availability.Blok, error) {
	var req putAvailabilityRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return nil, err
	}
	if req.Blok == nil {
		return nil, apperr.Validation(map[string]string{"blok": "wajib diisi"})
	}
	blok, detail := availability.Normalize(*req.Blok, s.cfg.WorkHours, window)
	if detail != nil {
		return nil, apperr.Validation(detail)
	}
	return blok, nil
}

func (s *Server) decodeJenisBlocks(w http.ResponseWriter, r *http.Request) (string, []availability.Blok, error) {
	jenis, err := jenisPath(r)
	if err != nil {
		return "", nil, err
	}
	js, err := store.DefenseTypeByCode(r.Context(), s.db, jenis)
	if err != nil {
		return "", nil, err
	}
	blok, err := s.decodeBlocks(w, r, &availability.Window{Start: js.JendelaMulai, End: js.JendelaSelesai})
	return jenis, blok, err
}

func (s *Server) replaceAvailability(ctx context.Context, replace func(tx *sql.Tx) (int64, error)) error {
	var usedBy int64
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		var err error
		usedBy, err = replace(tx)
		if err == nil && usedBy != 0 {
			return errUncovered
		}
		return err
	})
	if errors.Is(err, errUncovered) {
		return apperr.Conflict("KETERSEDIAAN_DIPAKAI", "Waktu yang dihapus sudah dipakai jadwal sidang").With("jadwal_id", usedBy)
	}
	return err
}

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
	jenis, err := jenisQuery(r)
	if err != nil {
		writeError(w, r, err)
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
	jenis, blok, err := s.decodeJenisBlocks(w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	kodeDosen := userFrom(r.Context()).Identitas
	err = s.replaceAvailability(r.Context(), func(tx *sql.Tx) (int64, error) {
		return store.ReplaceLecturerAvailability(r.Context(), tx, kodeDosen, jenis, blok)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, lecturerAvailabilityBody{KodeDosen: kodeDosen, Jenis: jenis, Blok: blok})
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
	blok, err := s.decodeBlocks(w, r, nil)
	if err != nil {
		writeError(w, r, err)
		return
	}
	err = s.replaceAvailability(r.Context(), func(tx *sql.Tx) (int64, error) {
		return store.ReplaceRoomAvailability(r.Context(), tx, kode, blok)
	})
	if errors.Is(err, sql.ErrNoRows) {
		err = roomNotFound(kode)
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, roomAvailabilityBody{KodeRuang: kode, Blok: blok})
}

func (s *Server) myGroup(r *http.Request) (string, error) {
	kode, err := store.GroupOfStudent(r.Context(), s.db, userFrom(r.Context()).Identitas)
	if errors.Is(err, sql.ErrNoRows) {
		return "", apperr.Forbidden()
	}
	return kode, err
}

func (s *Server) writeGroupAvailability(w http.ResponseWriter, r *http.Request, kode, jenis string) {
	blok, err := store.GetGroupAvailability(r.Context(), s.db, kode, jenis)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, groupAvailabilityBody{KodeKelompok: kode, Jenis: jenis, Blok: blok})
}

func (s *Server) getMyGroupAvailability(w http.ResponseWriter, r *http.Request) {
	jenis, err := jenisPath(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	kode, err := s.myGroup(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	s.writeGroupAvailability(w, r, kode, jenis)
}

func (s *Server) putMyGroupAvailability(w http.ResponseWriter, r *http.Request) {
	kode, err := s.myGroup(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	jenis, blok, err := s.decodeJenisBlocks(w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	err = s.replaceAvailability(r.Context(), func(tx *sql.Tx) (int64, error) {
		return store.ReplaceGroupAvailability(r.Context(), tx, kode, jenis, blok)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, groupAvailabilityBody{KodeKelompok: kode, Jenis: jenis, Blok: blok})
}

func (s *Server) getGroupAvailability(w http.ResponseWriter, r *http.Request) {
	kode := r.PathValue("kode")
	jenis, err := jenisQuery(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	_, err = store.GroupByCode(r.Context(), s.db, kode)
	if errors.Is(err, sql.ErrNoRows) {
		err = apperr.NotFound("Kelompok " + kode + " tidak ditemukan")
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	s.writeGroupAvailability(w, r, kode, jenis)
}
