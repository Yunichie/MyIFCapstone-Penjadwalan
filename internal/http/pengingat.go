package http

import (
	"net/http"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/penjadwalan"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

// GET /api/v1/pengingat H-1
func (s *Server) reminders(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	dari := clock.NextWorkday(s.now())
	sampai := dari.AddDate(0, 0, 1)

	var (
		rows []store.BarisJadwal
		err  error
	)
	switch u.Peran {
	case "dosen":
		rows, err = store.LecturerReminders(r.Context(), s.db, u.Identitas, dari, sampai)
	default:
		rows, err = store.StudentReminders(r.Context(), s.db, u.Identitas, dari, sampai)
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, mySchedulesBody{Data: penjadwalan.FromRows(rows)})
}
