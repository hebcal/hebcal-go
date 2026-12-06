package greg_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/greg"
	"github.com/stretchr/testify/assert"
)

func TestGreg2RD(t *testing.T) {
	assert := assert.New(t)
	rataDie := greg.MustToRD(1995, time.December, 17)
	assert.Equal(greg.RD(728644), rataDie)
	rataDie = greg.MustToRD(1888, time.December, 31)
	assert.Equal(greg.RD(689578), rataDie)
	rataDie = greg.MustToRD(2005, time.April, 2)
	assert.Equal(greg.RD(732038), rataDie)
}

func TestGreg2RDEarlyCE(t *testing.T) {
	assert := assert.New(t)
	rataDie := greg.MustToRD(88, time.December, 30)
	assert.Equal(greg.RD(32139), rataDie)
	rataDie = greg.MustToRD(1, time.January, 1)
	assert.Equal(greg.RD(-1), rataDie)
}

func TestGreg2RDNegative(t *testing.T) {
	assert := assert.New(t)
	assert.Equal(greg.RD(0), greg.MustToRD(1, time.January, 2))
	assert.Equal(greg.RD(-1), greg.MustToRD(1, time.January, 1))
	assert.Equal(greg.RD(-2), greg.MustToRD(-1, time.December, 31))
	assert.Equal(greg.RD(-3), greg.MustToRD(-1, time.December, 30))
	assert.Equal(greg.RD(-4), greg.MustToRD(-1, time.December, 29))
	assert.Equal(greg.RD(-50), greg.MustToRD(-1, time.November, 13))
	assert.Equal(greg.RD(-63), greg.MustToRD(-1, time.October, 31))
	assert.Equal(greg.RD(-93), greg.MustToRD(-1, time.October, 1))
	assert.Equal(greg.RD(-307), greg.MustToRD(-1, time.March, 1))
	assert.Equal(greg.RD(-308), greg.MustToRD(-1, time.February, 29))
	assert.Equal(greg.RD(-309), greg.MustToRD(-1, time.February, 28))
	assert.Equal(greg.RD(-310), greg.MustToRD(-1, time.February, 27))
	assert.Equal(greg.RD(-336), greg.MustToRD(-1, time.February, 1))
	assert.Equal(greg.RD(-337), greg.MustToRD(-1, time.January, 31))
	assert.Equal(greg.RD(-352), greg.MustToRD(-1, time.January, 16))
	assert.Equal(greg.RD(-367), greg.MustToRD(-1, time.January, 1))
	assert.Equal(greg.RD(-368), greg.MustToRD(-2, time.December, 31))
}

func TestGreg2RDNegative2(t *testing.T) {
	assert := assert.New(t)
	assert.Equal(greg.RD(-398), greg.MustToRD(-2, time.December, 1))
	assert.Equal(greg.RD(-732), greg.MustToRD(-2, time.January, 1))
	assert.Equal(greg.RD(-1097), greg.MustToRD(-3, time.January, 1))
	assert.Equal(greg.RD(-1462), greg.MustToRD(-4, time.January, 1))
	assert.Equal(greg.RD(-36173), greg.MustToRD(-100, time.December, 20))
	assert.Equal(greg.RD(-365086), greg.MustToRD(-1000, time.June, 15))
	assert.Equal(greg.RD(-36538), greg.MustToRD(-101, time.December, 20))
	assert.Equal(greg.RD(-36892), greg.MustToRD(-101, time.January, 1))
}

func TestRD2Greg(t *testing.T) {
	assert := assert.New(t)
	year, month, day := greg.FromRD(737553)
	assert.Equal(2020, year)
	assert.Equal(time.May, month)
	assert.Equal(8, day)
	year2, month2, day2 := greg.FromRD(689578)
	assert.Equal(1888, year2)
	assert.Equal(time.December, month2)
	assert.Equal(31, day2)
	gy, gm, gd := greg.FromRD(732038)
	assert.Equal(2005, gy)
	assert.Equal(time.April, gm)
	assert.Equal(2, gd)
}

func TestRD2Greg88ce(t *testing.T) {
	assert := assert.New(t)
	var year int
	var month time.Month
	var day int
	year, month, day = greg.FromRD(32139)
	assert.Equal(88, year)
	assert.Equal(time.December, month)
	assert.Equal(30, day)
	year, month, day = greg.FromRD(32140)
	assert.Equal(88, year)
	assert.Equal(time.December, month)
	assert.Equal(31, day)
	year, month, day = greg.FromRD(32141)
	assert.Equal(89, year)
	assert.Equal(time.January, month)
	assert.Equal(1, day)
}

func TestRD2GregAtTransition(t *testing.T) {
	assert := assert.New(t)
	var year int
	var month time.Month
	var day int
	year, month, day = greg.FromRD(639796)
	assert.Equal(1752, year)
	assert.Equal(time.September, month)
	assert.Equal(2, day)
	year, month, day = greg.FromRD(639797)
	assert.Equal(1752, year)
	assert.Equal(time.September, month)
	assert.Equal(14, day)
}

func TestGreg2RDAtTransition(t *testing.T) {
	assert := assert.New(t)
	assert.Equal(greg.RD(639796), greg.MustToRD(1752, time.September, 2))
	assert.Equal(greg.RD(639797), greg.MustToRD(1752, time.September, 14))
	assert.Equal(greg.RD(639798), greg.MustToRD(1752, time.September, 15))
}

func TestRD2Greg1ce(t *testing.T) {
	assert := assert.New(t)
	var year int
	var month time.Month
	var day int
	year, month, day = greg.FromRD(-1)
	assert.Equal(1, year)
	assert.Equal(time.January, month)
	assert.Equal(1, day)
	year, month, day = greg.FromRD(0)
	assert.Equal(1, year)
	assert.Equal(time.January, month)
	assert.Equal(2, day)
	year, month, day = greg.FromRD(1)
	assert.Equal(1, year)
	assert.Equal(time.January, month)
	assert.Equal(3, day)
}

func TestRD2GregNegative(t *testing.T) {
	assert := assert.New(t)
	var year int
	var month time.Month
	var day int

	year, month, day = greg.FromRD(-732)
	assert.Equal(-2, year)
	assert.Equal(time.January, month)
	assert.Equal(1, day)

	year, month, day = greg.FromRD(-36538)
	assert.Equal(-101, year)
	assert.Equal(time.December, month)
	assert.Equal(20, day)

	year, month, day = greg.FromRD(-2)
	assert.Equal(-1, year)
	assert.Equal(time.December, month)
	assert.Equal(31, day)
	year, month, day = greg.FromRD(-3)
	assert.Equal(-1, year)
	assert.Equal(time.December, month)
	assert.Equal(30, day)
	year, month, day = greg.FromRD(-4)
	assert.Equal(-1, year)
	assert.Equal(time.December, month)
	assert.Equal(29, day)
	year, month, day = greg.FromRD(-50)
	assert.Equal(-1, year)
	assert.Equal(time.November, month)
	assert.Equal(13, day)
	year, month, day = greg.FromRD(-63)
	assert.Equal(-1, year)
	assert.Equal(time.October, month)
	assert.Equal(31, day)

	year, month, day = greg.FromRD(-93)
	assert.Equal(-1, year)
	assert.Equal(time.October, month)
	assert.Equal(1, day)

	year, month, day = greg.FromRD(-94)
	assert.Equal(-1, year)
	assert.Equal(time.September, month)
	assert.Equal(30, day)

	year, month, day = greg.FromRD(-367)
	assert.Equal(-1, year)
	assert.Equal(time.January, month)
	assert.Equal(1, day)

	year, month, day = greg.FromRD(-368)
	assert.Equal(-2, year)
	assert.Equal(time.December, month)
	assert.Equal(31, day)
}

// Converting a date to an R.D. day number turns date arithmetic into plain
// integer arithmetic.
func Example() {
	rataDie := greg.MustToRD(2020, time.May, 8)
	fmt.Println("R.D.:", rataDie)

	year, month, day := greg.FromRD(rataDie)
	fmt.Printf("back again: %d-%v-%d\n", year, month, day)

	// Because an R.D. is just an integer, "100 days later" is addition, and the
	// number of days between two dates is subtraction.
	year, month, day = greg.FromRD(rataDie + 100)
	fmt.Printf("100 days later: %d-%v-%d\n", year, month, day)

	elapsed := greg.MustToRD(2020, time.December, 25) - rataDie
	fmt.Println("days until Christmas:", elapsed)

	// Output:
	// R.D.: 737553
	// back again: 2020-May-8
	// 100 days later: 2020-August-16
	// days until Christmas: 231
}

func ExampleDaysIn() {
	days := greg.DaysIn(time.February, 2004)
	fmt.Println(days)
	// Output: 29
}

// February has 29 days in a leap year. Dates before the Gregorian reform
// follow the Julian rule, in which every fourth year is a leap year with no
// exception for century years.
func ExampleDaysIn_leapYears() {
	fmt.Println(greg.DaysIn(time.February, 2024))
	fmt.Println(greg.DaysIn(time.February, 2023))
	fmt.Println(greg.DaysIn(time.February, 1900)) // Gregorian: century, not divisible by 400
	fmt.Println(greg.DaysIn(time.February, 1700)) // Julian rule: a leap year
	// Output:
	// 29
	// 28
	// 28
	// 29
}

func ExampleToRD() {
	rataDie := greg.MustToRD(1995, time.December, 17)
	fmt.Println(rataDie)
	// Output: 728644
}

func ExampleFromRD() {
	year, month, day := greg.FromRD(737553)
	fmt.Println(year, month, day)
	// Output: 2020 May 8
}

// When the Gregorian calendar was adopted, the days from September 3 to
// September 13, 1752 were skipped: September 2 was followed directly by
// September 14. Consecutive R.D. numbers step straight across the gap.
func ExampleFromRD_gregorianReform() {
	for rataDie := greg.RD(639796); rataDie <= 639797; rataDie++ {
		year, month, day := greg.FromRD(rataDie)
		fmt.Printf("R.D. %d: %d-%v-%d\n", rataDie, year, month, day)
	}
	// Output:
	// R.D. 639796: 1752-September-2
	// R.D. 639797: 1752-September-14
}

// Because the days from September 3 to September 13, 1752 never occurred,
// ToRD returns an error if given one of them. Use ProlepticToRD if you need
// a calendar with no gap.
func ExampleToRD_gregorianReform() {
	_, err := greg.ToRD(1752, time.September, 10)
	fmt.Println(err)
	fmt.Println(errors.Is(err, greg.ErrInvalidDate))
	// Output:
	// date is between 9/2/1752 and 9/14/1752, which never occurred
	// true
}

// ToRD uses historical year numbering, in which year 1 CE is preceded directly
// by 1 BCE. Pass BCE years as negative numbers; there is no year 0, and ToRD
// returns an error if given one.
func ExampleToRD_beforeCommonEra() {
	fmt.Println(greg.MustToRD(1, time.January, 1))  // 1 CE
	fmt.Println(greg.MustToRD(-1, time.January, 1)) // 1 BCE
	// Output:
	// -1
	// -367
}
