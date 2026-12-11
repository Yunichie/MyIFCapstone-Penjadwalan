package http

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

type loginRequest struct {
	Identitas string `json:"identitas"`
	KataSandi string `json:"kata_sandi"`
}

type loginResponse struct {
	Token           string    `json:"token"`
	Kedaluwarsa     time.Time `json:"kedaluwarsa"`
	Peran           string    `json:"peran"`
	WajibGantiSandi bool      `json:"wajib_ganti_sandi"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	res, err := s.auth.Login(r.Context(), req.Identitas, req.KataSandi, clientIP(r))
	if err != nil {
		if e, ok := apperr.As(err); ok {
			if secs, ok := e.Detail["retry_after"].(int); ok {
				w.Header().Set("Retry-After", strconv.Itoa(secs))
			}
		}
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, loginResponse{
		Token:           res.Token,
		Kedaluwarsa:     res.ExpiresAt.In(clock.WIB),
		Peran:           res.Peran,
		WajibGantiSandi: res.WajibGantiSandi,
	})
}

type changePasswordRequest struct {
	KataSandiLama string `json:"kata_sandi_lama"`
	KataSandiBaru string `json:"kata_sandi_baru"`
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var req changePasswordRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	if err := s.auth.ChangePassword(r.Context(), userFrom(r.Context()).Identitas, req.KataSandiLama, req.KataSandiBaru); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// clientIP deliberately ignores X-Forwarded-For, which any client can forge.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

type userKey struct{}

func userFrom(ctx context.Context) auth.User {
	u, _ := ctx.Value(userKey{}).(auth.User)
	return u
}

func invalidToken() *apperr.Error { return apperr.Unauthorized("Token tidak valid atau kedaluwarsa") }

// requireAuth admits any role when roles is empty. Role and the password-change
// flag come from the database, not the token, so changes apply immediately.
func (s *Server) requireAuth(h http.HandlerFunc, roles ...string) http.Handler {
	return s.authenticate(h, true, roles)
}

// requireAuthForPasswordChange is only for the endpoint that clears wajib_ganti_sandi.
func (s *Server) requireAuthForPasswordChange(h http.HandlerFunc) http.Handler {
	return s.authenticate(h, false, nil)
}

func (s *Server) authenticate(h http.HandlerFunc, blockMustChange bool, roles []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			writeError(w, r, invalidToken())
			return
		}
		u, err := s.auth.Issuer.Verify(token)
		if err != nil {
			writeError(w, r, invalidToken())
			return
		}
		a, err := store.GetAccount(r.Context(), s.db, u.Identitas)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, r, invalidToken())
			return
		}
		if err != nil {
			writeError(w, r, err)
			return
		}
		if blockMustChange && a.WajibGantiSandi {
			writeError(w, r, apperr.PasswordChangeRequired())
			return
		}
		if len(roles) > 0 && !slices.Contains(roles, a.Peran) {
			writeError(w, r, apperr.Forbidden())
			return
		}
		ctx := context.WithValue(r.Context(), userKey{}, auth.User{Identitas: a.Identitas, Peran: a.Peran})
		h(w, r.WithContext(ctx))
	})
}
