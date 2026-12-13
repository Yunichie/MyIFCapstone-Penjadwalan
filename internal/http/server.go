package http

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/config"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/penjadwalan"
)

type Pinger interface {
	PingContext(context.Context) error
}

type Server struct {
	db     *sql.DB
	cfg    config.Config
	now    clock.Source
	routes []string
	mux    *http.ServeMux
	auth   *auth.Service
	jadwal penjadwalan.Layanan
}

func New(db *sql.DB, cfg config.Config, now clock.Source) *Server {
	if now == nil {
		now = clock.Real
	}
	s := &Server{db: db, cfg: cfg, now: now, mux: http.NewServeMux(), jadwal: penjadwalan.Layanan{DB: db, Jam: cfg.WorkHours}}
	s.auth = &auth.Service{
		DB:              db,
		Issuer:          auth.Issuer{Secret: cfg.JWTSecret, Now: now},
		Limiter:         auth.NewLimiter(now),
		InitialPassword: cfg.InitialPassword,
	}
	s.mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, apperr.NotFound("Rute tidak ditemukan"))
	}))
	s.handle("GET /healthz", health(db))
	s.handle("POST /api/v1/auth/masuk", http.HandlerFunc(s.login))
	s.handle("POST /api/v1/auth/ganti-sandi", s.requireAuthForPasswordChange(s.changePassword))
	s.handle("POST /api/v1/impor/akun", s.requireAuth(s.importAccounts, "koordinator"))
	s.handle("POST /api/v1/impor/kelompok", s.requireAuth(s.importGroups, "koordinator"))
	s.handle("GET /api/v1/kelompok", s.requireAuth(s.listGroups, "koordinator"))
	s.handle("GET /api/v1/ruang", s.requireAuth(s.listRooms, "koordinator"))
	s.handle("POST /api/v1/ruang", s.requireAuth(s.createRoom, "koordinator"))
	s.handle("PATCH /api/v1/ruang/{kode}", s.requireAuth(s.patchRoom, "koordinator"))
	s.handle("GET /api/v1/ruang/{kode}/ketersediaan", s.requireAuth(s.getRoomAvailability, "koordinator"))
	s.handle("PUT /api/v1/ruang/{kode}/ketersediaan", s.requireAuth(s.putRoomAvailability, "koordinator"))
	s.handle("GET /api/v1/jenis-sidang", s.requireAuth(s.listJenisSidang, "mahasiswa", "dosen", "koordinator"))
	s.handle("PUT /api/v1/jenis-sidang/{jenis}", s.requireAuth(s.putJenisSidang, "koordinator"))
	s.handle("GET /api/v1/ketersediaan/saya", s.requireAuth(s.getMyAvailability, "dosen"))
	s.handle("PUT /api/v1/ketersediaan/saya/{jenis}", s.requireAuth(s.putMyAvailability, "dosen"))
	s.handle("GET /api/v1/ketersediaan", s.requireAuth(s.getLecturerAvailability, "koordinator"))
	s.handle("GET /api/v1/kelompok/saya/ketersediaan/{jenis}", s.requireAuth(s.getMyGroupAvailability, "mahasiswa"))
	s.handle("PUT /api/v1/kelompok/saya/ketersediaan/{jenis}", s.requireAuth(s.putMyGroupAvailability, "mahasiswa"))
	s.handle("GET /api/v1/kelompok/{kode}/ketersediaan", s.requireAuth(s.getGroupAvailability, "koordinator"))
	s.handle("POST /api/v1/jadwal", s.requireAuth(s.createSchedule, "koordinator"))
	s.handle("GET /api/v1/jadwal/slot-kosong", s.requireAuth(s.freeSlots, "koordinator"))
	s.handle("GET /api/v1/jadwal/ekspor", s.requireAuth(s.exportSchedules, "koordinator"))
	s.handle("PATCH /api/v1/jadwal/{id}", s.requireAuth(s.moveSchedule, "koordinator"))
	s.handle("POST /api/v1/jadwal/{id}/batal", s.requireAuth(s.cancelSchedule, "koordinator"))
	s.handle("GET /api/v1/jadwal/saya", s.requireAuth(s.mySchedules, "mahasiswa", "dosen"))
	s.handle("GET /api/v1/jadwal", s.requireAuth(s.listSchedules, "koordinator"))
	s.handle("GET /api/v1/kelompok/belum-terjadwal", s.requireAuth(s.unscheduledGroups, "koordinator"))
	s.handle("GET /api/v1/pengingat", s.requireAuth(s.reminders, "mahasiswa", "dosen"))
	return s
}

func (s *Server) Handler() http.Handler {
	return logRequests(recoverPanic(cors(s.cfg.CORSOrigins, s.mux)))
}

// Routes lists registered patterns (without the catch-all) for the openapi contract test.
func (s *Server) Routes() []string {
	return append([]string(nil), s.routes...)
}

func (s *Server) handle(pattern string, h http.Handler) {
	s.routes = append(s.routes, pattern)
	s.mux.Handle(pattern, h)
}

type healthBody struct {
	Status string `json:"status"`
	DB     string `json:"db"`
}

func health(p Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := p.PingContext(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, healthBody{Status: "gagal", DB: "tidak_terjangkau"})
			return
		}
		writeJSON(w, http.StatusOK, healthBody{Status: "ok", DB: "ok"})
	}
}
