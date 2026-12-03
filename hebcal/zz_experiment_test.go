package hebcal

import (
	"fmt"
	"math/rand"
	"reflect"
	"runtime"
	"testing"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/zmanim"
)

func expOpts(year int, il, candles bool) *Options {
	o := &Options{Year: year, Sedrot: true, Omer: true, Yizkor: true, ShabbatMevarchim: true,
		AddHebrewDatesForEvents: true, IL: il}
	if candles {
		loc := zmanim.MustNewLocation("Boston", "US", 42.35843, -71.05977, 0, "America/New_York")
		if il {
			loc = zmanim.MustNewLocation("Jerusalem", "IL", 31.76904, 35.21633, 754, "Asia/Jerusalem")
		}
		o.CandleLighting = true
		o.Location = &loc
	}
	return o
}

func render(evs []event.CalEvent) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = fmt.Sprintf("%v|%s|%s|%v|%s", e.Date(), e.Desc(), e.Render("en"), e.Flags(), e.URL())
	}
	return out
}

func TestExperimentModesAgree(t *testing.T) {
	defer func(m int) { holidayLookupMode = m }(holidayLookupMode)
	years := []int{1900, 1999, 2000, 2024, 2025, 2026, 2027, 2033, 2100, 2500}
	for _, y := range years {
		for _, il := range []bool{false, true} {
			for _, c := range []bool{false, true} {
				holidayLookupMode = modeLinear
				base, _ := HebrewCalendar(expOpts(y, il, c))
				want := render(base)
				for _, m := range []int{modePerReqMap, modeCachedMap, modeCachedDense, modeLRUDense} {
					holidayLookupMode = m
					lruCapacity = 2
					got, _ := HebrewCalendar(expOpts(y, il, c))
					if !reflect.DeepEqual(want, render(got)) {
						t.Fatalf("mode %d differs for %d il=%v candles=%v", m, y, il, c)
					}
				}
			}
		}
	}
	// multi-year range
	holidayLookupMode = modeLinear
	o := expOpts(1990, false, true)
	o.NumYears = 30
	base, _ := HebrewCalendar(o)
	for _, m := range []int{modePerReqMap, modeCachedMap, modeCachedDense, modeLRUDense} {
		holidayLookupMode = m
		got, _ := HebrewCalendar(o)
		if !reflect.DeepEqual(render(base), render(got)) {
			t.Fatalf("mode %d differs on 30-year range", m)
		}
	}
}

var modeNames = []string{"0-linear", "1-perReqMap", "2-cachedMap", "3-cachedDense", "4-lruDense64"}

func benchModes(b *testing.B, fn func(b *testing.B)) {
	for m, name := range modeNames {
		b.Run(name, func(b *testing.B) {
			holidayLookupMode = m
			lruCapacity = 64
			defer func() { holidayLookupMode = modeLinear }()
			fn(b)
		})
	}
}

// Typical user: one Gregorian year, holidays only (hebcal.com /holidays).
func BenchmarkExpOneYearHolidays(b *testing.B) {
	benchModes(b, func(b *testing.B) {
		o := expOpts(2026, false, false)
		HebrewCalendar(o)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			HebrewCalendar(o)
		}
	})
}

// Typical user: one year with candle-lighting (shabbat/holiday calendar feed).
func BenchmarkExpOneYearCandles(b *testing.B) {
	benchModes(b, func(b *testing.B) {
		o := expOpts(2026, false, true)
		HebrewCalendar(o)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			HebrewCalendar(o)
		}
	})
}

// Single month (e.g. a month view): index-building cost is amortized over 30 days.
func BenchmarkExpOneMonthHolidays(b *testing.B) {
	benchModes(b, func(b *testing.B) {
		o := expOpts(2026, false, false)
		o.Month = 4
		HebrewCalendar(o)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			HebrewCalendar(o)
		}
	})
}

// Robot: one request for 100 years (warm caches).
func BenchmarkExp100YearsWarm(b *testing.B) {
	benchModes(b, func(b *testing.B) {
		o := expOpts(1950, false, false)
		o.NumYears = 100
		HebrewCalendar(o)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			HebrewCalendar(o)
		}
	})
}

// Robot crawl: each request is a random single year in 1000-3000, i.e.
// ~2000 distinct years x 1 schedule: thrashes a 64-entry LRU; the unbounded
// caches eventually hold all of them.
func BenchmarkExpRobotRandomYear(b *testing.B) {
	benchModes(b, func(b *testing.B) {
		r := rand.New(rand.NewSource(1))
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			HebrewCalendar(expOpts(1000+r.Intn(2000), false, false))
		}
	})
}

// Same robot crawl but every request misses every cache (process just started
// or LRU fully thrashed): measures the cost of a miss in each mode.
func BenchmarkExpColdYear(b *testing.B) {
	benchModes(b, func(b *testing.B) {
		o := expOpts(2026, false, false)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			resetExperimentCaches()
			b.StartTimer()
			HebrewCalendar(o)
		}
	})
}

// Mixed realistic traffic: 90% users in [now-2, now+10], 10% robots over 300 years.
func BenchmarkExpMixedTraffic(b *testing.B) {
	benchModes(b, func(b *testing.B) {
		r := rand.New(rand.NewSource(2))
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			y := 2024 + r.Intn(13)
			if r.Intn(10) == 0 {
				y = 1850 + r.Intn(300)
			}
			HebrewCalendar(expOpts(y, r.Intn(5) == 0, r.Intn(2) == 0))
		}
	})
}

// Memory held per cached (year, il) entry.
func TestExperimentCacheMemory(t *testing.T) {
	measure := func(name string, fill func(y int)) {
		resetExperimentCaches()
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		const n = 1000
		for y := 5000; y < 5000+n; y++ {
			fill(y)
		}
		runtime.GC()
		runtime.ReadMemStats(&b)
		t.Logf("%-38s %7.1f KiB per (year,il) entry", name, float64(b.HeapAlloc-a.HeapAlloc)/n/1024)
	}
	measure("HolidaysForYear (exists today)", func(y int) { HolidaysForYear(y, false) })
	measure("HolidaysForYear + dense+map index", func(y int) { cachedYearIndex(y, false) })
	measure("dense index only (no map, no 2nd copy)", func(y int) {
		yi := buildYearIndex(y, HolidaysForYear(y, false), false)
		idxMu.Lock()
		idxCache[holidaysYearKey{y, false}] = yi
		idxMu.Unlock()
	})
	resetExperimentCaches()
	evs := HolidaysForYear(5786, false)
	t.Logf("holidays in 5786 diaspora: %d; sizeof slice elem ~ %d bytes", len(evs), int(reflect.TypeOf(evs[0]).Size()))
}

func BenchmarkExpHolidaysOnDate(b *testing.B) {
	hd := HolidaysForYear(5786, false)[40].Date()
	b.Run("linear-today", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = HolidaysOnDate(hd, false)
		}
	})
	b.Run("cachedDense", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = cachedYearIndex(hd.Year(), false).onDay(hd.Abs())
		}
	})
}

func BenchmarkExpLRUSize(b *testing.B) {
	for _, n := range []int{16, 64, 256, 1024, 4096} {
		b.Run(fmt.Sprintf("robot2000yrs/lru=%d", n), func(b *testing.B) {
			holidayLookupMode, lruCapacity = modeLRUDense, n
			resetExperimentCaches()
			defer func() { holidayLookupMode = modeLinear }()
			r := rand.New(rand.NewSource(1))
			for i := 0; i < 3*n; i++ {
				HebrewCalendar(expOpts(1000+r.Intn(2000), false, false))
			}
			lruMiss = 0
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				HebrewCalendar(expOpts(1000+r.Intn(2000), false, false))
			}
			b.ReportMetric(float64(lruMiss)/float64(b.N)*100, "%miss")
		})
	}
}
