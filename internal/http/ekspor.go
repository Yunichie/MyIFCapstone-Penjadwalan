package http

import (
	"log"
	"net/http"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/csvexport"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

func (s *Server) exportSchedules(w http.ResponseWriter, r *http.Request) {
	jenis := r.URL.Query().Get("jenis")
	if !isJenisSidang(jenis) {
		writeError(w, r, apperr.Validation(map[string]string{"jenis": "harus proposal atau akhir"}))
		return
	}
	rows, err := store.ExportSchedules(r.Context(), s.db, jenis)
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="jadwal-`+jenis+`.csv"`)
	if err := csvexport.WriteSchedules(w, rows); err != nil {
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	}
}
