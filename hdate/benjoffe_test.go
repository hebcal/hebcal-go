package hdate

// A Go port of Ben Joffe's fast Hebrew date algorithm, for comparison with
// this package's conversions. It is test code only: nothing in the package
// calls it.
//
// Article:   https://www.benjoffe.com/fast-hebrew-date
// Reference: https://github.com/benjoffe/fast-world-calendars/blob/main/hebrew/algorithms/benjoffe.hpp
//
// The port is derived from the reference, which carries this license:
//
// MIT License
//
// Copyright (c) 2026 - Ben Joffe <https://www.benjoffe.com/>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// The C++ works in unsigned 32-bit arithmetic that is allowed to wrap; Go's
// uint32 wraps the same way, and Go's int32/uint32 conversions are defined
// to keep the bits, so the port follows the reference line for line. Months
// are numbered in civil order (Tishrei = 1, ..., Elul = 12 or 13); bjToHMonth
// maps them to HMonth.

import (
	"math/bits"
	"testing"

	"github.com/hebcal/hebcal-go/greg"
)

const (
	bjEpoch = -1373428 // the day before 1 Tishrei 1 AM

	bjCPDay = 24 * 1080                           // chalakim per day
	bjMFrac = 12*1080 + 793                       // chalakim per month above 29 days
	bjChRem = (bjMFrac << 16) / (bjCPDay * 7) * 7 // 34769

	bjYearNum = 235 * (29*bjCPDay + bjMFrac)
	bjYearDen = 19 * bjCPDay
	bjDToYear = (bjYearDen<<40)/bjYearNum + 1

	bjCycles  = 47 * 9
	bjCyclesM = 181440 * 19
	bjCyclesD = 5358031

	bjShiftM = 1887378 + bjCyclesM*bjCycles // 1,460,120,658
	bjShiftD = 2933804 + bjCyclesD*bjCycles // 2,269,380,917

	bjEstShift = ((347 - bjEpoch) * bjDToYear) >> 32 // 962873
)

func b2u(b bool) uint32 {
	var x uint32
	if b {
		x = 1
	}
	return x
}

// bjFastMod7 is x % 7 for x in [0, 178956972].
func bjFastMod7(d uint32) uint32 {
	const m = (1<<32)/7 + 1
	return (d * m) >> 29
}

// bjFastDiv19 is x / 19 over about 88% of the uint32 range.
func bjFastDiv19(x uint32) uint32 {
	const m = (1<<35)/19 + 1
	return uint32(uint64(x) * m >> 35)
}

// bjYearToRD is the number of days from bjEpoch to 1 Tishrei of year
// (wrapping, as uint32).
func bjYearToRD(year int32) uint32 {
	// Metonic cycle
	m := uint32(year)*235 + bjShiftM
	mon := bjFastDiv19(m)
	mR := m - 19*mon

	// Chalakim cycle
	mhi := mon >> 16
	d := mon*bjMFrac - mhi*(bjChRem*bjCPDay)
	dD := d / bjCPDay
	dR := d % bjCPDay

	// Weekday cycle (Mon..Sun -> 0..6)
	weekday := bjFastMod7(mon + dD)

	// Molad (lunar) postponements, only for Mon/Tue
	monBump := b2u(mR < 7) & b2u(dR >= 23269) // & not &&: no branch
	tueBump := (b2u(mR < 12) & b2u(dR >= 16404)) * 2

	wkdBump := 1 - weekday%2
	molBump := monBump
	if weekday != 0 {
		molBump = tueBump
	}
	bump := molBump
	if weekday > 1 {
		bump = wkdBump
	}

	day := mon*29 + mhi*bjChRem + dD
	return day - bjShiftD + bump
}

func bjRDYearToDOY(rd, year int32) uint32 {
	epoch := int32(bjEpoch)
	return uint32(rd) - uint32(epoch) - bjYearToRD(year)
}

func bjRDToYearLenDOY(rd int32) (year int32, length, doy uint32) {
	offset := int32(int64(rd) * bjDToYear >> 32)
	est := (offset + bjEstShift) >> 8

	doy0 := bjRDYearToDOY(rd, est)
	doy1 := bjRDYearToDOY(rd, est+1)

	undershot := doy1 < 385
	year = est + int32(b2u(undershot))
	length = doy0 - doy1
	doy = doy0
	if undershot {
		doy = doy1
	}
	return
}

func bjMonthDay(doy, length uint32) (mon, day uint32) {
	k := uint32(187)
	if doy < 88 {
		k = 239
	}
	p := (length * k) % 256
	n := doy*2218 + 62048 + p*32
	return n >> 16, (n&0xffff)/2218 + 1
}

// bjFromRD converts an R.D. to a Hebrew year, civil month and day.
func bjFromRD(rd int32) (year int32, month, day uint32) {
	year, length, doy := bjRDToYearLenDOY(rd)
	month, day = bjMonthDay(doy, length)
	return
}

func bjIsLeap(year int32) bool {
	const mul = uint32((7 << 32) / 19)
	const a = 0x14360000
	return uint32(year)*mul+a < mul
}

// bjToRD converts a Hebrew year, civil month and day to an R.D.
func bjToRD(year int32, month, day uint32) int32 {
	y := bjYearToRD(year)
	length := bjYearToRD(year+1) - y

	leap := b2u(bjIsLeap(year))
	m := (month*945 - 926 + leap*8) / 32

	base := int32(354)
	if leap != 0 {
		base = 384
	}
	typ := int32(length) - base // -1, 0, +1
	d := int32(day)
	if int32(5-month*2) < typ {
		d += typ
	}
	return (bjEpoch - 1) + int32(y) + int32(m) + d
}

// civil month -> HMonth, by leap year.
var bjToHMonth = [2][14]HMonth{
	{0, Tishrei, Cheshvan, Kislev, Tevet, Shvat, Adar1, Nisan, Iyyar, Sivan, Tamuz, Av, Elul, 0},
	{0, Tishrei, Cheshvan, Kislev, Tevet, Shvat, Adar1, Adar2, Nisan, Iyyar, Sivan, Tamuz, Av, Elul},
}

// HMonth -> civil month, by leap year.
var bjFromHMonth = [2][14]uint32{
	{0, 7, 8, 9, 10, 11, 12, 1, 2, 3, 4, 5, 6, 6},
	{0, 8, 9, 10, 11, 12, 13, 1, 2, 3, 4, 5, 6, 7},
}

// bjHDate is bjFromRD wrapped to build the package's HDate.
func bjHDate(rd greg.RD) HDate {
	y, m, d := bjFromRD(int32(rd))
	return HDate{abs: rd, year: int16(y), month: uint8(bjToHMonth[b2u(bjIsLeap(y))][m]), day: uint8(d)}
}

// bjHToRD is bjToRD taking an HMonth.
func bjHToRD(year int, month HMonth, day int) greg.RD {
	cm := bjFromHMonth[b2u(bjIsLeap(int32(year)))][month]
	return greg.RD(bjToRD(int32(year), cm, uint32(day)))
}

// TestBenjoffeMatches checks the port against this package's conversions
// for every day in [MinYear, MaxYear], both ways.
func TestBenjoffeMatches(t *testing.T) {
	for rd := Epoch + 1; rd <= maxRD; rd++ {
		want := fromRD(rd)
		got := bjHDate(rd)
		if got != want {
			t.Fatalf("R.D. %d: bjHDate = %+v, fromRD = %+v", rd, got, want)
		}
		if back := bjHToRD(int(got.year), HMonth(got.month), int(got.day)); back != rd {
			t.Fatalf("R.D. %d (%v): bjHToRD = %d", rd, got, back)
		}
	}
	for y := MinYear; y <= MaxYear; y++ {
		if got, want := bjIsLeap(int32(y)), IsLeapYear(y); got != want {
			t.Fatalf("year %d: bjIsLeap = %v, IsLeapYear = %v", y, got, want)
		}
	}
}

var (
	bjSinkHD HDate
	bjSinkRD greg.RD
	bjSinkI  int32
)

// rdInputs returns n pseudo-random R.D.s in [lo, hi], so that neither
// implementation can lean on the branch predictor or a sequential pattern.
func rdInputs(n int, lo, hi greg.RD) []greg.RD {
	out := make([]greg.RD, n)
	s := uint64(0x9E3779B97F4A7C15)
	for i := range out {
		s ^= s << 13
		s ^= s >> 7
		s ^= s << 17
		hi64, _ := bits.Mul64(s, uint64(hi-lo+1))
		out[i] = lo + greg.RD(hi64)
	}
	return out
}

type rdRange struct {
	name   string
	lo, hi greg.RD
}

var benchRanges = []rdRange{
	// 1 Tishrei 5760 .. 29 Elul 6000: inside newYear's cache.
	{"cached", MustToRD(5760, Tishrei, 1), MustToRD(6000, Elul, 29)},
	// The whole supported range: almost all outside the cache.
	{"full", Epoch + 1, maxRD},
}

const benchN = 1 << 12

func BenchmarkFromRDCompare(b *testing.B) {
	for _, r := range benchRanges {
		in := rdInputs(benchN, r.lo, r.hi)
		// Warm newYear's cache, as a long-running program would have.
		for _, rd := range in {
			fromRD(rd)
		}
		b.Run(r.name+"/hebcal", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				bjSinkHD = fromRD(in[i&(benchN-1)])
			}
		})
		b.Run(r.name+"/benjoffe", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				bjSinkHD = bjHDate(in[i&(benchN-1)])
			}
		})
		b.Run(r.name+"/benjoffe-raw", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				y, m, d := bjFromRD(int32(in[i&(benchN-1)]))
				bjSinkI = y + int32(m) + int32(d)
			}
		})
	}
}

func BenchmarkToRDCompare(b *testing.B) {
	for _, r := range benchRanges {
		rds := rdInputs(benchN, r.lo, r.hi)
		in := make([]HDate, benchN)
		for i, rd := range rds {
			in[i] = fromRD(rd)
		}
		b.Run(r.name+"/hebcal", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				hd := in[i&(benchN-1)]
				rh, t := yearInfo(int(hd.year))
				bjSinkRD = rh + monthOffset(t, HMonth(hd.month)) + greg.RD(hd.day) - 1
			}
		})
		b.Run(r.name+"/benjoffe", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				hd := in[i&(benchN-1)]
				bjSinkRD = bjHToRD(int(hd.year), HMonth(hd.month), int(hd.day))
			}
		})
	}
}

func BenchmarkDaysInYearCompare(b *testing.B) {
	for _, r := range benchRanges {
		rds := rdInputs(benchN, r.lo, r.hi)
		years := make([]int32, benchN)
		for i, rd := range rds {
			years[i] = int32(fromRD(rd).year)
		}
		b.Run(r.name+"/hebcal", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				y := int(years[i&(benchN-1)])
				bjSinkI = int32(newYear(y+1) - newYear(y))
			}
		})
		b.Run(r.name+"/benjoffe", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				y := years[i&(benchN-1)]
				bjSinkI = int32(bjYearToRD(y+1) - bjYearToRD(y))
			}
		})
	}
}
