package hebcal_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/hdate"
	"github.com/stretchr/testify/assert"

	"github.com/hebcal/hebcal-go/dailylearning"
	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/hebcal"
	"github.com/hebcal/hebcal-go/zmanim"
)

func hd2iso(hd hdate.HDate) string {
	year, month, day := hd.Greg()
	d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	return d.Format(time.RFC3339)[:10]
}

func checkEvents(
	t *testing.T,
	locale string,
	opts *hebcal.Options,
	want []string,
) {
	events, err := hebcal.HebrewCalendar(opts)
	assert.NoError(t, err)
	got := make([]string, 0, len(events))
	for _, ev := range events {
		line := fmt.Sprintf("%s %s", hd2iso(ev.Date()), ev.Render(locale))
		got = append(got, line)
	}
	assert.Equal(t, want, got)
}

func TestHebrewCalendar(t *testing.T) {
	opts := &hebcal.Options{
		Year:         2022,
		Month:        time.April,
		IsHebrewYear: false,
	}
	checkEvents(t, "en", opts, []string{
		"2022-04-02 Shabbat HaChodesh",
		"2022-04-02 Rosh Chodesh Nisan",
		"2022-04-09 Shabbat HaGadol",
		"2022-04-11 Yom HaAliyah",
		"2022-04-15 Ta’anit Bechorot",
		"2022-04-15 Erev Pesach",
		"2022-04-16 Pesach I",
		"2022-04-17 Pesach II",
		"2022-04-18 Pesach III (CH’’M)",
		"2022-04-19 Pesach IV (CH’’M)",
		"2022-04-20 Pesach V (CH’’M)",
		"2022-04-21 Pesach VI (CH’’M)",
		"2022-04-22 Pesach VII",
		"2022-04-23 Pesach VIII",
		"2022-04-28 Yom HaShoah",
	})
}

func TestHebrewCalendarSedrotOnly(t *testing.T) {
	opts := &hebcal.Options{
		NoHolidays:   true,
		Sedrot:       true,
		Year:         5783,
		IsHebrewYear: true,
	}
	checkEvents(t, "en", opts, []string{
		"2022-10-01 Parashat Vayeilech",
		"2022-10-08 Parashat Ha’azinu",
		"2022-10-22 Parashat Bereshit",
		"2022-10-29 Parashat Noach",
		"2022-11-05 Parashat Lech-Lecha",
		"2022-11-12 Parashat Vayera",
		"2022-11-19 Parashat Chayei Sara",
		"2022-11-26 Parashat Toldot",
		"2022-12-03 Parashat Vayetzei",
		"2022-12-10 Parashat Vayishlach",
		"2022-12-17 Parashat Vayeshev",
		"2022-12-24 Parashat Miketz",
		"2022-12-31 Parashat Vayigash",
		"2023-01-07 Parashat Vayechi",
		"2023-01-14 Parashat Shemot",
		"2023-01-21 Parashat Vaera",
		"2023-01-28 Parashat Bo",
		"2023-02-04 Parashat Beshalach",
		"2023-02-11 Parashat Yitro",
		"2023-02-18 Parashat Mishpatim",
		"2023-02-25 Parashat Terumah",
		"2023-03-04 Parashat Tetzaveh",
		"2023-03-11 Parashat Ki Tisa",
		"2023-03-18 Parashat Vayakhel-Pekudei",
		"2023-03-25 Parashat Vayikra",
		"2023-04-01 Parashat Tzav",
		"2023-04-15 Parashat Shmini",
		"2023-04-22 Parashat Tazria-Metzora",
		"2023-04-29 Parashat Achrei Mot-Kedoshim",
		"2023-05-06 Parashat Emor",
		"2023-05-13 Parashat Behar-Bechukotai",
		"2023-05-20 Parashat Bamidbar",
		"2023-06-03 Parashat Nasso",
		"2023-06-10 Parashat Beha’alotcha",
		"2023-06-17 Parashat Sh’lach",
		"2023-06-24 Parashat Korach",
		"2023-07-01 Parashat Chukat-Balak",
		"2023-07-08 Parashat Pinchas",
		"2023-07-15 Parashat Matot-Masei",
		"2023-07-22 Parashat Devarim",
		"2023-07-29 Parashat Vaetchanan",
		"2023-08-05 Parashat Eikev",
		"2023-08-12 Parashat Re’eh",
		"2023-08-19 Parashat Shoftim",
		"2023-08-26 Parashat Ki Teitzei",
		"2023-09-02 Parashat Ki Tavo",
		"2023-09-09 Parashat Nitzavim-Vayeilech",
	})
}

func TestHebrewCalendarCandles(t *testing.T) {
	loc := zmanim.LookupCity("Chicago")
	opts := &hebcal.Options{
		Start:          hdate.MustNew(5782, hdate.Elul, 25),
		End:            hdate.MustNew(5783, hdate.Tishrei, 8),
		CandleLighting: true,
		Location:       loc,
		HavdalahMins:   50,
	}
	checkEvents(t, "en", opts, []string{
		"2022-09-23 Candle lighting: 6:27pm",
		"2022-09-24 Havdalah (50 min): 7:34pm",
		"2022-09-25 Erev Rosh Hashana",
		"2022-09-25 Candle lighting: 6:24pm",
		"2022-09-26 Rosh Hashana 5783",
		"2022-09-26 Candle lighting: 7:31pm",
		"2022-09-27 Rosh Hashana II",
		"2022-09-27 Havdalah (50 min): 7:29pm",
		"2022-09-28 Fast begins: 5:22am",
		"2022-09-28 Tzom Gedaliah",
		"2022-09-28 Fast ends: 7:11pm",
		"2022-09-30 Candle lighting: 6:15pm",
		"2022-10-01 Shabbat Shuva",
		"2022-10-01 Havdalah (50 min): 7:22pm",
	})
}

// SuppressHavdalah drops every Havdalah event (Saturday night and the end of
// yom tov) while leaving candle-lighting and everything else untouched, matching
// @hebcal/core's behavior when havdalahMins===0.
func TestHebrewCalendarSuppressHavdalah(t *testing.T) {
	loc := zmanim.LookupCity("Chicago")
	base := hebcal.Options{
		Start:          hdate.MustNew(5782, hdate.Elul, 25),
		End:            hdate.MustNew(5783, hdate.Tishrei, 8),
		CandleLighting: true,
		Location:       loc,
	}
	full, err := hebcal.HebrewCalendar(&base)
	assert.NoError(t, err)
	optsSup := base
	optsSup.SuppressHavdalah = true
	suppressed, err := hebcal.HebrewCalendar(&optsSup)
	assert.NoError(t, err)

	isHavdalah := func(ev event.CalEvent) bool {
		te, ok := ev.(hebcal.TimedEvent)
		return ok && te.Desc() == "Havdalah"
	}
	// Suppressing must remove at least one Havdalah, and leave no Havdalah behind.
	var removed int
	for _, ev := range full {
		if isHavdalah(ev) {
			removed++
		}
	}
	assert.Greater(t, removed, 0, "test window should contain Havdalah events")
	for _, ev := range suppressed {
		assert.False(t, isHavdalah(ev), "Havdalah should have been suppressed")
	}
	// Everything that is not a Havdalah is kept, unchanged and in order.
	assert.Equal(t, len(full)-removed, len(suppressed))
	var j int
	for _, ev := range full {
		if isHavdalah(ev) {
			continue
		}
		got := fmt.Sprintf("%s %s", hd2iso(suppressed[j].Date()), suppressed[j].Render("en"))
		want := fmt.Sprintf("%s %s", hd2iso(ev.Date()), ev.Render("en"))
		assert.Equal(t, want, got)
		j++
	}
}

func TestHebrewCalendarChanukahCandles(t *testing.T) {
	loc := zmanim.LookupCity("Jerusalem")
	opts := &hebcal.Options{
		Start:          hdate.MustNew(5783, hdate.Kislev, 24),
		End:            hdate.MustNew(5783, hdate.Tevet, 2),
		CandleLighting: true,
		Location:       loc,
	}
	checkEvents(t, "en", opts, []string{
		"2022-12-18 Chanukah: 1 Candle: 16:57",
		"2022-12-19 Chanukah: 2 Candles: 16:57",
		"2022-12-20 Chanukah: 3 Candles: 16:58",
		"2022-12-21 Chanukah: 4 Candles: 16:58",
		"2022-12-22 Chanukah: 5 Candles: 16:59",
		"2022-12-23 Chanukah: 6 Candles: 16:00",
		"2022-12-23 Candle lighting: 16:00",
		"2022-12-24 Chag HaBanot",
		"2022-12-24 Rosh Chodesh Tevet",
		"2022-12-24 Chanukah: 7 Candles: 17:21",
		"2022-12-24 Havdalah: 17:21",
		"2022-12-25 Rosh Chodesh Tevet",
		"2022-12-25 Chanukah: 8 Candles: 17:01",
		"2022-12-26 Chanukah: 8th Day",
	})
}

func TestHebrewCalendarMask(t *testing.T) {
	opts := &hebcal.Options{
		Year: 2020,
		Mask: event.RoshChodesh | event.SpecialShabbat,
	}
	checkEvents(t, "en", opts, []string{
		"2020-01-27 Rosh Chodesh Sh’vat",
		"2020-02-08 Shabbat Shirah",
		"2020-02-22 Shabbat Shekalim",
		"2020-02-25 Rosh Chodesh Adar",
		"2020-02-26 Rosh Chodesh Adar",
		"2020-03-07 Shabbat Zachor",
		"2020-03-14 Shabbat Parah",
		"2020-03-21 Shabbat HaChodesh",
		"2020-03-26 Rosh Chodesh Nisan",
		"2020-04-04 Shabbat HaGadol",
		"2020-04-24 Rosh Chodesh Iyyar",
		"2020-04-25 Rosh Chodesh Iyyar",
		"2020-05-24 Rosh Chodesh Sivan",
		"2020-06-22 Rosh Chodesh Tammuz",
		"2020-06-23 Rosh Chodesh Tammuz",
		"2020-07-22 Rosh Chodesh Av",
		"2020-07-25 Shabbat Chazon",
		"2020-08-01 Shabbat Nachamu",
		"2020-08-20 Rosh Chodesh Elul",
		"2020-08-21 Rosh Chodesh Elul",
		"2020-09-26 Shabbat Shuva",
		"2020-10-18 Rosh Chodesh Cheshvan",
		"2020-10-19 Rosh Chodesh Cheshvan",
		"2020-11-17 Rosh Chodesh Kislev",
		"2020-12-16 Rosh Chodesh Tevet",
	})
}

func ExampleHebrewCalendar() {
	loc := zmanim.LookupCity("Providence")
	opts := hebcal.Options{
		Year:           2022,
		Sedrot:         true,
		CandleLighting: true,
		Location:       loc,
		HavdalahMins:   50,
	}
	events, _ := hebcal.HebrewCalendar(&opts)
	for i := 0; i < 6; i++ {
		ev := events[i]
		dateStr := ev.Date().Gregorian().Format("Mon 02-Jan-2006")
		title := ev.Render("en")
		fmt.Println(dateStr, title)
	}
	// Output:
	// Sat 01-Jan-2022 Parashat Vaera
	// Sat 01-Jan-2022 Havdalah (50 min): 5:16pm
	// Mon 03-Jan-2022 Rosh Chodesh Sh’vat
	// Fri 07-Jan-2022 Candle lighting: 4:13pm
	// Sat 08-Jan-2022 Parashat Bo
	// Sat 08-Jan-2022 Havdalah (50 min): 5:22pm
}

func TestHebrewCalendarLocale(t *testing.T) {
	loc := zmanim.LookupCity("Providence")
	opts := &hebcal.Options{
		Sedrot:         true,
		CandleLighting: true,
		Location:       loc,
		HavdalahMins:   50,
		Start:          hdate.MustFromGregorian(2022, time.January, 1),
		End:            hdate.MustFromGregorian(2022, time.January, 8),
	}
	checkEvents(t, "es", opts, []string{
		"2022-01-01 Parashá Vaera",
		"2022-01-01 Havdalah (50 min): 5:16pm",
		"2022-01-03 Rosh Jodesh Sh’vat",
		"2022-01-07 Iluminación de velas: 4:13pm",
		"2022-01-08 Parashá Bo",
		"2022-01-08 Havdalah (50 min): 5:22pm",
	})
}

func TestNoModern(t *testing.T) {
	opts := &hebcal.Options{
		Year:             2022,
		IL:               true,
		NoMinorFast:      true,
		NoModern:         true,
		NoRoshChodesh:    true,
		NoSpecialShabbat: true,
	}
	checkEvents(t, "en", opts, []string{
		"2022-01-17 Tu BiShvat",
		"2022-02-15 Purim Katan",
		"2022-02-16 Shushan Purim Katan",
		"2022-03-16 Erev Purim",
		"2022-03-17 Purim",
		"2022-03-18 Shushan Purim",
		"2022-04-15 Erev Pesach",
		"2022-04-16 Pesach I",
		"2022-04-17 Pesach II (CH’’M)",
		"2022-04-18 Pesach III (CH’’M)",
		"2022-04-19 Pesach IV (CH’’M)",
		"2022-04-20 Pesach V (CH’’M)",
		"2022-04-21 Pesach VI (CH’’M)",
		"2022-04-22 Pesach VII",
		"2022-05-15 Pesach Sheni",
		"2022-05-19 Lag BaOmer",
		"2022-06-04 Erev Shavuot",
		"2022-06-05 Shavuot",
		"2022-08-06 Erev Tish’a B’Av",
		"2022-08-07 Tish’a B’Av (observed)",
		"2022-08-12 Tu B’Av",
		"2022-08-28 Rosh Hashana LaBehemot",
		"2022-09-17 Leil Selichot",
		"2022-09-25 Erev Rosh Hashana",
		"2022-09-26 Rosh Hashana 5783",
		"2022-09-27 Rosh Hashana II",
		"2022-10-04 Erev Yom Kippur",
		"2022-10-05 Yom Kippur",
		"2022-10-09 Erev Sukkot",
		"2022-10-10 Sukkot I",
		"2022-10-11 Sukkot II (CH’’M)",
		"2022-10-12 Sukkot III (CH’’M)",
		"2022-10-13 Sukkot IV (CH’’M)",
		"2022-10-14 Sukkot V (CH’’M)",
		"2022-10-15 Sukkot VI (CH’’M)",
		"2022-10-16 Sukkot VII (Hoshana Raba)",
		"2022-10-17 Shmini Atzeret",
		"2022-12-18 Chanukah: 1 Candle",
		"2022-12-19 Chanukah: 2 Candles",
		"2022-12-20 Chanukah: 3 Candles",
		"2022-12-21 Chanukah: 4 Candles",
		"2022-12-22 Chanukah: 5 Candles",
		"2022-12-23 Chanukah: 6 Candles",
		"2022-12-24 Chag HaBanot",
		"2022-12-24 Chanukah: 7 Candles",
		"2022-12-25 Chanukah: 8 Candles",
		"2022-12-26 Chanukah: 8th Day",
	})
}

func TestDailyZemanim(t *testing.T) {
	hd := hdate.MustNew(5782, hdate.Kislev, 23)
	loc := zmanim.LookupCity("Providence")
	opts := &hebcal.Options{
		Start:       hd,
		End:         hd,
		NoHolidays:  true,
		DailyZmanim: true,
		Location:    loc,
		Clock:       event.Clock24,
	}
	checkEvents(t, "en", opts, []string{
		"2021-11-27 Alot HaShachar: 05:21",
		"2021-11-27 Misheyakir: 05:47",
		"2021-11-27 Misheyakir Machmir: 05:54",
		"2021-11-27 Sunrise: 06:49",
		"2021-11-27 Kriat Shema, sof zeman (MGA): 08:35",
		"2021-11-27 Kriat Shema, sof zeman (GRA): 09:11",
		"2021-11-27 Tefilah, sof zeman (MGA): 09:34",
		"2021-11-27 Tefilah, sof zeman (GRA): 09:58",
		"2021-11-27 Chatzot HaYom: 11:33",
		"2021-11-27 Mincha Gedolah: 11:56",
		"2021-11-27 Mincha Ketanah: 14:18",
		"2021-11-27 Plag HaMincha: 15:17",
		"2021-11-27 Sunset: 16:16",
		"2021-11-27 Bein HaShemashot: 16:40",
		"2021-11-27 Tzeit HaKochavim: 17:02",
	})
}

func TestDailyZemanimSortedByTime(t *testing.T) {
	hd := hdate.MustNew(5780, hdate.Adar1, 13)
	opts := &hebcal.Options{
		Start:                hd,
		End:                  hd,
		CandleLighting:       true,
		DailyZmanim:          true,
		KiddushLevanaMaharil: true,
		Location:             zmanim.LookupCity("Boston"),
		Clock:                event.Clock24,
	}
	checkEvents(t, "en", opts, []string{
		"2020-03-09 Ta’anit Esther",
		"2020-03-09 Erev Purim",
		"2020-03-09 Latest Kiddush Levana: 05:42",
		"2020-03-09 Alot HaShachar: 05:42",
		"2020-03-09 Fast begins: 05:43",
		"2020-03-09 Misheyakir: 06:07",
		"2020-03-09 Misheyakir Machmir: 06:14",
		"2020-03-09 Sunrise: 07:05",
		"2020-03-09 Kriat Shema, sof zeman (MGA): 09:24",
		"2020-03-09 Kriat Shema, sof zeman (GRA): 10:00",
		"2020-03-09 Tefilah, sof zeman (MGA): 10:34",
		"2020-03-09 Tefilah, sof zeman (GRA): 10:58",
		"2020-03-09 Chatzot HaYom: 12:54",
		"2020-03-09 Mincha Gedolah: 13:24",
		"2020-03-09 Mincha Ketanah: 16:18",
		"2020-03-09 Plag HaMincha: 17:31",
		"2020-03-09 Sunset: 18:44",
		"2020-03-09 Bein HaShemashot: 19:04",
		"2020-03-09 Fast ends: 19:18",
		"2020-03-09 Tzeit HaKochavim: 19:25",
	})
}

func TestShabbatOrder(t *testing.T) {
	boston := zmanim.LookupCity("Boston")
	opts := func(hd hdate.HDate) *hebcal.Options {
		return &hebcal.Options{
			Start:            hd,
			End:              hd,
			CandleLighting:   true,
			Sedrot:           true,
			Molad:            true,
			ShabbatMevarchim: true,
			Location:         boston,
		}
	}
	checkEvents(t, "en", opts(hdate.MustNew(5781, hdate.Kislev, 26)), []string{
		"2020-12-12 Parashat Vayeshev",
		"2020-12-12 Molad Tevet: Tuesday, 4:51am and 2 chalakim",
		"2020-12-12 Shabbat Mevarchim Chodesh Tevet",
		"2020-12-12 Chanukah: 3 Candles: 4:59pm",
		"2020-12-12 Havdalah: 4:59pm",
	})
	checkEvents(t, "en", opts(hdate.MustNew(5781, hdate.Adar1, 29)), []string{
		"2021-03-13 Parashat Vayakhel-Pekudei",
		"2021-03-13 Shabbat HaChodesh",
		"2021-03-13 Molad Nisan: Saturday, 7:03pm and 5 chalakim",
		"2021-03-13 Shabbat Mevarchim Chodesh Nisan",
		"2021-03-13 Havdalah: 6:30pm",
	})
}

func TestDailyZemanim_He(t *testing.T) {
	hd := hdate.MustNew(5782, hdate.Kislev, 23)
	loc := zmanim.LookupCity("Providence")
	opts := &hebcal.Options{
		Start:       hd,
		End:         hd,
		NoHolidays:  true,
		DailyZmanim: true,
		Location:    loc,
		Clock:       event.Clock24,
	}
	checkEvents(t, "he", opts, []string{
		"2021-11-27 עֲלוֹת הַשַּׁחַר: 05:21",
		"2021-11-27 מִשֶּׁיַּכִּיר: 05:47",
		"2021-11-27 מִשֶּׁיַּכִּיר מַחמִיר: 05:54",
		"2021-11-27 הַנֵץ הַחַמָּה: 06:49",
		"2021-11-27 סוֹף זְמַן קְרִיאַת שְׁמַע מג״א: 08:35",
		"2021-11-27 סוֹף זְמַן קְרִיאַת שְׁמַע (גְּרָ״א): 09:11",
		"2021-11-27 סוֹף זְמַן תְּפִלָּה מג״א: 09:34",
		"2021-11-27 סוֹף זְמַן תְּפִלָּה (גְּרָ״א): 09:58",
		"2021-11-27 חֲצוֹת הַיּוֹם: 11:33",
		"2021-11-27 מִנְחָה גְּדוֹלָה: 11:56",
		"2021-11-27 מִנְחָה קְטַנָּה: 14:18",
		"2021-11-27 פְּלַג הַמִּנְחָה: 15:17",
		"2021-11-27 שְׁקִיעָה: 16:16",
		"2021-11-27 בֵּין הַשְּׁמָשׁוֹת: 16:40",
		"2021-11-27 צֵאת הַכּוֹכָבִים: 17:02",
	})
}

func TestDailyZemanim_Ashkenazi(t *testing.T) {
	hd := hdate.MustNew(5782, hdate.Kislev, 23)
	loc := zmanim.LookupCity("Providence")
	opts := &hebcal.Options{
		Start:       hd,
		End:         hd,
		NoHolidays:  true,
		DailyZmanim: true,
		Location:    loc,
		Clock:       event.Clock24,
	}
	checkEvents(t, "ashkenazi", opts, []string{
		"2021-11-27 Alos HaShachar: 05:21",
		"2021-11-27 Misheyakir: 05:47",
		"2021-11-27 Misheyakir Machmir: 05:54",
		"2021-11-27 Sunrise: 06:49",
		"2021-11-27 Krias Shema, sof zman (MGA): 08:35",
		"2021-11-27 Krias Shema, sof zman (GRA): 09:11",
		"2021-11-27 Tefilah, sof zman (MGA): 09:34",
		"2021-11-27 Tefilah, sof zman (GRA): 09:58",
		"2021-11-27 Chatzos: 11:33",
		"2021-11-27 Mincha Gedolah: 11:56",
		"2021-11-27 Mincha Ketanah: 14:18",
		"2021-11-27 Plag HaMincha: 15:17",
		"2021-11-27 Sunset: 16:16",
		"2021-11-27 Bein HaShemashos: 16:40",
		"2021-11-27 Tzeis HaKochavim: 17:02",
	})
}

func TestYear2(t *testing.T) {
	opts := hebcal.Options{
		Year:         2,
		IsHebrewYear: true,
		Sedrot:       true,
	}
	events, err := hebcal.HebrewCalendar(&opts)
	assert.Equal(t, nil, err)
	// Holidays only: Hebrew year 2 begins before Gregorian year 100, so
	// there are no weekly portions (as in @hebcal/core).
	assert.Equal(t, 81, len(events))
}

func TestYear1(t *testing.T) {
	opts := hebcal.Options{
		Year:         1,
		IsHebrewYear: true,
	}
	events, err := hebcal.HebrewCalendar(&opts)
	assert.Equal(t, nil, err)
	assert.Equal(t, 80, len(events))
}

func TestYearMinus1(t *testing.T) {
	opts := hebcal.Options{
		Year: -1,
	}
	events, err := hebcal.HebrewCalendar(&opts)
	assert.NoError(t, err)
	assert.NotEmpty(t, events)
	first := events[0].Date()
	last := events[len(events)-1].Date()
	fy, _, _ := first.Greg()
	ly, _, _ := last.Greg()
	assert.Equal(t, -1, fy)
	assert.Equal(t, -1, ly)
}

func TestYearMinus1NumYears2(t *testing.T) {
	opts := hebcal.Options{
		Year:     -1,
		NumYears: 2,
	}
	events, err := hebcal.HebrewCalendar(&opts)
	assert.NoError(t, err)
	assert.NotEmpty(t, events)
	first := events[0].Date()
	last := events[len(events)-1].Date()
	fy, _, _ := first.Greg()
	ly, _, _ := last.Greg()
	assert.Equal(t, -1, fy)
	assert.Equal(t, 1, ly)
}

func TestHebrewCalendarZmanimOnly(t *testing.T) {
	assert := assert.New(t)
	loc := zmanim.LookupCity("Amsterdam")
	opts := hebcal.Options{
		Start:       hdate.MustNew(5783, hdate.Sivan, 9),
		End:         hdate.MustNew(5783, hdate.Sivan, 9),
		Location:    loc,
		DailyZmanim: true,
	}
	events, err := hebcal.HebrewCalendar(&opts)
	assert.Equal(nil, err)
	assert.Equal(14, len(events)) // not 15 (no Alot HaShachar)
}

func TestHebrewCalendar1752CE(t *testing.T) {
	opts := &hebcal.Options{
		AddHebrewDates: true,
		Start:          hdate.MustNew(5512, hdate.Elul, 29),
		End:            hdate.MustNew(5513, hdate.Tishrei, 10),
	}
	checkEvents(t, "en", opts, []string{
		"1752-08-28 29th of Elul, 5512",
		"1752-08-28 Erev Rosh Hashana",
		"1752-08-29 1st of Tishrei, 5513",
		"1752-08-29 Rosh Hashana 5513",
		"1752-08-30 2nd of Tishrei, 5513",
		"1752-08-30 Rosh Hashana II",
		"1752-08-31 3rd of Tishrei, 5513",
		"1752-08-31 Tzom Gedaliah",
		"1752-09-01 4th of Tishrei, 5513",
		"1752-09-02 5th of Tishrei, 5513",
		"1752-09-14 6th of Tishrei, 5513",
		"1752-09-15 7th of Tishrei, 5513",
		"1752-09-16 8th of Tishrei, 5513",
		"1752-09-16 Shabbat Shuva",
		"1752-09-17 9th of Tishrei, 5513",
		"1752-09-17 Erev Yom Kippur",
		"1752-09-18 10th of Tishrei, 5513",
		"1752-09-18 Yom Kippur",
	})
}

func TestHebrewCalendarYahrzeit(t *testing.T) {
	opts := &hebcal.Options{
		Start:                   hdate.MustNew(5728, hdate.Tishrei, 1),
		End:                     hdate.MustNew(5728, hdate.Tishrei, 30),
		AddHebrewDatesForEvents: true,
		NoHolidays:              true,
		Yahrzeits: []hebcal.UserYahrzeit{
			// This date was chosen because of an observed bug,
			// where ev.Render("en") would replace the HolidayEvent.Desc field
			// with "Rosh Hashnanah 5728", etc. on certain special days.
			{Date: time.Date(1966, 9, 15, 0, 0, 0, 0, time.UTC), Name: "Joe Shmo"},
		},
	}
	checkEvents(t, "en", opts, []string{
		"1967-10-05 1st of Tishrei, 5728",
		"1967-10-05 Joe Shmo",
	})
}

func TestHebrewCalendarInfile(t *testing.T) {
	opts := &hebcal.Options{
		Start:                   hdate.MustNew(5728, hdate.Tishrei, 1),
		End:                     hdate.MustNew(5728, hdate.Tishrei, 30),
		AddHebrewDatesForEvents: true,
		NoHolidays:              true,
		UserEvents: []hebcal.UserEventSpec{
			// This date was chosen because of an observed bug,
			// where ev.Render("en") would replace the HolidayEvent.Desc field
			// with "Rosh Hashnanah 5728", etc. on certain special days.
			{Month: hdate.Tishrei, Day: 1, Desc: "Ben Ploni"},
		},
	}
	checkEvents(t, "en", opts, []string{
		"1967-10-05 1st of Tishrei, 5728",
		"1967-10-05 Ben Ploni",
	})
}

// A day whose only events are daily learning is not a day with events: every
// day has a reading, and AddHebrewDatesForEvents would otherwise date them all.
func TestAddHebrewDatesForEventsIgnoresLearning(t *testing.T) {
	dailylearning.AddCalendar("testLearningEveryDay", func(hd hdate.HDate, il bool) event.CalEvent {
		return event.NewHolidayEvent(hd, "Reading", event.DailyLearning, "")
	})
	opts := &hebcal.Options{
		Start:                   hdate.MustNew(5787, hdate.Tishrei, 9),
		End:                     hdate.MustNew(5787, hdate.Tishrei, 12),
		AddHebrewDatesForEvents: true,
		DailyLearning:           []string{"testLearningEveryDay"},
	}
	checkEvents(t, "en", opts, []string{
		"2026-09-20 9th of Tishrei, 5787",
		"2026-09-20 Reading",
		"2026-09-20 Erev Yom Kippur",
		"2026-09-21 10th of Tishrei, 5787",
		"2026-09-21 Yom Kippur",
		"2026-09-21 Reading",
		"2026-09-22 Reading",
		"2026-09-23 Reading",
	})
}

func TestShabbatMevarchimWithNoHolidays(t *testing.T) {
	opts := &hebcal.Options{
		Start:            hdate.MustNew(5787, hdate.Tishrei, 1),
		End:              hdate.MustNew(5787, hdate.Kislev, 30),
		NoHolidays:       true,
		ShabbatMevarchim: true,
	}
	events, err := hebcal.HebrewCalendar(opts)
	assert.NoError(t, err)
	var actual []string
	for _, ev := range events {
		actual = append(actual, hd2iso(ev.Date())+" "+ev.Render("en"))
		_, ok := ev.(event.MevarchimChodeshEvent)
		assert.True(t, ok, "%T", ev)
	}
	assert.Equal(t, []string{
		"2026-10-10 Shabbat Mevarchim Chodesh Cheshvan",
		"2026-11-07 Shabbat Mevarchim Chodesh Kislev",
		"2026-12-05 Shabbat Mevarchim Chodesh Tevet",
	}, actual)
}

func TestChanukahEmojiKeycap(t *testing.T) {
	opts := &hebcal.Options{
		Start:          hdate.MustNew(5783, hdate.Kislev, 24),
		End:            hdate.MustNew(5783, hdate.Tevet, 3),
		CandleLighting: true,
		Location:       zmanim.LookupCity("Jerusalem"),
	}
	events, err := hebcal.HebrewCalendar(opts)
	assert.NoError(t, err)
	actual := map[string]string{}
	for _, ev := range events {
		if ev.Flags().Has(event.ChanukahCandles) || ev.Render("en") == "Chanukah: 8th Day" {
			actual[ev.Render("en")] = ev.Emoji()
		}
	}
	assert.Equal(t, map[string]string{
		"Chanukah: 1 Candle: 16:57":  "🕎1️⃣",
		"Chanukah: 2 Candles: 16:57": "🕎2️⃣",
		"Chanukah: 3 Candles: 16:58": "🕎3️⃣",
		"Chanukah: 4 Candles: 16:58": "🕎4️⃣",
		"Chanukah: 5 Candles: 16:59": "🕎5️⃣",
		"Chanukah: 6 Candles: 16:00": "🕎6️⃣", // Friday
		"Chanukah: 7 Candles: 17:21": "🕎7️⃣", // Saturday
		"Chanukah: 8 Candles: 17:01": "🕎8️⃣",
		"Chanukah: 8th Day":          "🕎",
	}, actual)
}
