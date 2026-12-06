package hebcal_test

import (
	"errors"
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/hebcal"
	"github.com/hebcal/hebcal-go/zmanim"
	"github.com/stretchr/testify/assert"
)

// HebrewCalendar's option errors are exported values: each matches itself
// and its kind with errors.Is, and keeps its message.
func TestOptionErrors(t *testing.T) {
	chicago := zmanim.LookupCity("Chicago")
	tests := []struct {
		name string
		opts hebcal.Options
		want error
		kind error
		msg  string
	}{
		{"candles", hebcal.Options{CandleLighting: true}, hebcal.ErrCandleLightingLocation,
			hebcal.ErrLocationRequired, "opts.CandleLighting requires opts.Location"},
		{"kiddush levana", hebcal.Options{KiddushLevanaMaharil: true}, hebcal.ErrKiddushLevanaLocation,
			hebcal.ErrLocationRequired, "opts.KiddushLevanaMaharil requires opts.Location"},
		{"sunrise", hebcal.Options{SunriseSunset: true}, hebcal.ErrSunriseSunsetLocation,
			hebcal.ErrLocationRequired, "opts.SunriseSunset requires opts.Location"},
		{"zmanim", hebcal.Options{DailyZmanim: true}, hebcal.ErrDailyZmanimLocation,
			hebcal.ErrLocationRequired, "opts.DailyZmanim requires opts.Location"},
		{"havdalah", hebcal.Options{CandleLighting: true, Location: chicago, HavdalahMins: 50, HavdalahDeg: 8.5},
			hebcal.ErrHavdalahMinsAndDeg, hebcal.ErrMutuallyExclusive,
			"opts.HavdalahMins and opts.HavdalahDeg are mutually exclusive"},
		{"fast start", hebcal.Options{CandleLighting: true, Location: chicago, FastStartMins: 72, FastStartDeg: 16.1},
			hebcal.ErrFastStartMinsAndDeg, hebcal.ErrMutuallyExclusive,
			"opts.FastStartMins and opts.FastStartDeg are mutually exclusive"},
		{"fast end", hebcal.Options{CandleLighting: true, Location: chicago, FastEndMins: 20, FastEndDeg: 7.083},
			hebcal.ErrFastEndMinsAndDeg, hebcal.ErrMutuallyExclusive,
			"opts.FastEndMins and opts.FastEndDeg are mutually exclusive"},
		{"tisha bav", hebcal.Options{CandleLighting: true, Location: chicago, TishaBavEndMins: 20, TishaBavEndDeg: 6.45},
			hebcal.ErrTishaBavEndMinsAndDeg, hebcal.ErrMutuallyExclusive,
			"opts.TishaBavEndMins and opts.TishaBavEndDeg are mutually exclusive"},
		{"start without end", hebcal.Options{Start: hdate.MustNew(5786, hdate.Tishrei, 1)},
			hebcal.ErrStartRequiresEnd, nil, "opts.Start requires opts.End"},
		{"hebrew year", hebcal.Options{Year: -5, IsHebrewYear: true},
			hebcal.ErrInvalidHebrewYear, nil, "invalid Hebrew year"},
	}
	for _, tt := range tests {
		opts := tt.opts
		_, err := hebcal.HebrewCalendar(&opts)
		if assert.Error(t, err, tt.name) {
			assert.True(t, errors.Is(err, tt.want), tt.name)
			assert.Equal(t, tt.msg, err.Error(), tt.name)
			if tt.kind != nil {
				assert.True(t, errors.Is(err, tt.kind), tt.name)
			}
			assert.False(t, errors.Is(err, zmanim.ErrTimeZone), tt.name)
		}
	}
	assert.False(t, errors.Is(hebcal.ErrCandleLightingLocation, hebcal.ErrMutuallyExclusive))
	assert.False(t, errors.Is(hebcal.ErrHavdalahMinsAndDeg, hebcal.ErrLocationRequired))
}

// A location that cannot be used is an error, not a panic, and only when
// the calendar needs times from it.
func TestUnusableLocation(t *testing.T) {
	badZone := &zmanim.Location{Name: "Nowhere", Latitude: 40, Longitude: -74, TimeZoneID: "Mars/Olympus_Mons"}
	_, err := hebcal.HebrewCalendar(&hebcal.Options{Year: 2026, CandleLighting: true, Location: badZone})
	assert.True(t, errors.Is(err, zmanim.ErrTimeZone), "%v", err)

	badLat := &zmanim.Location{Name: "Nowhere", Latitude: 140, Longitude: -74, TimeZoneID: "America/New_York"}
	_, err = hebcal.HebrewCalendar(&hebcal.Options{Year: 2026, SunriseSunset: true, Location: badLat})
	assert.True(t, errors.Is(err, zmanim.ErrLatitude), "%v", err)

	// With no times asked for, the location only picks the clock format.
	_, err = hebcal.HebrewCalendar(&hebcal.Options{Year: 2026, Location: badZone})
	assert.NoError(t, err)

	_, err = hebcal.IsAssurBemelacha(hdate.MustNew(5786, hdate.Tishrei, 1).Gregorian(), badZone, false, false)
	assert.True(t, errors.Is(err, zmanim.ErrTimeZone), "%v", err)
}

// Input that used to panic part-way through the calendar is an error.
func TestRangeErrors(t *testing.T) {
	_, err := hebcal.HebrewCalendar(&hebcal.Options{Year: 2026, Month: 13})
	assert.True(t, errors.Is(err, hebcal.ErrInvalidMonth), "%v", err)
	_, err = hebcal.HebrewCalendar(&hebcal.Options{Year: 2026, Month: -1})
	assert.True(t, errors.Is(err, hebcal.ErrInvalidMonth), "%v", err)

	// The Gregorian year -3761 begins before 1 Tishrei of Hebrew year 1.
	for _, year := range []int{-3761, -3762, -5000} {
		_, err = hebcal.HebrewCalendar(&hebcal.Options{Year: year, Sedrot: true, Omer: true})
		assert.True(t, errors.Is(err, hebcal.ErrBeforeHebrewEpoch), "year %d: %v", year, err)
	}
	// The first years that have Hebrew dates throughout still work.
	events, err := hebcal.HebrewCalendar(&hebcal.Options{Year: -3760, Sedrot: true, Omer: true, Molad: true})
	assert.NoError(t, err)
	assert.NotEmpty(t, events)
	events, err = hebcal.HebrewCalendar(&hebcal.Options{Year: 1, IsHebrewYear: true, Sedrot: true, Omer: true, Molad: true})
	assert.NoError(t, err)
	assert.NotEmpty(t, events)
}

// The last supported years work through their last day; one more is an
// error, never a wrapped date.
func TestMaxYearRange(t *testing.T) {
	for _, opts := range []hebcal.Options{
		{Year: 9999, Sedrot: true, Omer: true, Molad: true},
		{Year: 10000, Sedrot: true, Omer: true},
		{Year: greg.MaxYear, Molad: true},
		{Year: greg.MaxYear, NoJulian: true},
		{Year: greg.MaxYear, Month: time.December},
		{Year: hdate.MaxYear, IsHebrewYear: true, Sedrot: true, Omer: true, Molad: true, ShabbatMevarchim: true, YomKippurKatan: true},
		{Year: greg.MaxYear - 9, NumYears: 10},
		{Year: hdate.MaxYear - 1, IsHebrewYear: true, NumYears: 2},
		{Start: hdate.MustNew(hdate.MaxYear, hdate.Av, 1), End: hdate.MustNew(hdate.MaxYear, hdate.Elul, 29), AddHebrewDates: true},
	} {
		opts := opts
		events, err := hebcal.HebrewCalendar(&opts)
		if !assert.NoError(t, err, "%+v", opts) || !assert.NotEmpty(t, events) {
			continue
		}
		last := events[len(events)-1].Date()
		if opts.IsHebrewYear || opts.Start != (hdate.HDate{}) {
			assert.Equal(t, hdate.MaxYear, last.Year(), "%+v", opts)
		} else {
			gy, _, _ := last.Greg()
			want := opts.Year + opts.NumYears - 1
			if opts.NumYears == 0 {
				want = opts.Year
			}
			assert.Equal(t, want, gy, "%+v", opts)
		}
	}
	// 29 Elul 32767, the last day, is the last Hebrew date event
	events, err := hebcal.HebrewCalendar(&hebcal.Options{Year: hdate.MaxYear, IsHebrewYear: true, AddHebrewDates: true})
	assert.NoError(t, err)
	assert.Equal(t, "29 Elul 32767", events[len(events)-1].Date().String())

	for _, opts := range []hebcal.Options{
		{Year: greg.MaxYear + 1},
		{Year: greg.MaxYear + 1, NoJulian: true},
		{Year: greg.MaxYear + 1, Month: time.January},
		{Year: 1 << 40},
		{Year: greg.MaxYear, NumYears: 2},
		{Year: hdate.MaxYear + 1, IsHebrewYear: true},
		{Year: hdate.MaxYear, IsHebrewYear: true, NumYears: 2},
		{Year: 1 << 40, IsHebrewYear: true},
	} {
		opts := opts
		_, err := hebcal.HebrewCalendar(&opts)
		assert.True(t, errors.Is(err, hebcal.ErrAfterHebrewMaxYear), "%+v: %v", opts, err)
	}
}

// A yahrzeit or a time the Hebrew calendar cannot hold is an error rather
// than a panic.
func TestOutOfRangeDates(t *testing.T) {
	_, err := hebcal.HebrewCalendar(&hebcal.Options{Year: 2026, Yahrzeits: []hebcal.UserYahrzeit{
		{Name: "far future", Date: time.Date(29008, time.January, 26, 0, 0, 0, 0, time.UTC)},
	}})
	assert.True(t, errors.Is(err, hdate.ErrOutOfRange), "%v", err)

	loc := zmanim.LookupCity("New York")
	_, err = hebcal.IsAssurBemelacha(time.Date(29008, time.January, 26, 12, 0, 0, 0, time.UTC), loc, false, false)
	assert.True(t, errors.Is(err, hdate.ErrOutOfRange), "%v", err)
}
