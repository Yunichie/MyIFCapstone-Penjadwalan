package http

import (
	"net/http"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

type kelompokBody struct {
	KodeKelompok string   `json:"kode_kelompok"`
	Nama         string   `json:"nama"`
	Pembimbing   string   `json:"pembimbing"`
	Anggota      []string `json:"anggota"`
}

func (s *Server) listKelompok(w http.ResponseWriter, r *http.Request) {
	page, perPage, err := readPage(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	list, total, err := store.ListKelompok(r.Context(), s.db, page, perPage)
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
