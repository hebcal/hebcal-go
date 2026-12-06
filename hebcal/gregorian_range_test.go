package hebcal

import (
	"testing"

	"github.com/hebcal/hebcal-go/hdate"

	"github.com/hebcal/hebcal-go/event"
)

// A calendar beginning before Gregorian year 100 (or after 9999) has no
// weekly portion, daily learning or candle-lighting; holidays are still
// generated.
func TestNoSedrotOutsideGregorianRange(t *testing.T) {
	for _, c := range []struct {
		year   int
		sedrot bool
	}{
		{3761, false}, // begins in Gregorian year 0
		{3860, false}, // year 99
		{3861, true},  // year 100
		{5787, true},
	} {
		events, err := HebrewCalendar(&Options{Year: c.year, IsHebrewYear: true,
			Sedrot: true, NoJulian: true})
		if err != nil {
			t.Fatalf("%d: %v", c.year, err)
		}
		var parsha, holiday int
		for _, ev := range events {
			switch f := ev.Flags(); {
			case f.Has(event.ParshaHashavua):
				parsha++
			default:
				holiday++
			}
		}
		if (parsha > 0) != c.sedrot || holiday == 0 {
			t.Errorf("%d: %d parsha, %d holidays", c.year, parsha, holiday)
		}
	}
}

func TestOutsideGregorianRangeClearsOptions(t *testing.T) {
	// Gregorian 0, and Gregorian 10000 (1 Nisan 13760: Hebrew year 13761,
	// in Gregorian 10001, is past hdate.MaxYear)
	for _, hd := range []hdate.HDate{hdate.MustNew(3761, hdate.Tishrei, 1), hdate.MustNew(13760, hdate.Nisan, 1)} {
		y := hd.Year()
		opts := Options{CandleLighting: true, Sedrot: true, DailySedra: true,
			DafYomi: true, MishnaYomi: true, YerushalmiYomi: true, NachYomi: true,
			DailyLearning: []string{"psalms"}}
		start := hd.Abs()
		disableOutsideGregorianRange(&opts, start)
		if opts.CandleLighting || opts.Sedrot || opts.DailySedra || opts.DafYomi ||
			opts.MishnaYomi || opts.YerushalmiYomi || opts.NachYomi || opts.DailyLearning != nil {
			t.Errorf("%d: options left on: %+v", y, opts)
		}
	}
	opts := Options{Sedrot: true, DailyLearning: []string{"psalms"}}
	disableOutsideGregorianRange(&opts, hdate.MustNew(5787, hdate.Tishrei, 1).Abs())
	if !opts.Sedrot || len(opts.DailyLearning) != 1 {
		t.Errorf("5787: options cleared: %+v", opts)
	}
}

// A mask asking for the weekly portion does not bring it back.
func TestNoSedrotOutsideGregorianRangeWithMask(t *testing.T) {
	events, err := HebrewCalendar(&Options{Year: 50, NoJulian: true,
		Mask: event.ParshaHashavua | event.MajorFast})
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range events {
		if ev.Flags().Has(event.ParshaHashavua) {
			t.Fatalf("parsha in year 50: %s %s", ev.Date(), ev.Desc())
		}
	}
	if len(events) == 0 {
		t.Error("no events at all")
	}
}
