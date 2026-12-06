package hebcal_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hebcal/hebcal-go/hdate"
	"github.com/stretchr/testify/assert"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/hebcal"
)

func TestHolidaysForYearArrayDiaspora(t *testing.T) {
	events := hebcal.HolidaysForYear(5771, false)
	assert.Equal(t, 116, len(events))

	expected := []string{
		"2010-09-09 Rosh Hashana 5771",
		"2010-09-10 Rosh Hashana II",
		"2010-09-11 Shabbat Shuva",
		"2010-09-12 Tzom Gedaliah",
		"2010-09-17 Erev Yom Kippur",
		"2010-09-18 Yom Kippur",
		"2010-09-22 Erev Sukkot",
		"2010-09-23 Sukkot I",
		"2010-09-24 Sukkot II",
		"2010-09-25 Sukkot III (CH''M)",
		"2010-09-26 Sukkot IV (CH''M)",
		"2010-09-27 Sukkot V (CH''M)",
		"2010-09-28 Sukkot VI (CH''M)",
		"2010-09-29 Sukkot VII (Hoshana Raba)",
		"2010-09-30 Shmini Atzeret",
		"2010-10-01 Simchat Torah",
		"2010-10-02 Shabbat Mevarchim Chodesh Cheshvan",
		"2010-10-08 Rosh Chodesh Cheshvan",
		"2010-10-09 Rosh Chodesh Cheshvan",
		"2010-10-18 Ta'anit BeHaB",
		"2010-10-21 Ta'anit BeHaB",
		"2010-10-25 Ta'anit BeHaB",
		"2010-11-04 Yom Kippur Katan Kislev",
		"2010-11-04 Sigd",
		"2010-11-06 Shabbat Mevarchim Chodesh Kislev",
		"2010-11-07 Rosh Chodesh Kislev",
		"2010-11-08 Rosh Chodesh Kislev",
		"2010-12-01 Chanukah: 1 Candle",
		"2010-12-02 Chanukah: 2 Candles",
		"2010-12-03 Chanukah: 3 Candles",
		"2010-12-04 Shabbat Mevarchim Chodesh Tevet",
		"2010-12-04 Chanukah: 4 Candles",
		"2010-12-05 Chanukah: 5 Candles",
		"2010-12-06 Chanukah: 6 Candles",
		"2010-12-07 Chag HaBanot",
		"2010-12-07 Rosh Chodesh Tevet",
		"2010-12-07 Chanukah: 7 Candles",
		"2010-12-08 Rosh Chodesh Tevet",
		"2010-12-08 Chanukah: 8 Candles",
		"2010-12-09 Chanukah: 8th Day",
		"2010-12-17 Asara B'Tevet",
		"2011-01-01 Shabbat Mevarchim Chodesh Sh'vat",
		"2011-01-05 Yom Kippur Katan Sh'vat",
		"2011-01-06 Rosh Chodesh Sh'vat",
		"2011-01-15 Shabbat Shirah",
		"2011-01-20 Tu BiShvat",
		"2011-01-29 Shabbat Mevarchim Chodesh Adar I",
		"2011-02-03 Yom Kippur Katan Adar I",
		"2011-02-04 Rosh Chodesh Adar I",
		"2011-02-05 Rosh Chodesh Adar I",
		"2011-02-18 Purim Katan",
		"2011-02-19 Shushan Purim Katan",
		"2011-03-03 Yom Kippur Katan Adar II",
		"2011-03-05 Shabbat Shekalim",
		"2011-03-05 Shabbat Mevarchim Chodesh Adar II",
		"2011-03-06 Rosh Chodesh Adar II",
		"2011-03-07 Rosh Chodesh Adar II",
		"2011-03-17 Ta'anit Esther",
		"2011-03-19 Shabbat Zachor",
		"2011-03-19 Erev Purim",
		"2011-03-20 Purim",
		"2011-03-21 Shushan Purim",
		"2011-03-26 Shabbat Parah",
		"2011-04-02 Shabbat HaChodesh",
		"2011-04-02 Shabbat Mevarchim Chodesh Nisan",
		"2011-04-04 Yom Kippur Katan Nisan",
		"2011-04-05 Rosh Chodesh Nisan",
		"2011-04-16 Shabbat HaGadol",
		"2011-04-18 Ta'anit Bechorot",
		"2011-04-18 Erev Pesach",
		"2011-04-19 Pesach I",
		"2011-04-20 Pesach II",
		"2011-04-21 Pesach III (CH''M)",
		"2011-04-22 Pesach IV (CH''M)",
		"2011-04-23 Pesach V (CH''M)",
		"2011-04-24 Pesach VI (CH''M)",
		"2011-04-25 Pesach VII",
		"2011-04-26 Pesach VIII",
		"2011-04-30 Shabbat Mevarchim Chodesh Iyyar",
		"2011-05-02 Yom HaShoah",
		"2011-05-04 Rosh Chodesh Iyyar",
		"2011-05-05 Rosh Chodesh Iyyar",
		"2011-05-09 Ta'anit BeHaB",
		"2011-05-09 Yom HaZikaron",
		"2011-05-10 Yom HaAtzma'ut",
		"2011-05-12 Ta'anit BeHaB",
		"2011-05-16 Ta'anit BeHaB",
		"2011-05-18 Pesach Sheni",
		"2011-05-22 Lag BaOmer",
		"2011-05-28 Shabbat Mevarchim Chodesh Sivan",
		"2011-06-01 Yom Yerushalayim",
		"2011-06-02 Yom Kippur Katan Sivan",
		"2011-06-03 Rosh Chodesh Sivan",
		"2011-06-07 Erev Shavuot",
		"2011-06-08 Shavuot I",
		"2011-06-09 Shavuot II",
		"2011-06-25 Shabbat Mevarchim Chodesh Tammuz",
		"2011-06-30 Yom Kippur Katan Tammuz",
		"2011-07-02 Rosh Chodesh Tammuz",
		"2011-07-03 Rosh Chodesh Tammuz",
		"2011-07-19 Tzom Tammuz",
		"2011-07-30 Shabbat Mevarchim Chodesh Av",
		"2011-07-31 Yom Kippur Katan Av",
		"2011-08-01 Rosh Chodesh Av",
		"2011-08-06 Shabbat Chazon",
		"2011-08-08 Erev Tish'a B'Av",
		"2011-08-09 Tish'a B'Av",
		"2011-08-13 Shabbat Nachamu",
		"2011-08-15 Tu B'Av",
		"2011-08-27 Shabbat Mevarchim Chodesh Elul",
		"2011-08-29 Yom Kippur Katan Elul",
		"2011-08-30 Rosh Chodesh Elul",
		"2011-08-31 Rosh Hashana LaBehemot",
		"2011-08-31 Rosh Chodesh Elul",
		"2011-09-24 Leil Selichot",
		"2011-09-28 Erev Rosh Hashana",
	}

	actual := make([]string, 0, len(events))
	for _, ev := range events {
		line := fmt.Sprintf("%s %s", hd2iso(ev.Date()), ev.Desc())
		actual = append(actual, line)
	}

	assert.Equal(t, expected, actual)
}

func TestHolidaysForYearArrayIL(t *testing.T) {
	events := hebcal.HolidaysForYear(5720, true)
	assert.Equal(t, 105, len(events))

	expected := []string{
		"1959-10-03 Rosh Hashana 5720",
		"1959-10-04 Rosh Hashana II",
		"1959-10-05 Tzom Gedaliah",
		"1959-10-10 Shabbat Shuva",
		"1959-10-11 Erev Yom Kippur",
		"1959-10-12 Yom Kippur",
		"1959-10-16 Erev Sukkot",
		"1959-10-17 Sukkot I",
		"1959-10-18 Sukkot II (CH''M)",
		"1959-10-19 Sukkot III (CH''M)",
		"1959-10-20 Sukkot IV (CH''M)",
		"1959-10-21 Sukkot V (CH''M)",
		"1959-10-22 Sukkot VI (CH''M)",
		"1959-10-23 Sukkot VII (Hoshana Raba)",
		"1959-10-24 Shmini Atzeret",
		"1959-10-31 Shabbat Mevarchim Chodesh Cheshvan",
		"1959-11-01 Rosh Chodesh Cheshvan",
		"1959-11-02 Rosh Chodesh Cheshvan",
		"1959-11-09 Ta'anit BeHaB",
		"1959-11-12 Ta'anit BeHaB",
		"1959-11-16 Ta'anit BeHaB",
		"1959-11-28 Shabbat Mevarchim Chodesh Kislev",
		"1959-11-30 Yom Kippur Katan Kislev",
		"1959-12-01 Rosh Chodesh Kislev",
		"1959-12-02 Rosh Chodesh Kislev",
		"1959-12-25 Chanukah: 1 Candle",
		"1959-12-26 Shabbat Mevarchim Chodesh Tevet",
		"1959-12-26 Chanukah: 2 Candles",
		"1959-12-27 Chanukah: 3 Candles",
		"1959-12-28 Chanukah: 4 Candles",
		"1959-12-29 Chanukah: 5 Candles",
		"1959-12-30 Chanukah: 6 Candles",
		"1959-12-31 Chag HaBanot",
		"1959-12-31 Rosh Chodesh Tevet",
		"1959-12-31 Chanukah: 7 Candles",
		"1960-01-01 Rosh Chodesh Tevet",
		"1960-01-01 Chanukah: 8 Candles",
		"1960-01-02 Chanukah: 8th Day",
		"1960-01-10 Asara B'Tevet",
		"1960-01-23 Shabbat Mevarchim Chodesh Sh'vat",
		"1960-01-28 Yom Kippur Katan Sh'vat",
		"1960-01-30 Rosh Chodesh Sh'vat",
		"1960-02-13 Shabbat Shirah",
		"1960-02-13 Tu BiShvat",
		"1960-02-25 Yom Kippur Katan Adar",
		"1960-02-27 Shabbat Shekalim",
		"1960-02-27 Shabbat Mevarchim Chodesh Adar",
		"1960-02-28 Rosh Chodesh Adar",
		"1960-02-29 Rosh Chodesh Adar",
		"1960-03-10 Ta'anit Esther",
		"1960-03-12 Shabbat Zachor",
		"1960-03-12 Erev Purim",
		"1960-03-13 Purim",
		"1960-03-14 Shushan Purim",
		"1960-03-19 Shabbat Parah",
		"1960-03-26 Shabbat HaChodesh",
		"1960-03-26 Shabbat Mevarchim Chodesh Nisan",
		"1960-03-28 Yom Kippur Katan Nisan",
		"1960-03-29 Rosh Chodesh Nisan",
		"1960-04-09 Shabbat HaGadol",
		"1960-04-11 Ta'anit Bechorot",
		"1960-04-11 Erev Pesach",
		"1960-04-12 Pesach I",
		"1960-04-13 Pesach II (CH''M)",
		"1960-04-14 Pesach III (CH''M)",
		"1960-04-15 Pesach IV (CH''M)",
		"1960-04-16 Pesach V (CH''M)",
		"1960-04-17 Pesach VI (CH''M)",
		"1960-04-18 Pesach VII",
		"1960-04-23 Shabbat Mevarchim Chodesh Iyyar",
		"1960-04-25 Yom HaShoah",
		"1960-04-27 Rosh Chodesh Iyyar",
		"1960-04-28 Rosh Chodesh Iyyar",
		"1960-05-01 Yom HaZikaron",
		"1960-05-02 Ta'anit BeHaB",
		"1960-05-02 Yom HaAtzma'ut",
		"1960-05-05 Ta'anit BeHaB",
		"1960-05-09 Ta'anit BeHaB",
		"1960-05-11 Pesach Sheni",
		"1960-05-15 Lag BaOmer",
		"1960-05-21 Shabbat Mevarchim Chodesh Sivan",
		"1960-05-26 Yom Kippur Katan Sivan",
		"1960-05-27 Rosh Chodesh Sivan",
		"1960-05-31 Erev Shavuot",
		"1960-06-01 Shavuot",
		"1960-06-18 Shabbat Mevarchim Chodesh Tammuz",
		"1960-06-23 Yom Kippur Katan Tammuz",
		"1960-06-25 Rosh Chodesh Tammuz",
		"1960-06-26 Rosh Chodesh Tammuz",
		"1960-07-12 Tzom Tammuz",
		"1960-07-23 Shabbat Mevarchim Chodesh Av",
		"1960-07-24 Yom Kippur Katan Av",
		"1960-07-25 Rosh Chodesh Av",
		"1960-07-30 Shabbat Chazon",
		"1960-08-01 Erev Tish'a B'Av",
		"1960-08-02 Tish'a B'Av",
		"1960-08-06 Shabbat Nachamu",
		"1960-08-08 Tu B'Av",
		"1960-08-20 Shabbat Mevarchim Chodesh Elul",
		"1960-08-22 Yom Kippur Katan Elul",
		"1960-08-23 Rosh Chodesh Elul",
		"1960-08-24 Rosh Hashana LaBehemot",
		"1960-08-24 Rosh Chodesh Elul",
		"1960-09-17 Leil Selichot",
		"1960-09-21 Erev Rosh Hashana",
	}

	actual := make([]string, 0, len(events))
	for _, ev := range events {
		line := fmt.Sprintf("%s %s", hd2iso(ev.Date()), ev.Desc())
		actual = append(actual, line)
	}

	assert.Equal(t, expected, actual)
}

func TestHolidaysForYearArrayDiasporaAshkenazi(t *testing.T) {
	events := hebcal.HolidaysForYear(5771, false)
	assert.Equal(t, 116, len(events))

	expected := []string{
		"2010-09-09 Rosh Hashana 5771",
		"2010-09-10 Rosh Hashana II",
		"2010-09-11 Shabbos Shuvah",
		"2010-09-12 Tzom Gedaliah",
		"2010-09-17 Erev Yom Kippur",
		"2010-09-18 Yom Kippur",
		"2010-09-22 Erev Sukkos",
		"2010-09-23 Sukkos I",
		"2010-09-24 Sukkos II",
		"2010-09-25 Sukkos III (CH’’M)",
		"2010-09-26 Sukkos IV (CH’’M)",
		"2010-09-27 Sukkos V (CH’’M)",
		"2010-09-28 Sukkos VI (CH’’M)",
		"2010-09-29 Sukkos VII (Hoshana Raba)",
		"2010-09-30 Shmini Atzeres",
		"2010-10-01 Simchas Torah",
		"2010-10-02 Shabbos Mevorchim Chodesh Cheshvan",
		"2010-10-08 Rosh Chodesh Cheshvan",
		"2010-10-09 Rosh Chodesh Cheshvan",
		"2010-10-18 Ta’anis BeHaB",
		"2010-10-21 Ta’anis BeHaB",
		"2010-10-25 Ta’anis BeHaB",
		"2010-11-04 Yom Kippur Katan Kislev",
		"2010-11-04 Sigd",
		"2010-11-06 Shabbos Mevorchim Chodesh Kislev",
		"2010-11-07 Rosh Chodesh Kislev",
		"2010-11-08 Rosh Chodesh Kislev",
		"2010-12-01 Chanukah: 1 Candle",
		"2010-12-02 Chanukah: 2 Candles",
		"2010-12-03 Chanukah: 3 Candles",
		"2010-12-04 Shabbos Mevorchim Chodesh Teves",
		"2010-12-04 Chanukah: 4 Candles",
		"2010-12-05 Chanukah: 5 Candles",
		"2010-12-06 Chanukah: 6 Candles",
		"2010-12-07 Chag HaBanot",
		"2010-12-07 Rosh Chodesh Teves",
		"2010-12-07 Chanukah: 7 Candles",
		"2010-12-08 Rosh Chodesh Teves",
		"2010-12-08 Chanukah: 8 Candles",
		"2010-12-09 Chanukah: 8th Day",
		"2010-12-17 Asara B’Teves",
		"2011-01-01 Shabbos Mevorchim Chodesh Sh’vat",
		"2011-01-05 Yom Kippur Katan Sh’vat",
		"2011-01-06 Rosh Chodesh Sh’vat",
		"2011-01-15 Shabbos Shirah",
		"2011-01-20 Tu BiShvat",
		"2011-01-29 Shabbos Mevorchim Chodesh Adar I",
		"2011-02-03 Yom Kippur Katan Adar I",
		"2011-02-04 Rosh Chodesh Adar I",
		"2011-02-05 Rosh Chodesh Adar I",
		"2011-02-18 Purim Koton",
		"2011-02-19 Shushan Purim Koton",
		"2011-03-03 Yom Kippur Katan Adar II",
		"2011-03-05 Shabbos Shekalim",
		"2011-03-05 Shabbos Mevorchim Chodesh Adar II",
		"2011-03-06 Rosh Chodesh Adar II",
		"2011-03-07 Rosh Chodesh Adar II",
		"2011-03-17 Ta’anis Esther",
		"2011-03-19 Shabbos Zachor",
		"2011-03-19 Erev Purim",
		"2011-03-20 Purim",
		"2011-03-21 Shushan Purim",
		"2011-03-26 Shabbos Parah",
		"2011-04-02 Shabbos HaChodesh",
		"2011-04-02 Shabbos Mevorchim Chodesh Nisan",
		"2011-04-04 Yom Kippur Katan Nisan",
		"2011-04-05 Rosh Chodesh Nisan",
		"2011-04-16 Shabbos HaGadol",
		"2011-04-18 Ta’anis Bechoros",
		"2011-04-18 Erev Pesach",
		"2011-04-19 Pesach I",
		"2011-04-20 Pesach II",
		"2011-04-21 Pesach III (CH’’M)",
		"2011-04-22 Pesach IV (CH’’M)",
		"2011-04-23 Pesach V (CH’’M)",
		"2011-04-24 Pesach VI (CH’’M)",
		"2011-04-25 Pesach VII",
		"2011-04-26 Pesach VIII",
		"2011-04-30 Shabbos Mevorchim Chodesh Iyyar",
		"2011-05-02 Yom HaShoah",
		"2011-05-04 Rosh Chodesh Iyyar",
		"2011-05-05 Rosh Chodesh Iyyar",
		"2011-05-09 Ta’anis BeHaB",
		"2011-05-09 Yom HaZikaron",
		"2011-05-10 Yom HaAtzma’ut",
		"2011-05-12 Ta’anis BeHaB",
		"2011-05-16 Ta’anis BeHaB",
		"2011-05-18 Pesach Sheni",
		"2011-05-22 Lag BaOmer",
		"2011-05-28 Shabbos Mevorchim Chodesh Sivan",
		"2011-06-01 Yom Yerushalayim",
		"2011-06-02 Yom Kippur Katan Sivan",
		"2011-06-03 Rosh Chodesh Sivan",
		"2011-06-07 Erev Shavuos",
		"2011-06-08 Shavuos I",
		"2011-06-09 Shavuos II",
		"2011-06-25 Shabbos Mevorchim Chodesh Tammuz",
		"2011-06-30 Yom Kippur Katan Tammuz",
		"2011-07-02 Rosh Chodesh Tammuz",
		"2011-07-03 Rosh Chodesh Tammuz",
		"2011-07-19 Tzom Tammuz",
		"2011-07-30 Shabbos Mevorchim Chodesh Av",
		"2011-07-31 Yom Kippur Katan Av",
		"2011-08-01 Rosh Chodesh Av",
		"2011-08-06 Shabbos Chazon",
		"2011-08-08 Erev Tish’a B’Av",
		"2011-08-09 Tish’a B’Av",
		"2011-08-13 Shabbos Nachamu",
		"2011-08-15 Tu B’Av",
		"2011-08-27 Shabbos Mevorchim Chodesh Elul",
		"2011-08-29 Yom Kippur Katan Elul",
		"2011-08-30 Rosh Chodesh Elul",
		"2011-08-31 Rosh Hashana LaBeheimos",
		"2011-08-31 Rosh Chodesh Elul",
		"2011-09-24 Leil Selichos",
		"2011-09-28 Erev Rosh Hashana",
	}

	actual := make([]string, 0, len(events))
	for _, ev := range events {
		line := fmt.Sprintf("%s %s", hd2iso(ev.Date()), ev.Render("ashkenazi"))
		actual = append(actual, line)
	}

	assert.Equal(t, expected, actual)
}

func TestModernILHolidays(t *testing.T) {
	events0Israel := hebcal.HolidaysForYear(5783, true)
	eventsIsrael := make([]event.HolidayEvent, 0, 12)
	for _, ev := range events0Israel {
		if ev.Flags().Has(event.ModernHoliday) {
			eventsIsrael = append(eventsIsrael, ev)
		}
	}
	actualIsrael := make([]string, 0, len(eventsIsrael))
	for _, ev := range eventsIsrael {
		line := fmt.Sprintf("%s %s", hd2iso(ev.Date()), ev.Desc())
		// fmt.Printf("\"%s\",\n", line)
		actualIsrael = append(actualIsrael, line)
	}
	expectedIsrael := []string{
		"2022-11-01 Yom HaAliyah School Observance",
		"2022-11-06 Yitzhak Rabin Memorial Day",
		"2022-11-23 Sigd",
		"2022-11-30 Ben-Gurion Day",
		"2023-01-12 Hebrew Language Day",
		"2023-02-21 Family Day",
		"2023-04-01 Yom HaAliyah",
		"2023-04-18 Yom HaShoah",
		"2023-04-25 Yom HaZikaron",
		"2023-04-26 Yom HaAtzma'ut",
		"2023-05-01 Herzl Day",
		"2023-05-19 Yom Yerushalayim",
		"2023-07-18 Jabotinsky Day",
	}
	assert.Equal(t, expectedIsrael, actualIsrael)

	events0Diaspora := hebcal.HolidaysForYear(5783, false)
	eventsDiaspora := make([]event.HolidayEvent, 0, 12)
	for _, ev := range events0Diaspora {
		if ev.Flags().Has(event.ModernHoliday) {
			eventsDiaspora = append(eventsDiaspora, ev)
		}
	}
	actualDiaspora := make([]string, 0, len(eventsDiaspora))
	for _, ev := range eventsDiaspora {
		line := fmt.Sprintf("%s %s", hd2iso(ev.Date()), ev.Desc())
		// fmt.Printf("\"%s\",\n", line)
		actualDiaspora = append(actualDiaspora, line)
	}
	expectedDiaspora := []string{
		"2022-11-23 Sigd",
		"2023-04-01 Yom HaAliyah",
		"2023-04-18 Yom HaShoah",
		"2023-04-25 Yom HaZikaron",
		"2023-04-26 Yom HaAtzma'ut",
		"2023-05-19 Yom Yerushalayim",
	}
	assert.Equal(t, expectedDiaspora, actualDiaspora)
}

func TestModernFriSatMovetoThu(t *testing.T) {
	events := hebcal.HolidaysForYear(5781, true)
	var rabinDay event.HolidayEvent
	for _, ev := range events {
		if ev.Desc() == "Yitzhak Rabin Memorial Day" {
			rabinDay = ev
		}
	}
	assert.Equal(t, "2020-10-29", hd2iso(rabinDay.Date()))
}

func TestSwordsOfIronWarMemorialDay(t *testing.T) {
	const desc = "Swords of Iron War Memorial Day"
	find := func(year int, il bool) *event.HolidayEvent {
		for _, ev := range hebcal.HolidaysForYear(year, il) {
			if ev.Desc() == desc {
				return &ev
			}
		}
		return nil
	}
	assert.Nil(t, find(5785, true))
	// 24 Tishrei 5787 falls on a Monday, so it is observed on the day itself
	ev := find(5787, true)
	assert.NotNil(t, ev)
	assert.Equal(t, "24 Tishrei 5787", ev.Date().String())
	assert.Equal(t, "2026-10-05", hd2iso(ev.Date()))
	assert.Equal(t, event.ModernHoliday, ev.Flags())
	assert.Equal(t, "🇮🇱", ev.Emoji())
	// also observed in the Diaspora
	ev = find(5787, false)
	assert.NotNil(t, ev)
	assert.Equal(t, "2026-10-05", hd2iso(ev.Date()))
	// 24 Tishrei 5789 falls on Shabbat, so it is postponed to Sunday
	ev = find(5789, true)
	assert.NotNil(t, ev)
	assert.Equal(t, "25 Tishrei 5789", ev.Date().String())
	assert.Equal(t, "2028-10-15", hd2iso(ev.Date()))
	assert.Equal(t, "Sunday", ev.Date().Weekday().String())
}

func TestBirkatHachamah(t *testing.T) {
	const birkatHachamah = "Birkat Hachamah"
	actual := make([]int, 0, 10)
	for year := 5650; year < 5920; year++ {
		events := hebcal.HolidaysForYear(year, false)
		for _, ev := range events {
			if ev.Desc() == birkatHachamah {
				actual = append(actual, year)
			}
		}
	}
	expected := []int{5657, 5685, 5713, 5741, 5769, 5797, 5825, 5853, 5881, 5909}
	assert.Equal(t, expected, actual)

	events := hebcal.HolidaysForYear(5965, false)
	var hd hdate.HDate
	for _, ev := range events {
		if ev.Desc() == birkatHachamah {
			hd = ev.Date()
		}
	}
	assert.Equal(t, "19 Nisan 5965", hd.String())

	hd = hdate.HDate{}
	events = hebcal.HolidaysForYear(5993, false)
	for _, ev := range events {
		if ev.Desc() == birkatHachamah {
			hd = ev.Date()
		}
	}
	assert.Equal(t, "29 Adar II 5993", hd.String())
}

func TestPurimMeshulash(t *testing.T) {
	actual := make([]string, 0, 10)
	events := hebcal.HolidaysForYear(5781, true)
	for _, ev := range events {
		if ev.Date().Month() == hdate.Adar1 && ev.Date().Day() >= 13 &&
			ev.Date().Day() <= 17 {
			line := fmt.Sprintf(
				"%s / %s / %s",
				hd2iso(ev.Date()),
				ev.Date().String(),
				ev.Desc(),
			)
			actual = append(actual, line)
		}
	}
	expected := []string{
		"2021-02-25 / 13 Adar 5781 / Ta'anit Esther",
		"2021-02-25 / 13 Adar 5781 / Erev Purim",
		"2021-02-26 / 14 Adar 5781 / Purim",
		"2021-02-27 / 15 Adar 5781 / Shushan Purim",
		"2021-02-28 / 16 Adar 5781 / Purim Meshulash",
	}
	assert.Equal(t, expected, actual)
}

func TestHolidayEmoji(t *testing.T) {
	expectedEmoji := map[string]string{
		"Asara B'Tevet":                   "✡️",
		"Chanukah: 1 Candle":              "🕎1️⃣",
		"Chanukah: 3 Candles":             "🕎3️⃣",
		"Chanukah: 8 Candles":             "🕎8️⃣",
		"Chanukah: 8th Day":               "🕎",
		"Lag BaOmer":                      "🔥",
		"Leil Selichot":                   "🕍",
		"Pesach Sheni":                    "✡️",
		"Erev Pesach":                     "🫓🍷",
		"Pesach I":                        "🫓🍷",
		"Pesach":                          "🫓",
		"Purim Katan":                     "🎭️",
		"Purim":                           "🎭️📜",
		"Rosh Chodesh Nisan":              "🌒",
		"Rosh Chodesh Iyyar":              "🌒",
		"Rosh Chodesh Sivan":              "🌒",
		"Rosh Chodesh Tammuz":             "🌒",
		"Rosh Chodesh Av":                 "🌒",
		"Rosh Chodesh Elul":               "🌒",
		"Rosh Chodesh Cheshvan":           "🌒",
		"Rosh Chodesh Kislev":             "🌒",
		"Rosh Chodesh Tevet":              "🌒",
		"Rosh Chodesh Sh'vat":             "🌒",
		"Rosh Chodesh Adar":               "🌒",
		"Rosh Chodesh Adar I":             "🌒",
		"Rosh Chodesh Adar II":            "🌒",
		"Rosh Hashana":                    "🍏🍯",
		"Rosh Hashana LaBehemot":          "🐑",
		"Shabbat Chazon":                  "🕍",
		"Shabbat HaChodesh":               "🕍",
		"Shabbat HaGadol":                 "🕍",
		"Shabbat Machar Chodesh":          "🕍",
		"Shabbat Nachamu":                 "🕍",
		"Shabbat Parah":                   "🕍",
		"Shabbat Rosh Chodesh":            "🕍",
		"Shabbat Shekalim":                "🕍",
		"Shabbat Shirah":                  "🕍",
		"Shabbat Shuva":                   "🕍",
		"Shabbat Zachor":                  "🕍",
		"Shavuot":                         "⛰️🌸",
		"Shmini Atzeret":                  "✡️",
		"Shushan Purim":                   "🎭️📜",
		"Purim Meshulash":                 "✡️",
		"Sigd":                            "✡️",
		"Simchat Torah":                   "✡️",
		"Sukkot":                          "🌿🍋",
		"Ta'anit Bechorot":                "✡️",
		"Ta'anit Esther":                  "✡️",
		"Tish'a B'Av":                     "✡️",
		"Tu B'Av":                         "❤️",
		"Tu BiShvat":                      "🌳",
		"Tzom Gedaliah":                   "✡️",
		"Tzom Tammuz":                     "✡️",
		"Yom HaAliyah":                    "🇮🇱",
		"Yom HaAtzma'ut":                  "🇮🇱",
		"Yom HaShoah":                     "✡️",
		"Yom HaZikaron":                   "🇮🇱",
		"Yom Kippur":                      "✡️",
		"Yom Yerushalayim":                "🇮🇱",
		"Yom Kippur Katan Sh'vat":         "",
		"Yom Kippur Katan Kislev":         "",
		"Shabbat Mevarchim Chodesh Iyyar": "",
	}
	events := hebcal.HolidaysForYear(5765, false)
	for _, ev := range events {
		actual := ev.Emoji()
		expected, ok := expectedEmoji[ev.Desc()]
		if ok {
			assert.Equal(t, expected, actual, ev.Desc())
		} else {
			expected, ok := expectedEmoji[ev.Basename()]
			if ok {
				assert.Equal(t, expected, actual, ev.Desc())
			}
		}
	}
}

func TestHolidaysEarlyYears(t *testing.T) {
	events := hebcal.HolidaysForYear(3763, false)
	assert.Equal(t, 104, len(events))
	events = hebcal.HolidaysForYear(3762, false)
	assert.Equal(t, 110, len(events))
	events = hebcal.HolidaysForYear(3761, false)
	assert.Equal(t, 105, len(events))
	events = hebcal.HolidaysForYear(3760, false)
	assert.Equal(t, 111, len(events))
	events = hebcal.HolidaysForYear(2, false)
	assert.Equal(t, 105, len(events))
	events = hebcal.HolidaysForYear(1, false)
	assert.Equal(t, 105, len(events))
}

func TestSigdMovedToThursday(t *testing.T) {
	events := hebcal.HolidaysForYear(5785, false)
	var hd hdate.HDate
	for _, ev := range events {
		if ev.Desc() == "Sigd" {
			hd = ev.Date()
		}
	}
	assert.Equal(t, "27 Cheshvan 5785", hd.String())
}

func TestHolidaysFor1752CE(t *testing.T) {
	events := hebcal.HolidaysForYear(5513, true)
	first := events[:6]
	actual := make([]string, 0, len(first))
	for _, ev := range first {
		line := fmt.Sprintf("%s %s", hd2iso(ev.Date()), ev.Desc())
		actual = append(actual, line)
	}
	expected := []string{
		"1752-08-29 Rosh Hashana 5513",
		"1752-08-30 Rosh Hashana II",
		"1752-08-31 Tzom Gedaliah",
		"1752-09-16 Shabbat Shuva",
		"1752-09-17 Erev Yom Kippur",
		"1752-09-18 Yom Kippur",
	}
	assert.Equal(t, expected, actual)
}

func TestBeHaB(t *testing.T) {
	assert := assert.New(t)
	// omitted by default
	events, err := hebcal.HebrewCalendar(&hebcal.Options{Year: 5784, IsHebrewYear: true})
	assert.NoError(err)
	for _, ev := range events {
		assert.NotEqual("Ta’anit BeHaB", ev.Render("en"))
	}

	check := func(opts *hebcal.Options, want []string) {
		t.Helper()
		events, err := hebcal.HebrewCalendar(opts)
		assert.NoError(err)
		var got []string
		for _, ev := range events {
			got = append(got, ev.Date().Gregorian().Format("2006-01-02")+" "+ev.Render("en"))
			assert.Equal(event.MinorFast|event.BeHaB, ev.Flags())
			assert.Equal([]string{"holiday", "fast"}, ev.Categories())
			// no holiday page on hebcal.com, matching @hebcal/core
			assert.Equal("", ev.URL())
		}
		assert.Equal(want, got)
	}
	want5784 := []string{
		"2023-10-23 Ta’anit BeHaB",
		"2023-10-26 Ta’anit BeHaB",
		"2023-10-30 Ta’anit BeHaB",
		"2024-05-13 Ta’anit BeHaB",
		"2024-05-16 Ta’anit BeHaB",
		"2024-05-20 Ta’anit BeHaB",
	}
	check(&hebcal.Options{BeHaB: true, NoHolidays: true, Year: 5784, IsHebrewYear: true}, want5784)
	check(&hebcal.Options{Mask: event.BeHaB, Year: 5784, IsHebrewYear: true}, want5784)
	// Pesach Sheni (14 Iyyar) is skipped
	check(&hebcal.Options{BeHaB: true, NoHolidays: true, Year: 5785, IsHebrewYear: true,
		Start: hdate.MustNew(5785, hdate.Iyyar, 1), End: hdate.MustNew(5785, hdate.Iyyar, 29)}, []string{
		"2025-05-05 Ta’anit BeHaB",
		"2025-05-08 Ta’anit BeHaB",
		"2025-05-15 Ta’anit BeHaB",
	})
	events, _ = hebcal.HebrewCalendar(&hebcal.Options{BeHaB: true, NoHolidays: true, Year: 5784, IsHebrewYear: true})
	assert.Equal("תַּעֲנִית בה״ב", events[0].Render("he"))
	assert.Equal("Ta’anis BeHaB", events[0].Render("ashkenazi"))
}

func TestFamilyDayEmoji(t *testing.T) {
	// Matches @hebcal/core: Family Day carries the Israeli flag
	for _, ev := range hebcal.HolidaysForYear(5783, true) {
		if ev.Desc() == "Family Day" {
			assert.Equal(t, "2023-02-21", hd2iso(ev.Date()))
			assert.Equal(t, "🇮🇱", ev.Emoji())
			return
		}
	}
	t.Fatal("Family Day not found in 5783")
}

func TestAdarBasenameKeepsNumeral(t *testing.T) {
	// Matches @hebcal/core's RoshChodeshEvent and YomKippurKatanEvent,
	// whose basename is the full description.
	want := map[string]string{
		"Rosh Chodesh Adar I":      "Rosh Chodesh Adar I",
		"Rosh Chodesh Adar II":     "Rosh Chodesh Adar II",
		"Yom Kippur Katan Adar I":  "Yom Kippur Katan Adar I",
		"Yom Kippur Katan Adar II": "Yom Kippur Katan Adar II",
		"Rosh Chodesh Sh'vat":      "Rosh Chodesh Sh'vat",
		"Purim Katan":              "Purim Katan",
		"Pesach II":                "Pesach",
	}
	seen := map[string]bool{}
	events, err := hebcal.HebrewCalendar(&hebcal.Options{Year: 5784, IsHebrewYear: true, YomKippurKatan: true})
	assert.NoError(t, err)
	for _, ev := range events {
		desc := ev.Desc()
		if w, ok := want[desc]; ok {
			assert.Equal(t, w, ev.Basename(), desc)
			seen[desc] = true
			if strings.HasPrefix(desc, "Rosh Chodesh Adar") {
				suffix := "-adar-i-2024"
				if strings.HasSuffix(desc, "II") {
					suffix = "-adar-ii-2024"
				}
				assert.Contains(t, ev.URL(), "/rosh-chodesh"+suffix, desc)
			}
		}
	}
	assert.Equal(t, len(want), len(seen))
}

func TestHolidaysOnDate(t *testing.T) {
	assert := assert.New(t)
	// 15 Nisan 5784 = Pesach I (2024-04-23).
	hd := hdate.MustNew(5784, hdate.Nisan, 15)
	events := hebcal.HolidaysOnDate(hd, false)
	found := false
	for _, ev := range events {
		if ev.Desc() == "Pesach I" {
			found = true
		}
	}
	assert.True(found, "expected Pesach I on 15 Nisan 5784")

	// A random weekday with no holiday.
	none := hebcal.HolidaysOnDate(hdate.MustNew(5784, hdate.Iyyar, 3), false)
	assert.Empty(none)

	// The result is shared with the cache, but appending to it must not
	// overwrite the holidays of the following day.
	pesach1 := hebcal.HolidaysOnDate(hd, false)
	pesach2 := append([]event.HolidayEvent(nil), hebcal.HolidaysOnDate(hd.Next(), false)...)
	_ = append(pesach1, event.NewHolidayEvent(hd, "Clobber", 0, ""))
	assert.Equal(pesach2, hebcal.HolidaysOnDate(hd.Next(), false))
}
