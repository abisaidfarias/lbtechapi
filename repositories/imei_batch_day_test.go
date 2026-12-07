package repositories

import (
	"testing"
	"time"
)

func TestImeiBatchDayIsChilean(t *testing.T) {
	for at, want := range map[string]string{
		"2026-12-01T01:49:00Z": "20261130", // 30/11 22:49 (summer, -3)
		"2026-12-01T02:59:59Z": "20261130",
		"2026-12-01T03:00:00Z": "20261201",
		"2026-07-01T03:30:00Z": "20260630", // winter, -4
		"2026-07-01T04:00:00Z": "20260701",
	} {
		v, _ := time.Parse(time.RFC3339, at)
		if got := ImeiBatchDay(v); got != want {
			t.Errorf("%s = %s want %s", at, got, want)
		}
	}
}
