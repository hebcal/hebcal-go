package zmanim_test

import (
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/zmanim"
)

// An offset is elapsed time: when the clocks go back during it, sunset plus
// 60 minutes is an hour later in absolute time, not 60 minutes on the wall.
// (Asia/Jerusalem leaves DST at 02:00 on 2025-10-26; the coordinates put
// sunset after 23:00 local time.)
func TestSunsetOffsetAcrossDSTChange(t *testing.T) {
	loc := zmanim.MustNewLocation("", "", 40.10233, -75.27435, 0, "Asia/Jerusalem")
	tz, _ := time.LoadLocation("Asia/Jerusalem")
	z := zmanim.MustNew(&loc, time.Date(2025, time.October, 25, 12, 0, 0, 0, tz))
	sunset := z.Sunset()
	got := z.SunsetOffset(60, true)
	if d := got.Sub(sunset); d < 59*time.Minute || d > 61*time.Minute {
		t.Errorf("SunsetOffset(60) is %v after sunset (%v -> %v)", d, sunset, got)
	}
	if s := got.Format(time.RFC3339); s != "2025-10-26T01:07:00+02:00" {
		t.Errorf("SunsetOffset(60) = %s, want 2025-10-26T01:07:00+02:00", s)
	}
}
