package http

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
)

const maxBody = 1 << 20

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return apperr.BadRequest("Body melebihi 1 MB")
		}
		return apperr.BadRequest("JSON tidak valid")
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return apperr.BadRequest("Body harus berisi satu objek JSON")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

type errorBody struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Kode   string         `json:"kode"`
	Pesan  string         `json:"pesan"`
	Detail map[string]any `json:"detail,omitempty"`
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	e, ok := apperr.As(err)
	if !ok {
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		e = apperr.New(http.StatusInternalServerError, "KESALAHAN_INTERNAL", "Terjadi kesalahan pada server")
	}
	writeJSON(w, e.Status, errorBody{errorPayload{Kode: e.Code, Pesan: e.Message, Detail: e.Detail}})
}

// optional tells a field that was left out (Set false) apart from an explicit
// null (Set true, Value nil), which PATCH bodies need.
type optional[T any] struct {
	Set   bool
	Value *T
}

func (o *optional[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if string(b) == "null" {
		o.Value = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	o.Value = &v
	return nil
}
