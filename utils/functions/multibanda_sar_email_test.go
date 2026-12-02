package functions

import (
	"strings"
	"testing"
	"time"

	"github.com/abisaidfarias/lbtechapi/utils"
)

func TestFormatMultibandaSar(t *testing.T) {
	for _, c := range []struct {
		v    float64
		ref  string
		want string
	}{{0.98, "10g", "0.98 W/Kg (over 10g)"}, {0.98, "1g", "0.98 W/Kg (over 1g)"}, {0.98, "", "0.98 W/Kg"}, {0, "10g", "—"}} {
		if got := FormatMultibandaSar(c.v, c.ref); got != c.want {
			t.Errorf("%v %q = %q", c.v, c.ref, got)
		}
	}
	for _, bad := range []string{"1G", "10", " 1g", "100g"} {
		if utils.ValidateSarReference(&bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	empty := ""
	if utils.ValidateSarReference(nil) != nil || utils.ValidateSarReference(&empty) != nil {
		t.Error("nil and empty are valid")
	}
}

func TestMultibandaEmailDatesAreChilean(t *testing.T) {
	night := time.Date(2026, 12, 1, 1, 49, 0, 0, time.UTC)
	if got := FormatMultibandaEmailDate(night); got != "30/11/2026" {
		t.Errorf("night = %s", got)
	}
	midnight := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if got := FormatMultibandaEmailDate(midnight); got != "01/12/2026" {
		t.Errorf("calendar date = %s", got)
	}
	if got := FormatMultibandaEmailInstant(midnight); got != "30/11/2026" {
		t.Errorf("instant = %s", got)
	}
}

func TestEmailButtonDoesNotWrap(t *testing.T) {
	got := string(RenderOutlookEmailButton("https://x", "View in Platform", EmailButtonColorPrimary))
	for _, want := range []string{"View&nbsp;in&nbsp;Platform</center>", ">View in Platform</a>", `nowrap="nowrap"`, `width="192"`, "white-space:nowrap"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
}

// The report PDF prints the Chilean day: issue date is an instant, the test
// date a calendar date (stored at 00:00Z or noon).
func TestMultibandaReportDatesAreChilean(t *testing.T) {
	test := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	if got := BuildMultibandaReportFileName("Y29", "SW1", test); got != "Y29 - SW1 - 30-11-2026.pdf" {
		t.Errorf("file name %q", got)
	}
	if got := BuildMultibandaReportFileName("Y29", "SW1", time.Date(2026, 12, 1, 1, 49, 0, 0, time.UTC)); got != "Y29 - SW1 - 30-11-2026.pdf" {
		t.Errorf("file name instant %q", got)
	}
}
