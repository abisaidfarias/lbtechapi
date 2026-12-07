package utils

import (
	"time"

	// Embedded zone data: the Chilean offset changes during the year and the
	// host may not ship a zoneinfo database.
	_ "time/tzdata"
)

var santiagoLocation = func() *time.Location {
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		return time.FixedZone("CLT", -3*60*60)
	}
	return loc
}()

// SantiagoLocation returns America/Santiago.
func SantiagoLocation() *time.Location { return santiagoLocation }

// SantiagoDate returns value placed on its Chilean calendar day. A time at
// exactly 00:00:00 UTC is a pure calendar date (no real instant behind it), so
// it keeps its UTC day instead of moving one day back.
func SantiagoDate(value time.Time) time.Time {
	utc := value.UTC()
	if utc.Equal(time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)) {
		return utc
	}
	return value.In(santiagoLocation)
}

// NormalizeCalendarDateSantiago stores the Chilean calendar day at noon UTC.
// Multi-band only: Shipment Control keeps NormalizeCalendarDateUTC.
func NormalizeCalendarDateSantiago(value time.Time) time.Time {
	if value.IsZero() {
		return value
	}
	year, month, day := SantiagoDate(value).Date()
	return time.Date(year, month, day, 12, 0, 0, 0, time.UTC)
}

// NormalizeOptionalCalendarDateSantiago is NormalizeCalendarDateSantiago for
// optional dates; nil and zero become nil.
func NormalizeOptionalCalendarDateSantiago(value *time.Time) *time.Time {
	if value == nil || value.IsZero() {
		return nil
	}
	normalized := NormalizeCalendarDateSantiago(*value)
	return &normalized
}

// OptionalDateForBSONSantiago is OptionalDateForBSON with the Chilean day.
func OptionalDateForBSONSantiago(value *time.Time) interface{} {
	if value == nil || value.IsZero() {
		return nil
	}
	return NormalizeCalendarDateSantiago(*value)
}
