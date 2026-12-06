package sedra_test

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/hdate"
	"github.com/stretchr/testify/assert"

	"github.com/hebcal/hebcal-go/sedra"
	"github.com/hebcal/locales"
)

func TestSedra_Lookup(t *testing.T) {
	assert := assert.New(t)
	sedraYear := sedra.New(5749, false)
	assert.Equal(
		sedra.Parsha{Name: []string{"Sukkot Shabbat Chol ha-Moed"}, Chag: true},
		sedraYear.Lookup(hdate.MustFromGregorian(1988, time.October, 1)))
	assert.Equal(
		sedra.Parsha{Name: []string{"Chayei Sara"}, Num: []int{5}, Chag: false},
		sedraYear.Lookup(hdate.MustFromGregorian(1988, time.November, 5)))
	assert.Equal(
		sedra.Parsha{
			Name: []string{"Chukat", "Balak"},
			Num:  []int{39, 40},
			Chag: false,
		},
		sedraYear.Lookup(hdate.MustFromGregorian(1989, time.July, 15)),
	)

	sedraYear = sedra.New(5781, false)
	assert.Equal(
		sedra.Parsha{
			Name: []string{"Achrei Mot", "Kedoshim"},
			Num:  []int{29, 30},
			Chag: false,
		},
		sedraYear.Lookup(hdate.MustFromGregorian(2021, time.April, 24)),
	)
	assert.Equal(
		sedra.Parsha{Name: []string{"Bereshit"}, Num: []int{1}, Chag: false},
		sedraYear.Lookup(hdate.MustFromGregorian(2020, time.October, 17)))
}

// A date in the last days of a year whose next Shabbat is in the following
// year is answered by that year: Erev Rosh Hashana on a Friday is followed
// by Rosh Hashana, not by the portion after the year's last.
func TestSedra_LookupNextYear(t *testing.T) {
	assert := assert.New(t)
	sedraYear := sedra.New(5786, false)
	assert.Equal(
		sedra.Parsha{Name: []string{"Rosh Hashana"}, Chag: true},
		sedraYear.Lookup(hdate.MustNew(5786, hdate.Elul, 29)))
	sedraYear = sedra.New(5787, false)
	assert.Equal(
		sedra.Parsha{Name: []string{"Rosh Hashana"}, Chag: true},
		sedraYear.Lookup(hdate.MustNew(5787, hdate.Elul, 29)))
	// 5788 begins on a Thursday, so the Shabbat after it is Ha'azinu.
	sedraYear = sedra.New(5788, false)
	assert.Equal(
		sedra.Parsha{Name: []string{"Ha'azinu"}, Num: []int{53}, Chag: false},
		sedraYear.Lookup(hdate.MustNew(5788, hdate.Elul, 29)))
}

func TestSedraAshkenazi(t *testing.T) {
	assert := assert.New(t)
	sedraYear := sedra.New(5749, false)
	want := []string{
		"Vayeilech",
		"Vayeilech",
		"Ha'azinu",
		"Sukkos Shabbos Chol ha-Moed",
		"Bereshis",
		"Noach",
		"Lech-Lecha",
		"Vayera",
		"Chayei Sara",
		"Toldos",
		"Vayetzei",
		"Vayishlach",
		"Vayeshev",
		"Miketz",
		"Vayigash",
		"Vayechi",
		"Shemos",
		"Vaera",
		"Bo",
		"Beshalach",
		"Yisro",
		"Mishpatim",
		"Terumah",
		"Tetzaveh",
		"Ki Sisa",
		"Vayakhel",
		"Pekudei",
		"Vayikra",
		"Tzav",
		"Shmini",
		"Tazria",
		"Metzora",
		"Pesach Shabbos Chol ha-Moed",
		"Achrei Mos",
		"Kedoshim",
		"Emor",
		"Behar",
		"Bechukosai",
		"Bamidbar",
		"Shavuos",
		"Nasso",
		"Beha’aloscha",
		"Sh'lach",
		"Korach",
		"Chukas-Balak",
		"Pinchas",
		"Matos-Masei",
		"Devarim",
		"Vaeschanan",
		"Eikev",
		"Re'eh",
		"Shoftim",
		"Ki Seitzei",
		"Ki Savo",
		"Nitzavim-Vayeilech",
	}
	var got []string
	hd := hdate.MustNew(5749, hdate.Tishrei, 1)
	for hd.Year() == 5749 {
		parsha := sedraYear.Lookup(hd).Render("ashkenazi")
		got = append(got, parsha)
		hd = hd.After(time.Saturday)
	}
	assert.Equal(want, got)
	vb, _ := locales.LookupTranslation("Vezot Haberakhah", "ashkenazi")
	assert.Equal("Vezos Haberakhah", vb)
}

func ExampleSedra_Lookup() {
	sedraYear := sedra.New(5749, false)
	hd := hdate.MustFromGregorian(1989, time.July, 15)
	parsha := sedraYear.Lookup(hd)
	fmt.Println(parsha)
	// Output: Parashat Chukat-Balak
}

func ExampleSedra_FindParshaNum() {
	sedraYear := sedra.New(5749, false)
	hd, _ := sedraYear.FindParshaNum(16)
	fmt.Println(hd)
	// Output: 15 Sh'vat 5749
}

func TestFindParshaNumErrors(t *testing.T) {
	// 5784 reads Matot-Masei (42-43) as a doubled parsha in the Diaspora, so
	// neither half can be found on its own. This must return an error rather
	// than panic.
	s := sedra.New(5784, false)
	for _, num := range []int{42, 43} {
		hd, err := s.FindParshaNum(num)
		assert.Error(t, err)
		assert.Equal(t, hdate.HDate{}, hd)
	}
	// Beshalach is never doubled, so it is always found.
	hd, err := s.FindParshaNum(16)
	assert.NoError(t, err)
	assert.Equal(t, 5784, hd.Year())

	// Out-of-range parsha numbers are rejected.
	for _, num := range []int{0, 55, 100} {
		_, err := s.FindParshaNum(num)
		assert.Error(t, err)
	}
}

func TestSedraYearTypes(t *testing.T) {
	years := []int{
		5701,
		5702,
		5703,
		5708,
		5710,
		5711,
		5713,
		5714,
		5715,
		5717,
		5719,
		5726,
		5734,
		5736,
	}
	for _, year := range years {
		diaspora := sedra.New(year, false)
		hd1, _ := diaspora.FindParshaNum(1)
		assert.Equal(t, year, hd1.Year())
		il := sedra.New(year, true)
		hd2, _ := il.FindParshaNum(1)
		assert.Equal(t, year, hd2.Year())
	}
}

func TestSedraEarlyYears(t *testing.T) {
	years := []int{3762, 3761, 3760, 3759, 100, 2, 1}
	for _, year := range years {
		s := sedra.New(year, false)
		assert.Equal(t, year, s.Year)
	}
}

// A lookup for a date outside the Sedra's own year is answered by the year
// the date belongs to, whether that is later or earlier.
func TestLookupOutsideYear(t *testing.T) {
	for year := 5780; year <= 5800; year++ {
		for _, il := range []bool{false, true} {
			s := sedra.New(year, il)
			for delta := -2; delta <= 2; delta++ {
				other := sedra.New(year+delta, il)
				start := hdate.MustNew(year+delta, hdate.Tishrei, 1).Abs()
				end := hdate.MustNew(year+delta+1, hdate.Tishrei, 1).Abs()
				for abs := start; abs < end; abs += 3 {
					want := other.LookupByRD(abs)
					got := s.LookupByRD(abs)
					if !reflect.DeepEqual(want, got) {
						t.Fatalf("year %d il=%v, date %s: got %v, want %v",
							year, il, hdate.MustFromRD(abs), got, want)
					}
				}
			}
		}
	}
}
