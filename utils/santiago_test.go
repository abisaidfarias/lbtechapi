package utils_test

import (
	"testing"
	"time"

	"github.com/abisaidfarias/lbtechapi/utils"
)

func TestSantiagoCalendarDay(t *testing.T) {
	for in, want := range map[string]string{
		"2026-12-01T00:00:00Z": "2026-12-01", // pure calendar date
		"2026-12-01T00:00:01Z": "2026-11-30", // 21:00:01 in Chile
		"2026-12-01T01:49:15Z": "2026-11-30",
		"2026-12-01T02:59:59Z": "2026-11-30",
		"2026-12-01T03:00:00Z": "2026-12-01", // Chile midnight, summer
		"2026-06-01T03:59:59Z": "2026-05-31", // winter, -4
		"2026-06-01T04:00:00Z": "2026-06-01",
		"2026-12-01T12:00:00Z": "2026-12-01", // already normalized
		"2026-11-30T23:59:59Z": "2026-11-30",
	} {
		v, _ := time.Parse(time.RFC3339, in)
		got := utils.NormalizeCalendarDateSantiago(v)
		if got.Format(time.RFC3339) != want+"T12:00:00Z" {
			t.Errorf("%s = %s want %s", in, got, want)
		}
		if again := utils.NormalizeCalendarDateSantiago(got); !again.Equal(got) {
			t.Errorf("%s not idempotent: %s", in, again)
		}
		if day := utils.SantiagoDate(v).Format("2006-01-02"); day != want {
			t.Errorf("SantiagoDate(%s) = %s", in, day)
		}
	}
	if !utils.NormalizeCalendarDateSantiago(time.Time{}).IsZero() || utils.NormalizeOptionalCalendarDateSantiago(nil) != nil ||
		utils.OptionalDateForBSONSantiago(&time.Time{}) != nil {
		t.Error("empty dates must stay empty")
	}
}
