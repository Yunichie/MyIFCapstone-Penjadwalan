package csvimport

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/apperr"
)

type Failure struct {
	Row    int    `json:"baris"`
	Reason string `json:"alasan"`
}

type Report struct {
	Processed int       `json:"diproses"`
	Succeeded int       `json:"berhasil"`
	Failed    []Failure `json:"gagal"`
}

func NewReport(processed int, failures []Failure) Report {
	if failures == nil {
		failures = []Failure{}
	}
	return Report{Processed: processed, Failed: failures}
}

// readRecords calls handle for every well-formed record; a non-empty return
// value is recorded as that line's failure.
func readRecords(cr *csv.Reader, handle func(line int, rec []string) string) (failures []Failure, total int, err error) {
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return failures, total, nil
		}
		total++
		var pe *csv.ParseError
		if errors.As(err, &pe) {
			failures = append(failures, Failure{Row: pe.StartLine, Reason: "format CSV tidak valid"})
			continue
		}
		if err != nil {
			return nil, 0, fmt.Errorf("read csv: %w", err)
		}
		line, _ := cr.FieldPos(0)
		if reason := handle(line, rec); reason != "" {
			failures = append(failures, Failure{Row: line, Reason: reason})
		}
	}
}

// newReader skips a UTF-8 BOM and returns the header that the file matched.
func newReader(r io.Reader, headers ...[]string) (*csv.Reader, []string, error) {
	br := bufio.NewReader(r)
	if b, err := br.Peek(3); err == nil && bytes.Equal(b, []byte{0xEF, 0xBB, 0xBF}) {
		br.Discard(3)
	}
	cr := csv.NewReader(br)
	cr.FieldsPerRecord = -1
	got, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, nil, apperr.BadRequest("Berkas CSV kosong")
	}
	var pe *csv.ParseError
	if err != nil && !errors.As(err, &pe) {
		return nil, nil, fmt.Errorf("read csv: %w", err)
	}
	if err == nil {
		for _, h := range headers {
			if slices.Equal(trimAll(got), h) {
				return cr, h, nil
			}
		}
	}
	want := make([]string, len(headers))
	for i, h := range headers {
		want[i] = strings.Join(h, ",")
	}
	return nil, nil, apperr.BadRequest("Baris judul harus " + strings.Join(want, " atau "))
}

func trimAll(rec []string) []string {
	out := make([]string, len(rec))
	for i, v := range rec {
		out[i] = strings.TrimSpace(v)
	}
	return out
}
