package http

import (
	"net/http"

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
