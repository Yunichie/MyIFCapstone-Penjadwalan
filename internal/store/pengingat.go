package store

import (
	"context"
	"time"
)

const pilihPengingat = kolomJadwal + `
WHERE j.status = 'terjadwal'
  AND lower(j.rentang) >= $2
  AND lower(j.rentang) < $3
  AND `

func LecturerReminders(ctx context.Context, q Querier, kodeDosen string, dari, sampai time.Time) ([]BarisJadwal, error) {
	return reminders(ctx, q, pilihPengingat+milikDosen+urutJadwalSaya, kodeDosen, dari, sampai)
}

func StudentReminders(ctx context.Context, q Querier, nrp string, dari, sampai time.Time) ([]BarisJadwal, error) {
	return reminders(ctx, q, pilihPengingat+milikMahasiswa+urutJadwalSaya, nrp, dari, sampai)
}

func reminders(ctx context.Context, q Querier, query, identitas string, dari, sampai time.Time) ([]BarisJadwal, error) {
	rows, err := q.QueryContext(ctx, query, identitas, dari, sampai)
	if err != nil {
		return nil, err
	}
	return scanSchedules(rows)
}
