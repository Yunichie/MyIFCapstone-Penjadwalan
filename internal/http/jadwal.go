package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/penjadwalan"
)

func (s *Server) jadwalkan(w http.ResponseWriter, r *http.Request) {
	var b penjadwalan.JadwalBaru
	if err := decodeJSON(w, r, &b); err != nil {
		writeError(w, r, err)
		return
	}
	j, err := s.jadwal.Jadwalkan(r.Context(), b)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, j)
}

func (s *Server) pindahkan(w http.ResponseWriter, r *http.Request) {
	id, err := idJadwal(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var u penjadwalan.JadwalUbah
	if err := decodeJSON(w, r, &u); err != nil {
		writeError(w, r, err)
		return
	}
	j, err := s.jadwal.Pindahkan(r.Context(), id, u)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, j)
}

func (s *Server) batalkan(w http.ResponseWriter, r *http.Request) {
	id, err := idJadwal(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	j, err := s.jadwal.Batalkan(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, j)
}

func idJadwal(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, apperr.NotFound("Jadwal tidak ditemukan")
	}
	return id, nil
}

func (s *Server) slotKosong(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var panel []string
	if raw := q.Get("panel"); raw != "" {
		panel = strings.Split(raw, ",")
	}
	slot, err := s.jadwal.SlotKosong(r.Context(), penjadwalan.CariSlot{
		KodeKelompok: q.Get("kode_kelompok"),
		Jenis:        q.Get("jenis"),
		Tanggal:      q.Get("tanggal"),
		Panel:        panel,
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, slot)
}
