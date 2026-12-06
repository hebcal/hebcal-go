package molad_test

import (
	"fmt"
	"testing"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/molad"
	"github.com/stretchr/testify/assert"
)

func ExampleNew() {
	month := hdate.Iyyar
	molad := molad.New(5783, month)
	dayOfWeek := molad.Date.Weekday().String()
	fmt.Printf("Molad %s: %s, %d minutes and %d chalakim after %d:00",
		month.String(), dayOfWeek,
		molad.Minutes, molad.Chalakim, molad.Hours)
	// Output: Molad Iyyar: Thursday, 8 minutes and 13 chalakim after 14:00
}

func TestMoladEvent_Render(t *testing.T) {
	month := hdate.Iyyar
	molad := molad.New(5783, month)
	hd := hdate.MustNew(5783, hdate.Nisan, 24)
	ev := event.NewMoladEvent(hd, molad, month.String(), "US", event.ClockAuto)
	assert.Equal(t, "Molad Iyyar: Thursday, 2:08pm and 13 chalakim", ev.Render("en"))
	assert.Equal(t, "מוֹלָד הָלְּבָנָה אִיָּיר יִהְיֶה בַּיּוֹם חֲמִישִׁי בשָׁבוּעַ, בְּשָׁעָה 14 בַּצׇּהֳרַיִים, ו-8 דַּקּוֹת ו-13 חֲלָקִים", ev.Render("he"))
	assert.Equal(t, "מולד הלבנה אייר יהיה ביום חמישי בשבוע, בשעה 14 בצהריים, ו-8 דקות ו-13 חלקים", ev.Render("he-x-NoNikud"))
	// A 24-hour country (e.g. IL) omits the am/pm suffix.
	evIL := event.NewMoladEvent(hd, molad, month.String(), "IL", event.ClockAuto)
	assert.Equal(t, "Molad Iyyar: Thursday, 14:08 and 13 chalakim", evIL.Render("en"))
}

// The chalakim since Molad Tohu overflow an int32 after about Hebrew year
// 227 (123,064,052,965 for Tishrei 13000); they stay int64, and only the day
// number becomes a greg.RD. The expected values were computed independently
// with arbitrary-precision integers.
func TestMoladFarFuture(t *testing.T) {
	m := molad.New(13000, hdate.Tishrei)
	assert.Equal(t, greg.RD(3374413), m.Date.Abs())
	assert.Equal(t, 7, m.Hours)
	assert.Equal(t, 11, m.Minutes)
	assert.Equal(t, 7, m.Chalakim)
	// the last month of the last supported year still works
	m = molad.New(hdate.MaxYear, hdate.Elul)
	assert.Equal(t, hdate.MaxYear, m.Date.Year())
	assert.Panics(t, func() { molad.New(hdate.MaxYear+1, hdate.Tishrei) })
	assert.Panics(t, func() { molad.New(0, hdate.Tishrei) })
}
