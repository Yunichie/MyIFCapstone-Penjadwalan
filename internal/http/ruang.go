package http

import (
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

var kodeRuang = regexp.MustCompile(`^[A-Za-z0-9-]{1,20}$`)

type ruangBody struct {
	Kode      string `json:"kode"`
	Nama      string `json:"nama"`
	Kapasitas *int   `json:"kapasitas"`
	Aktif     bool   `json:"aktif"`
}

type createRuangRequest struct {
	Kode      string `json:"kode"`
	Nama      string `json:"nama"`
	Kapasitas *int   `json:"kapasitas"`
	Aktif     *bool  `json:"aktif"`
}

type patchRuangRequest struct {
	Nama      optional[string] `json:"nama"`
	Kapasitas optional[int]    `json:"kapasitas"`
	Aktif     optional[bool]   `json:"aktif"`
}

func (s *Server) listRuang(w http.ResponseWriter, r *http.Request) {
	var aktif *bool
	switch v := r.URL.Query().Get("aktif"); v {
	case "":
	case "true", "false":
		b := v == "true"
		aktif = &b
	default:
		writeError(w, r, apperr.Validation(map[string]string{"aktif": "harus true atau false"}))
		return
	}
	list, err := store.ListRuang(r.Context(), s.db, aktif)
	if err != nil {
		writeError(w, r, err)
		return
	}
	data := make([]ruangBody, len(list))
	for i, rg := range list {
		data[i] = ruangBody(rg)
	}
	writeJSON(w, http.StatusOK, struct {
		Data []ruangBody `json:"data"`
	}{data})
}

func (s *Server) createRuang(w http.ResponseWriter, r *http.Request) {
	var req createRuangRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	rg := store.RuangRecord{Kode: strings.TrimSpace(req.Kode), Nama: strings.TrimSpace(req.Nama), Kapasitas: req.Kapasitas, Aktif: true}
	if req.Aktif != nil {
		rg.Aktif = *req.Aktif
	}
	detail := map[string]string{}
	if !kodeRuang.MatchString(rg.Kode) {
		detail["kode"] = "harus 1–20 huruf, angka, atau tanda -"
	}
	checkNamaRuang(rg.Nama, detail)
	checkKapasitas(rg.Kapasitas, detail)
	if len(detail) > 0 {
		writeError(w, r, apperr.Validation(detail))
		return
	}
	err := store.CreateRuang(r.Context(), s.db, rg)
	if store.IsUniqueViolation(err) {
		err = apperr.Conflict("RUANG_SUDAH_ADA", "Kode ruang "+rg.Kode+" sudah dipakai")
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, ruangBody(rg))
}

func (s *Server) patchRuang(w http.ResponseWriter, r *http.Request) {
	var req patchRuangRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	detail := map[string]string{}
	if !req.Nama.Set && !req.Kapasitas.Set && !req.Aktif.Set {
		detail["body"] = "minimal satu field"
	}
	p := store.RuangPatch{SetKapasitas: req.Kapasitas.Set, Kapasitas: req.Kapasitas.Value, Aktif: req.Aktif.Value}
	if req.Nama.Set {
		if req.Nama.Value == nil {
			detail["nama"] = "tidak boleh null"
		} else {
			nama := strings.TrimSpace(*req.Nama.Value)
			checkNamaRuang(nama, detail)
			p.Nama = &nama
		}
	}
	if req.Aktif.Set && req.Aktif.Value == nil {
		detail["aktif"] = "tidak boleh null"
	}
	checkKapasitas(p.Kapasitas, detail)
	if len(detail) > 0 {
		writeError(w, r, apperr.Validation(detail))
		return
	}
	kode := r.PathValue("kode")
	rg, err := store.UpdateRuang(r.Context(), s.db, kode, p)
	if errors.Is(err, sql.ErrNoRows) {
		err = apperr.NotFound("Ruang " + kode + " tidak ditemukan")
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, ruangBody(rg))
}

func checkNamaRuang(nama string, detail map[string]string) {
	switch n := utf8.RuneCountInString(nama); {
	case n == 0:
		detail["nama"] = "wajib diisi"
	case n > 100:
		detail["nama"] = "maksimal 100 karakter"
	}
}

func checkKapasitas(kapasitas *int, detail map[string]string) {
	if kapasitas != nil && *kapasitas < 1 {
		detail["kapasitas"] = "minimal 1 atau null"
	}
}
