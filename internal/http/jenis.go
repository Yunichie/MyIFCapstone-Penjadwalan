package http

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

type jenisBody struct {
	Kode           string `json:"kode"`
	JendelaMulai   string `json:"jendela_mulai"`
	JendelaSelesai string `json:"jendela_selesai"`
	DurasiMenit    int    `json:"durasi_menit"`
	PanelMin       int    `json:"panel_min"`
	PanelMaks      int    `json:"panel_maks"`
}

// Dates are decoded as strings so that a bad format is a 422 on that field
// rather than a 400 for the whole body.
type putJenisRequest struct {
	JendelaMulai   string `json:"jendela_mulai"`
	JendelaSelesai string `json:"jendela_selesai"`
	DurasiMenit    int    `json:"durasi_menit"`
	PanelMin       int    `json:"panel_min"`
	PanelMaks      int    `json:"panel_maks"`
}

func toJenisBody(j store.JenisSidangRecord) jenisBody {
	return jenisBody{
		Kode:           j.Kode,
		JendelaMulai:   j.JendelaMulai.Format(time.DateOnly),
		JendelaSelesai: j.JendelaSelesai.Format(time.DateOnly),
		DurasiMenit:    j.DurasiMenit,
		PanelMin:       j.PanelMin,
		PanelMaks:      j.PanelMaks,
	}
}

func (s *Server) listJenisSidang(w http.ResponseWriter, r *http.Request) {
	list, err := store.ListJenisSidang(r.Context(), s.db)
	if err != nil {
		writeError(w, r, err)
		return
	}
	data := make([]jenisBody, len(list))
	for i, j := range list {
		data[i] = toJenisBody(j)
	}
	writeJSON(w, http.StatusOK, struct {
		Data []jenisBody `json:"data"`
	}{data})
}

func (s *Server) putJenisSidang(w http.ResponseWriter, r *http.Request) {
	kode := r.PathValue("jenis")
	notFound := apperr.NotFound("Jenis sidang " + kode + " tidak ditemukan")
	if kode != "proposal" && kode != "akhir" {
		writeError(w, r, notFound)
		return
	}
	var req putJenisRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	j, err := req.validate(kode)
	if err != nil {
		writeError(w, r, err)
		return
	}
	err = store.InTx(r.Context(), s.db, func(tx *sql.Tx) error {
		old, err := store.LockJenisSidang(r.Context(), tx, kode)
		if errors.Is(err, sql.ErrNoRows) {
			return notFound
		}
		if err != nil {
			return err
		}
		if old.DurasiMenit != j.DurasiMenit {
			used, err := store.HasActiveSchedules(r.Context(), tx, kode)
			if err != nil {
				return err
			}
			if used {
				return apperr.Conflict("JENIS_SUDAH_DIPAKAI", "Durasi tidak boleh diubah karena sudah ada jadwal terjadwal")
			}
		}
		return store.UpdateJenisSidang(r.Context(), tx, j)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toJenisBody(j))
}

func (req putJenisRequest) validate(kode string) (store.JenisSidangRecord, error) {
	detail := map[string]string{}
	j := store.JenisSidangRecord{Kode: kode, DurasiMenit: req.DurasiMenit, PanelMin: req.PanelMin, PanelMaks: req.PanelMaks}
	var err error
	if j.JendelaMulai, err = time.Parse(time.DateOnly, req.JendelaMulai); err != nil {
		detail["jendela_mulai"] = "harus berformat YYYY-MM-DD"
	}
	if j.JendelaSelesai, err = time.Parse(time.DateOnly, req.JendelaSelesai); err != nil {
		detail["jendela_selesai"] = "harus berformat YYYY-MM-DD"
	} else if _, bad := detail["jendela_mulai"]; !bad && j.JendelaSelesai.Before(j.JendelaMulai) {
		detail["jendela_selesai"] = "tidak boleh sebelum jendela_mulai"
	}
	if j.DurasiMenit < 30 || j.DurasiMenit%30 != 0 {
		detail["durasi_menit"] = "harus kelipatan 30 dan minimal 30"
	}
	if j.PanelMin < 1 {
		detail["panel_min"] = "minimal 1"
	}
	if j.PanelMaks < j.PanelMin || j.PanelMaks < 1 {
		detail["panel_maks"] = "tidak boleh kurang dari panel_min"
	}
	if len(detail) > 0 {
		return j, apperr.Validation(detail)
	}
	return j, nil
}
