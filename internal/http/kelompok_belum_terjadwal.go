package http

import (
	"net/http"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

// GET /api/v1/kelompok/belum-terjadwal (M6-10)
func (s *Server) unscheduledGroups(w http.ResponseWriter, r *http.Request) {
	detail := map[string]string{}
	page := intParam(r, "halaman", 1, 1, 0, detail)
	perPage := intParam(r, "per_halaman", 20, 1, 100, detail)

	jenis := r.URL.Query().Get("jenis")
	if !isJenisSidang(jenis) {
		detail["jenis"] = "harus proposal atau akhir"
	}
	if len(detail) > 0 {
		writeError(w, r, apperr.Validation(detail))
		return
	}

	list, total, err := store.ListUnscheduledGroups(r.Context(), s.db, jenis, page, perPage)
	if err != nil {
		writeError(w, r, err)
		return
	}
	data := make([]kelompokBody, len(list))
	for i, k := range list {
		data[i] = kelompokBody(k)
	}
	writeJSON(w, http.StatusOK, Page[kelompokBody]{Data: data, Halaman: page, PerHalaman: perPage, Total: total})
}
