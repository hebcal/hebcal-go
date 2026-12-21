package omer_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/omer"
	"github.com/hebcal/locales"
	"github.com/stretchr/testify/assert"
)

func TestSefira(t *testing.T) {
	assert := assert.New(t)
	omer := omer.MustNewOmerEvent(hdate.MustNew(5770, hdate.Sivan, 2), 46)
	assert.Equal("Eternity within Majesty", omer.Sefira("en"))
	assert.Equal("נֶּֽצַח שֶׁבְּמַלְכוּת", omer.Sefira("he"))
	assert.Equal("Netzach sheb'Malkhut", omer.Sefira("translit"))
}

func ExampleOmerEvent_Sefira() {
	ev := omer.MustNewOmerEvent(hdate.MustNew(5770, hdate.Sivan, 2), 46)
	fmt.Println(ev.Sefira("en"))
	fmt.Println(ev.Sefira("he"))
	fmt.Println(ev.Sefira("translit"))
	// Output:
	// Eternity within Majesty
	// נֶּֽצַח שֶׁבְּמַלְכוּת
	// Netzach sheb'Malkhut
}

// omerEvents returns the 49 Omer events of 5782, indexed by day (index 0 unused).
func omerEvents() []omer.OmerEvent {
	events := make([]omer.OmerEvent, 50)
	startAbs := hdate.MustNew(5782, hdate.Nisan, 16).Abs()
	for i := 1; i <= 49; i++ {
		events[i] = omer.MustNewOmerEvent(hdate.MustFromRD(startAbs+greg.RD(i)-1), i)
	}
	return events
}

func TestTodayIsEn(t *testing.T) {
	actual := make([]string, 50)
	for i, ev := range omerEvents()[1:] {
		actual[i+1] = ev.TodayIs("en")
	}
	assert.Equal(t, coreTodayIsEn, actual)
}

func TestTodayIsHe(t *testing.T) {
	actual := make([]string, 50)
	for i, ev := range omerEvents()[1:] {
		actual[i+1] = ev.TodayIs("he")
	}
	assert.Equal(t, coreTodayIsHe, actual)
}

func TestTodayIsHeNoNikud(t *testing.T) {
	for i, ev := range omerEvents()[1:] {
		assert.Equal(t, locales.HebrewStripNikkud(coreTodayIsHe[i+1]), ev.TodayIs("he-x-NoNikud"))
	}
}

func TestSefiraHe(t *testing.T) {
	actual := make([]string, 50)
	for i, ev := range omerEvents()[1:] {
		actual[i+1] = ev.Sefira("he")
	}
	assert.Equal(t, coreSefiraHe, actual)
}

func TestSefiraHeNoNikud(t *testing.T) {
	for i, ev := range omerEvents()[1:] {
		assert.Equal(t, locales.HebrewStripNikkud(coreSefiraHe[i+1]), ev.Sefira("he-x-NoNikud"))
	}
}

func TestEmoji(t *testing.T) {
	expected := []string{
		"",
		"①", "②", "③", "④", "⑤", "⑥", "⑦",
		"⑧", "⑨", "⑩", "⑪", "⑫", "⑬", "⑭",
		"⑮", "⑯", "⑰", "⑱", "⑲", "⑳", "㉑",
		"㉒", "㉓", "㉔", "㉕", "㉖", "㉗", "㉘",
		"㉙", "㉚", "㉛", "㉜", "㉝", "㉞", "㉟",
		"㊱", "㊲", "㊳", "㊴", "㊵", "㊶", "㊷",
		"㊸", "㊹", "㊺", "㊻", "㊼", "㊽", "㊾",
	}
	actual := make([]string, 50)
	start := hdate.MustNew(5782, hdate.Nisan, 16)
	startAbs := start.Abs()
	for i := 1; i <= 49; i++ {
		abs := startAbs + greg.RD(i) - 1
		ev := omer.MustNewOmerEvent(hdate.MustFromRD(abs), i)
		actual[i] = ev.Emoji()
	}
	assert.Equal(t, expected, actual)
}

func ExampleOmerEvent_Emoji() {
	omer := omer.MustNewOmerEvent(hdate.MustNew(5770, hdate.Nisan, 28), 13)
	fmt.Println(omer.Emoji())
	// Output: ⑬
}

func ExampleOmerEvent_TodayIs() {
	omer := omer.MustNewOmerEvent(hdate.MustNew(5770, hdate.Nisan, 28), 13)
	fmt.Println(omer.TodayIs("en"))
	fmt.Println(omer.TodayIs("he"))
	fmt.Println(omer.TodayIs("he-x-NoNikud"))
	// Output:
	// Today is 13 days, which are 1 week and 6 days of the Omer
	// הַיּוֹם שְׁלוֹשָׁה עָשָׂר יוֹם, שֶׁהֵם שָׁבֽוּעַ אֶחָד וְשִׁשָּׁה יָמִים לָעֽוֹמֶר
	// היום שלושה עשר יום, שהם שבוע אחד וששה ימים לעומר
}

func TestRenderBrief(t *testing.T) {
	ev := omer.MustNewOmerEvent(hdate.MustNew(5786, hdate.Iyyar, 7), 22)
	assert.Equal(t, "22nd day of the Omer", ev.Render("en"))
	assert.Equal(t, "Omer day 22", ev.RenderBrief("en"))
	assert.Equal(t, "עוֹמֶר יוֹם 22", ev.RenderBrief("he"))
}

func TestNewOmerEventRange(t *testing.T) {
	hd := hdate.MustNew(5786, hdate.Nisan, 16)
	for _, day := range []int{-1, 0, 50, 1000} {
		_, err := omer.NewOmerEvent(hd, day)
		assert.True(t, errors.Is(err, omer.ErrOmerDay), "day %d", day)
		assert.Panics(t, func() { omer.MustNewOmerEvent(hd, day) })
	}
	for _, day := range []int{1, 7, 49} {
		ev, err := omer.NewOmerEvent(hd, day)
		assert.NoError(t, err)
		assert.Equal(t, day, ev.OmerDay)
		assert.Equal(t, ev, omer.MustNewOmerEvent(hd, day))
	}
}

func TestDay(t *testing.T) {
	// Compare with the count from 16 Nisan by day number, over leap and
	// common years of every length.
	for year := 5700; year <= 5800; year++ {
		begin := hdate.MustToRD(year, hdate.Nisan, 16)
		start := hdate.MustToRD(year, hdate.Nisan, 1)
		end := hdate.MustToRD(year, hdate.Tamuz, 1)
		for abs := start; abs < end; abs++ {
			hd := hdate.MustFromRD(abs)
			want := 0
			if n := int(abs - begin + 1); n >= 1 && n <= 49 {
				want = n
			}
			assert.Equal(t, want, omer.Day(hd), "%v", hd)
		}
	}
	assert.Equal(t, 0, omer.Day(hdate.MustNew(5787, hdate.Tishrei, 20)))
}

func ExampleDay() {
	fmt.Println(omer.Day(hdate.MustNew(5786, hdate.Nisan, 15)))
	fmt.Println(omer.Day(hdate.MustNew(5786, hdate.Nisan, 16)))
	fmt.Println(omer.Day(hdate.MustNew(5786, hdate.Iyyar, 18)))
	fmt.Println(omer.Day(hdate.MustNew(5786, hdate.Sivan, 5)))
	fmt.Println(omer.Day(hdate.MustNew(5786, hdate.Sivan, 6)))
	// Output:
	// 0
	// 1
	// 33
	// 49
	// 0
}
