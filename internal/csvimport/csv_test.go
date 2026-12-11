package csvimport_test

import (
	"testing"

	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/csvimport"
)

func TestNewReportFailuresNeverNil(t *testing.T) {
	r := csvimport.NewReport(2, nil)
	if r.Failed == nil || r.Processed != 2 || r.Succeeded != 0 {
		t.Fatalf("report = %+v", r)
	}
}
