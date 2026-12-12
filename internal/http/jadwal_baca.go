package http

import (
	"net/http"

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

	data := make([]penjadwalan.Jadwal, len(rows))
	for i, row := range rows {
		data[i] = scheduleFromRow(row)
	}
	writeJSON(w, http.StatusOK, mySchedulesBody{Data: data})
}

// scheduleFromRow maps a store row to the openapi Jadwal schema (times in WIB).
func scheduleFromRow(b store.BarisJadwal) penjadwalan.Jadwal {
	return penjadwalan.Jadwal{
		ID:           b.ID,
		KodeKelompok: b.KodeKelompok,
		NamaKelompok: b.NamaKelompok,
		Jenis:        b.Jenis,
		KodeRuang:    b.KodeRuang,
		Mulai:        b.Mulai.In(clock.WIB),
		Selesai:      b.Selesai.In(clock.WIB),
		Panel:        b.Panel,
		Status:       b.Status,
		DibuatPada:   b.DibuatPada.In(clock.WIB),
		DiubahPada:   b.DiubahPada.In(clock.WIB),
	}
}
