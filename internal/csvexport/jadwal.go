package csvexport

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/store"
)

var scheduleHeader = []string{"id", "kode_kelompok", "nama_kelompok", "jenis", "kode_ruang", "mulai", "selesai", "panel", "status"}

func WriteSchedules(w io.Writer, rows []store.BarisJadwal) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(scheduleHeader); err != nil {
		return err
	}
	for _, b := range rows {
		err := cw.Write([]string{
			strconv.FormatInt(b.ID, 10),
			SafeCell(b.KodeKelompok),
			SafeCell(b.NamaKelompok),
			b.Jenis,
			SafeCell(b.KodeRuang),
			b.Mulai.In(clock.WIB).Format(time.RFC3339),
			b.Selesai.In(clock.WIB).Format(time.RFC3339),
			SafeCell(strings.Join(b.Panel, ";")),
			b.Status,
		})
		if err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func SafeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}
