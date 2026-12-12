package http

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/penjadwalan"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

type mySchedulesBody struct {
	Data []penjadwalan.Jadwal `json:"data"`
}

// mySchedules serves GET /api/v1/jadwal/saya (M6-08).
// The identity always comes from the token; no identity parameter is accepted.
func (s *Server) mySchedules(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	jenis := r.URL.Query().Get("jenis")
	if jenis != "" && !isJenisSidang(jenis) {
		writeError(w, r, apperr.Validation(map[string]string{"jenis": "harus proposal atau akhir"}))
		return
	}

	var (
		rows []store.BarisJadwal
		err  error
	)
	switch u.Peran {
	case "dosen":
		rows, err = store.LecturerSchedules(r.Context(), s.db, u.Identitas, jenis)
	default:
		rows, err = store.StudentSchedules(r.Context(), s.db, u.Identitas, jenis)
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, mySchedulesBody{Data: penjadwalan.FromRows(rows)})
}

// listSchedules serves GET /api/v1/jadwal: the coordinator calendar per day
// (tanggal, WIB) or per room (kode_ruang), all statuses unless status is set.
func (s *Server) listSchedules(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	detail := map[string]string{}
	page := intParam(r, "halaman", 1, 1, 0, detail)
	perPage := intParam(r, "per_halaman", 20, 1, 100, detail)

	f := store.FilterJadwal{Jenis: q.Get("jenis"), KodeRuang: q.Get("kode_ruang"), Status: q.Get("status")}
	if f.Jenis != "" && !isJenisSidang(f.Jenis) {
		detail["jenis"] = "harus proposal atau akhir"
	}
	if f.Status != "" && f.Status != "terjadwal" && f.Status != "dibatalkan" {
		detail["status"] = "harus terjadwal atau dibatalkan"
	}
	if raw := q.Get("tanggal"); raw != "" {
		hari, err := time.ParseInLocation("2006-01-02", raw, clock.WIB)
		if err != nil {
			detail["tanggal"] = "harus berformat YYYY-MM-DD"
		} else {
			f.Dari = sql.NullTime{Time: hari, Valid: true}
			f.Sampai = sql.NullTime{Time: hari.AddDate(0, 0, 1), Valid: true}
		}
	}
	if len(detail) > 0 {
		writeError(w, r, apperr.Validation(detail))
		return
	}

	rows, total, err := store.ListSchedules(r.Context(), s.db, f, page, perPage)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, Page[penjadwalan.Jadwal]{
		Data: penjadwalan.FromRows(rows), Halaman: page, PerHalaman: perPage, Total: total,
	})
}
