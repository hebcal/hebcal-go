package hebcal

import (
	"reflect"
	"sync"
	"testing"

	"github.com/hebcal/hebcal-go/hdate"

	"github.com/hebcal/hebcal-go/event"
)

// TestHolidaysForYearCache verifies the memoization returns the identical
// cached slice (same backing array) on repeat calls with the same arguments,
// and distinct results for the Israel vs Diaspora schedule.
func TestHolidaysForYearCache(t *testing.T) {
	a := HolidaysForYear(5784, false)
	b := HolidaysForYear(5784, false)
	if len(a) == 0 || len(a) != len(b) || &a[0] != &b[0] {
		t.Fatalf("expected identical cached slice: len(a)=%d len(b)=%d", len(a), len(b))
	}
	// The cached slice is clamped (cap == len) so a caller's append cannot
	// corrupt the shared cache.
	if cap(a) != len(a) {
		t.Errorf("expected cap==len for cached slice, got cap=%d len=%d", cap(a), len(a))
	}
	// Israel and Diaspora schedules are cached separately and differ.
	il := HolidaysForYear(5784, true)
	if len(il) == len(a) {
		t.Errorf("expected Israel and Diaspora holiday counts to differ")
	}
}

// TestHolidaysForYearConcurrent exercises the RWMutex under -race.
func TestHolidaysForYearConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if len(HolidaysForYear(5780+(n%8), n%2 == 0)) == 0 {
				t.Errorf("empty holidays for iteration %d", n)
			}
		}(i)
	}
	wg.Wait()
}

func BenchmarkHolidaysForYearCached(b *testing.B) {
	HolidaysForYear(5784, false) // warm cache
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = HolidaysForYear(5784, false)
	}
}

func BenchmarkGetAllHolidaysForYear(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = getAllHolidaysForYear(5784)
	}
}

// TestHolidaysOnDateIndex checks the index by day against a scan of the
// whole year: every day of each year, in both schedules, must give exactly
// the holidays dated that day, in their HolidaysForYear order.
func TestHolidaysOnDateIndex(t *testing.T) {
	years := []int{1, 2, 3, 100, 3760, 3761, 5513, 5700, 5759, 5760, 5784, 5785,
		5786, 5787, 5800, 5973, 6000, 6260, 6261, 8000, 13760}
	for y := 5600; y < 6000; y += 7 {
		years = append(years, y)
	}
	for _, year := range years {
		for _, il := range []bool{false, true} {
			all := HolidaysForYear(year, il)
			first := hdate.MustToRD(year, hdate.Tishrei, 1)
			last := hdate.MustToRD(year, hdate.Elul, 29)
			seen := 0
			for abs := first - 1; abs <= last+1; abs++ {
				var want []event.HolidayEvent
				for _, ev := range all {
					if ev.Date().Abs() == abs {
						want = append(want, ev)
					}
				}
				got := holidaysForYear(year, il).onDay(abs)
				if !reflect.DeepEqual(want, got) {
					t.Fatalf("%d il=%v R.D. %d: got %v, want %v", year, il, abs, got, want)
				}
				if abs >= first && abs <= last {
					hd := hdate.MustFromRD(abs)
					if pub := HolidaysOnDate(hd, il); !reflect.DeepEqual(want, pub) {
						t.Fatalf("HolidaysOnDate %v il=%v: got %v, want %v", hd, il, pub, want)
					}
				}
				seen += len(got)
			}
			if seen != len(all) {
				t.Errorf("%d il=%v: index covers %d of %d holidays", year, il, seen, len(all))
			}
		}
	}
}

// TestHolidayYearOutsideYear checks that a holiday dated outside its Hebrew
// year still gets found: the index widens to take it in.
func TestHolidayYearOutsideYear(t *testing.T) {
	before := event.NewHolidayEvent(hdate.MustNew(5785, hdate.Elul, 29), "Before", 0, "")
	inside := event.NewHolidayEvent(hdate.MustNew(5786, hdate.Nisan, 15), "Inside", 0, "")
	after := event.NewHolidayEvent(hdate.MustNew(5787, hdate.Tishrei, 2), "After", 0, "")
	y := newHolidayYear(5786, []event.HolidayEvent{after, inside, before})
	for _, ev := range []event.HolidayEvent{before, inside, after} {
		got := y.onDay(ev.Date().Abs())
		if len(got) != 1 || got[0].Desc() != ev.Desc() {
			t.Errorf("onDay(%v) = %v, want [%s]", ev.Date(), got, ev.Desc())
		}
	}
	if got := y.onDay(hdate.MustNew(5786, hdate.Nisan, 16).Abs()); got != nil {
		t.Errorf("expected no holidays, got %v", got)
	}
}

func BenchmarkHolidaysOnDate(b *testing.B) {
	hd := hdate.MustNew(5786, hdate.Nisan, 15)
	HolidaysOnDate(hd, false)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = HolidaysOnDate(hd, false)
	}
}

func BenchmarkHebrewCalendarOneYear(b *testing.B) {
	opts := &Options{Year: 2026, Sedrot: true, Omer: true}
	if _, err := HebrewCalendar(opts); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = HebrewCalendar(opts)
	}
}
