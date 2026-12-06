package greg_test

import (
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/greg"
)

// Inputs are held in package-level slices so the compiler cannot constant-fold
// the work under test.

type ymd struct {
	year  int
	month time.Month
	day   int
}

var gregDates = []ymd{
	{1995, time.December, 17},
	{1888, time.December, 31},
	{2005, time.April, 2},
	{2020, time.May, 8},
	{88, time.December, 30},
	{1752, time.September, 15},
	{-101, time.January, 1},
	{2024, time.February, 29},
}

var prolepticDates = []ymd{
	{1995, time.December, 17},
	{1888, time.December, 31},
	{2005, time.April, 2},
	{2020, time.May, 8},
	{2024, time.February, 29},
	{1, time.January, 1},
	{1600, time.March, 1},
	{2100, time.November, 30},
}

var rataDies = []greg.RD{737553, 689578, 732038, 32139, 639796, -367, -36538, 728644}

var prolepticRataDies = []greg.RD{737553, 689578, 732038, 32139, 639796, 1, 584388, 728644}

var years = []int{2024, 1900, 2000, 1752, 1700, 88, -1, -101}

var (
	sinkRD    greg.RD
	sinkYear  int
	sinkMonth time.Month
	sinkDay   int
	sinkErr   error
	sinkInt   int
)

func BenchmarkToRD(b *testing.B) {
	for i := 0; i < b.N; i++ {
		d := gregDates[i%len(gregDates)]
		sinkRD, sinkErr = greg.ToRD(d.year, d.month, d.day)
	}
}

func BenchmarkFromRD(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkYear, sinkMonth, sinkDay = greg.FromRD(rataDies[i%len(rataDies)])
	}
}

func BenchmarkDaysIn(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkInt = greg.DaysIn(time.February, years[i%len(years)])
	}
}

func BenchmarkRoundTrip(b *testing.B) {
	for i := 0; i < b.N; i++ {
		d := gregDates[i%len(gregDates)]
		rd, _ := greg.ToRD(d.year, d.month, d.day)
		sinkYear, sinkMonth, sinkDay = greg.FromRD(rd)
	}
}

func BenchmarkProlepticToRD(b *testing.B) {
	for i := 0; i < b.N; i++ {
		d := prolepticDates[i%len(prolepticDates)]
		sinkRD, sinkErr = greg.ProlepticToRD(d.year, d.month, d.day)
	}
}

func BenchmarkProlepticFromRD(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkYear, sinkMonth, sinkDay = greg.ProlepticFromRD(prolepticRataDies[i%len(prolepticRataDies)])
	}
}
