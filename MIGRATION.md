# Migrating to hebcal-go v0.80

v0.80 brings `github.com/hebcal/greg` and `github.com/hebcal/hdate` into this
module as `github.com/hebcal/hebcal-go/greg` and
`github.com/hebcal/hebcal-go/hdate`, and makes R.D. day numbers a type of
their own, `greg.RD` (an `int32`). The old modules stay published and
unchanged; hebcal-go no longer uses them.

Nothing about the calendar changed: every event has the same date,
description and rendering as in v0.51, and the same flags but for the daily
learning ones ([below](#one-flag-for-daily-learning)). Coming from a release before
v0.50, read [the v0.50 guide](#migrating-to-hebcal-go-v050) below first.

### Import paths

```go
// Before
import (
	"github.com/hebcal/greg"
	"github.com/hebcal/hdate"
)

// After
import (
	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
)
```

`event.CalEvent.Date()` now returns a `hebcal-go/hdate.HDate`, which is a
different type from the old module's `hdate.HDate`. Code that mixes the two
does not compile, so switch every import at once:

```sh
grep -rl --include='*.go' 'github.com/hebcal/\(greg\|hdate\)"' . | xargs sed -i '' \
  -e 's#"github.com/hebcal/greg"#"github.com/hebcal/hebcal-go/greg"#' \
  -e 's#"github.com/hebcal/hdate"#"github.com/hebcal/hebcal-go/hdate"#'
go mod tidy
```

(On Linux, write `sed -i` without the `''`.)

### R.D. numbers are `greg.RD`

Every R.D. that was an `int64` is a `greg.RD`: `HDate.Abs()`, `hdate.Epoch`,
`hdate.ToRD`, `hdate.FromRD`, `greg.ToRD`, `greg.FromRD`,
`greg.ProlepticToRD`, `greg.ProlepticFromRD` and `sedra.LookupByRD`. Arithmetic
works as before (`rd + 7`, `rd2 - rd1`); declare your own variables as
`greg.RD` rather than converting at each use.

```go
// Before
var start int64 = hd.Abs()
end := start + int64(n)

// After
start := hd.Abs() // greg.RD
end := start + greg.RD(n)
```

`hdate.DayOnOrBefore` is now a method of `greg.RD`, and `RD` also has a
`Weekday` method:

```go
// Before
sat := hdate.DayOnOrBefore(time.Saturday, rd+6)
dow := time.Weekday(((rd % 7) + 7) % 7)

// After
sat := (rd + 6).OnOrBefore(time.Saturday)
dow := rd.Weekday()
```

### The supported range, and errors instead of panics

hdate supports Hebrew years `hdate.MinYear` (1) to `hdate.MaxYear` (32767,
the largest year the `int16` in an `HDate` holds). Its last day, 29 Elul 32767,
is Gregorian 1/25/29008. greg's `ToRD` and `ProlepticToRD` accept the years
`greg.MinYear` (-3761, in which Hebrew year 1 begins) to `greg.MaxYear`
(29007, the last whole Gregorian year inside Hebrew year 32767). A date outside
the range is an error matching `ErrOutOfRange`, never a value that wraps.
`greg.FromRD` and `greg.ProlepticFromRD` are defined for every `RD`.

As before, `HebrewCalendar` turns off Torah readings, candle-lighting, zmanim
and daily learning for a calendar that starts after Gregorian 9999 (or before
100); holidays, Rosh Chodesh, the Omer and the molad go on to the end of the
range.

So the functions that build a date from a caller's year return an error now,
and the common ones have a `Must` twin that panics, for values known to be
good:

| Before | After | Must twin |
|---|---|---|
| `hdate.New(y, m, d) HDate` | `hdate.New(y, m, d) (HDate, error)` | `hdate.MustNew` |
| `hdate.FromRD(rd) HDate` | `hdate.FromRD(rd) (HDate, error)` | `hdate.MustFromRD` |
| `hdate.FromGregorian(y, m, d) HDate` | `(HDate, error)` | `hdate.MustFromGregorian` |
| `hdate.FromProlepticGregorian(y, m, d) HDate` | `(HDate, error)` | none |
| `hdate.FromTime(t) HDate` | `(HDate, error)` | none |
| `hdate.ToRD(y, m, d) int64` | `hdate.ToRD(y, m, d) (greg.RD, error)` | `hdate.MustToRD` |
| `greg.ToRD(y, m, d) int64` | `greg.ToRD(y, m, d) (greg.RD, error)` | `greg.MustToRD` |
| `greg.ProlepticToRD(y, m, d) int64` | `(greg.RD, error)` | none |

```go
// Before
hd := hdate.New(5787, hdate.Tishrei, 1)
rd := greg.ToRD(2026, time.September, 12)

// After, for a constant or a date you have just computed
hd := hdate.MustNew(5787, hdate.Tishrei, 1)
rd := greg.MustToRD(2026, time.September, 12)

// After, for a caller's input
hd, err := hdate.New(year, month, day)
if errors.Is(err, hdate.ErrOutOfRange) { ... }    // year outside 1-32767
if errors.Is(err, hdate.ErrInvalidDate) { ... }   // no such month or day
```

`hdate.ErrOutOfRange` and `hdate.ErrInvalidDate` are the same values as
`greg.ErrOutOfRange` and `greg.ErrInvalidDate`, so either name matches an
error from either package. `greg.ToRD`'s old panics, for year 0 and for the
days 9/3/1752 to 9/13/1752 that never occurred, are `ErrInvalidDate` errors
now. The messages for a bad Hebrew month or day are unchanged; the one for a
bad year now names the supported range.

`greg.ToRD` and `greg.ProlepticToRD` (and so `hdate.FromGregorian`,
`FromProlepticGregorian` and `MustFromGregorian`) also check the month and
day now: a month outside 1-12, or a day outside 1 to the length of that
month, is an `ErrInvalidDate` error. They used to count on from the start
of the month, so 12/40/2026 was 1/9/2027; that was right for a day past the
end of a month but wrong for a month past 13, whose leap day it counted
from the wrong year. To step past the end of a month, add days to the
`greg.RD`:

```go
// Before
rd := greg.ToRD(2026, time.December, 40)

// After
rd := greg.MustToRD(2026, time.December, 31) + 9
```

`HDate`'s `Next`, `Prev`, `Before`, `After`, `OnOrBefore`, `OnOrAfter` and
`Nearest` panic only when the day they want is outside the range. `sedra.New`,
`molad.New` and `hebcal.HolidaysForYear` panic for a year past
`hdate.MaxYear`, as they already did below 1. `hebcal.HebrewCalendar` returns
the new `hebcal.ErrAfterHebrewMaxYear` for a calendar that would end after
29 Elul 32767 or ask for a Gregorian year after 29007, and an error for a
`Yahrzeits` date outside the range. `hebcal.IsAssurBemelacha` returns an
error for a time outside it.

### Daily learning is set only with `DailyLearning`

`hebcal.Options` no longer has `DafYomi`, `MishnaYomi`, `YerushalmiYomi`,
`NachYomi` or `YerushalmiEdition`, nor the `hebcal.YerushalmiEdition` type with
`Vilna` and `Schottenstein`. Name the schedules in `DailyLearning` instead:

```go
// before
opts := &hebcal.Options{DafYomi: true, YerushalmiYomi: true,
	YerushalmiEdition: hebcal.Schottenstein}
// after
opts := &hebcal.Options{DailyLearning: []string{"dafYomi", "yerushalmi-schottenstein"}}
```

Setting one of the old options together with the same name in
`DailyLearning` used to emit each day's event twice; that can no longer
happen.

### One flag for daily learning

`event.DafYomi`, `event.MishnaYomi`, `event.YerushalmiYomi` and
`event.NachYomi` are gone. Every daily learning event, whatever its schedule,
carries `event.DailyLearning`:

```go
// before
if ev.Flags().HasAny(event.DafYomi | event.DailyLearning) { ... }
// after
if ev.Flags().Has(event.DailyLearning) { ... }
```

To tell one schedule from another, look at the event's type or `Desc()`.

`Options.Mask` can no longer turn a schedule on: a mask with
`event.DafYomi` used to add `"dafYomi"` to `DailyLearning`. Name the
schedules in `DailyLearning`, which works with or without a `Mask`.

**The other flags were renumbered.** The flags after the four removed ones
moved down to fill the gaps, so `event.OmerCount`, `event.Molad`,
`event.Erev` and most others have new numeric values. Code that uses the
constants needs no change. A `Flags` stored as a number (in a database, a
URL, a cookie) has to be decoded with the old values and re-encoded, and no
longer matches the numbers `@hebcal/core` uses.

### Smaller changes

- `hdate.GetYahrzeit` and `hdate.GetBirthdayOrAnniversary` are
  `hdate.Yahrzeit` and `hdate.BirthdayOrAnniversary`. They also return an
  error for a year past `hdate.MaxYear`.
- greg exports less: `greg.IsLeapYear` is gone (use
  `greg.DaysIn(time.February, year) == 29`), and so are `greg.DateToRD` (use
  `greg.ToRD(t.Date())`) and `greg.GREG_ADJUSTMENT_BEGIN`/`_END`.
- `hdate.HebrewStripNikkud` is gone. Use `locales.HebrewStripNikkud` from
  `github.com/hebcal/locales`, which gives the same result for every string.
- `HDate` is 8 bytes instead of 32. Its accessors keep their signatures
  (`Year() int`, `Month() HMonth`, `Day() int`); the zero `HDate` is still
  the "unset" value.

### If you implement `event.CalEvent`

`github.com/hebcal/learning` and any other implementation must return a
`hebcal-go/hdate.HDate` from `Date()`, so it has to change its imports in
step with this release; a build that mixes the two `hdate` packages fails to
compile. Use a release of `github.com/hebcal/learning` made for hebcal-go
v0.80 or later.

# Migrating to hebcal-go v0.50

v0.50 changes the public API of `github.com/hebcal/hebcal-go` in ways that
break existing callers. The version number jumps from v0.27 to say so. This
module is still v0, so the import path does not change.

Nothing about the calendar itself changed. Every event has the same date,
description, flags, categories, URL, rendered text and time as before, and the
events come in the same order. Only the Go API around them is different.

Most of the upgrade is renaming. [Section 12](#12-quick-reference) is a table
of every rename, and [section 11](#11-doing-the-renames-mechanically) has
commands that do most of them for you.

## Contents

1. [Read this first: code that compiles but is wrong](#1-read-this-first-code-that-compiles-but-is-wrong)
2. [The `CalEvent` interface](#2-the-calevent-interface)
3. [Flags: `event.Flags` and MixedCaps constants](#3-flags-eventflags-and-mixedcaps-constants)
4. [Event fields became methods and constructors](#4-event-fields-became-methods-and-constructors)
5. [Timed events: `event.Timed`, `event.Linked`, `TimedKind`](#5-timed-events-eventtimed-eventlinked-timedkind)
6. [Clock format](#6-clock-format)
7. [`HebrewCalendar` no longer modifies your options](#7-hebrewcalendar-no-longer-modifies-your-options)
8. [Errors instead of panics](#8-errors-instead-of-panics)
9. [Other renames](#9-other-renames)
10. [If you implement `event.CalEvent` or register a schedule](#10-if-you-implement-eventcalevent-or-register-a-schedule)
11. [Doing the renames mechanically](#11-doing-the-renames-mechanically)
12. [Quick reference](#12-quick-reference)

## 1. Read this first: code that compiles but is wrong

Several exported fields are now methods with the same name. Most uses stop
compiling, which is what you want. Two kinds of use keep compiling and do the
wrong thing, because a method name without parentheses is a legal Go value:

```go
// Prints a function address instead of the description.
// go vet reports this one; plain `go build` does not.
fmt.Printf("%s\n", ev.Desc)

// Always true. The next line then calls Render on a nil event and panics.
if timed.LinkedEvent != nil {
    fmt.Println(timed.LinkedEvent().Render("en"))
}

// Compiles when the parameter is interface{} (testify, loggers, templates).
assert.Equal(t, "Havdalah", ev.Desc)
```

After upgrading, run `go vet ./...`, and search your code for these names
without a following parenthesis:

```bash
grep -rnE '\.(Desc|LinkedEvent|Date|Flags|Emoji)\b[^(]' --include='*.go' .
```

That search also finds fields of your own types with those names; only the
ones on hebcal-go events matter.

## 2. The `CalEvent` interface

`event.CalEvent` has eight methods. `Desc` and `URL` are new, and the four
getters lost their `Get` prefix:

```go
type CalEvent interface {
    Date() hdate.HDate           // was GetDate
    Desc() string                // new: untranslated description, the stable identifier
    Basename() string
    Render(locale string) string
    Flags() Flags                // was GetFlags() HolidayFlags
    Emoji() string               // was GetEmoji
    Categories() []string        // was GetCategories
    URL() string                 // new: "" when the event has no page
}
```

`Desc` and `URL` replace the optional interfaces `event.Descer` and
`event.URLer` and the helper functions that went with them, all of which are
removed:

| Before | After |
|---|---|
| `event.Desc(ev)` | `ev.Desc()` |
| `event.URL(ev)` | `ev.URL()` |
| `ev.(event.Descer)`, then `.GetDesc()` | `ev.Desc()` |
| `ev.(event.URLer)`, then `.URL()` | `ev.URL()` |
| `x.GetDesc()` on any event type | `x.Desc()` |
| `ev.GetDate()` | `ev.Date()` |
| `ev.GetFlags()` | `ev.Flags()` |
| `ev.GetEmoji()` | `ev.Emoji()` |
| `ev.GetCategories()` | `ev.Categories()` |

Each event returns exactly the strings it returned before. In particular the
daily-learning events of `github.com/hebcal/learning` return their
`Basename()` from `Desc()`, which is what `event.Desc` fell back to.

`event.Memoer` (`Memo`) and `event.BriefRenderer` (`RenderBrief`) are still
optional interfaces, and `event.Memo(ev, locale)` and
`event.RenderBrief(ev, locale)` work as before.

## 3. Flags: `event.Flags` and MixedCaps constants

`event.HolidayFlags` is now `event.Flags`, and its constants follow Go
naming:

| Before | After | | Before | After |
|---|---|---|---|---|
| `CHAG` | `Chag` | | `MOLAD` | `Molad` |
| `LIGHT_CANDLES` | `LightCandles` | | `USER_EVENT` | `User` |
| `YOM_TOV_ENDS` | `YomTovEnds` | | `HEBREW_DATE` | `HebrewDate` |
| `CHUL_ONLY` | `ChulOnly` | | `MINOR_HOLIDAY` | `MinorHoliday` |
| `IL_ONLY` | `ILOnly` | | `EREV` | `Erev` |
| `LIGHT_CANDLES_TZEIS` | `LightCandlesTzeis` | | `CHOL_HAMOED` | `CholHamoed` |
| `CHANUKAH_CANDLES` | `ChanukahCandles` | | `MISHNA_YOMI` | `MishnaYomi` |
| `ROSH_CHODESH` | `RoshChodesh` | | `YOM_KIPPUR_KATAN` | `YomKippurKatan` |
| `MINOR_FAST` | `MinorFast` | | `ZMANIM` | `Zmanim` |
| `SPECIAL_SHABBAT` | `SpecialShabbat` | | `YERUSHALMI_YOMI` | `YerushalmiYomi` |
| `PARSHA_HASHAVUA` | `ParshaHashavua` | | `NACH_YOMI` | `NachYomi` |
| `DAF_YOMI` | `DafYomi` | | `DAILY_LEARNING` | `DailyLearning` |
| `OMER_COUNT` | `OmerCount` | | `BEHAB` | `BeHaB` |
| `MODERN_HOLIDAY` | `ModernHoliday` | | `KIDDUSH_LEVANA` | `KiddushLevana` |
| `MAJOR_FAST` | `MajorFast` | | `YIZKOR` | `Yizkor` |
| `SHABBAT_MEVARCHIM` | `ShabbatMevarchim` | | | |

Two to notice: `USER_EVENT` is `event.User` (`event.UserEvent` is the event
type), and `IL_ONLY` is `event.ILOnly`.

**`Flags.String()` changed with them.** It prints the constants' names, so
what was `"CHAG|LIGHT_CANDLES"` is now `"Chag|LightCandles"`, and
`"USER_EVENT"` is `"User"`. If you store, parse or compare that text (in a
log pipeline, a golden file, a database column), update it; if you only print
it, there is nothing to do. The bit values are unchanged, so a stored number
still means the same flags.

`Has`, `HasAny`, `With` and `Without` are unchanged.

## 4. Event fields became methods and constructors

A type cannot have a field and a method of the same name, so the fields that
the interface reads are now unexported. Read them through the methods, and
build the event with its constructor.

### `event.HolidayEvent`

```go
// Before
ev := event.HolidayEvent{Date: hd, Desc: "Purim", Flags: event.MINOR_HOLIDAY, Emoji: "🎭"}
if ev.Desc == "Purim" && ev.Flags.Has(event.MINOR_HOLIDAY) { ... }
day := ev.Date

// After
ev := event.NewHolidayEvent(hd, "Purim", event.MinorHoliday, "🎭")
if ev.Desc() == "Purim" && ev.Flags().Has(event.MinorHoliday) { ... }
day := ev.Date()
```

Pass `""` as the emoji to get the default that `Emoji()` chooses from the
flags. `CholHaMoedDay` and `ChanukahDay` are still exported fields; set them
after constructing the event.

`Emoji()` returns the emoji the event was built with when there is one, and
the flag-based default otherwise, as `GetEmoji()` always did. The raw field
is no longer readable.

### `event.UserEvent`

```go
// Before
ev := event.UserEvent{Date: hd, Desc: "Birthday"}
// After
ev := event.NewUserEvent(hd, "Birthday")
```

### `Date` on the other event types

`MoladEvent.Date`, `MevarchimChodeshEvent.Date` and `omer.OmerEvent.Date` are
now the method `Date()`. Their other fields (`Molad`, `MonthName`,
`CountryCode`, `OmerDay`, ...) are unchanged. Build them with `NewMoladEvent`,
`NewMevarchimChodeshEvent` and `omer.NewOmerEvent`.

`omer.OmerEvent.GetWeeks()` is now `Weeks()`.

### Constructors return concrete types

| Function | Returned before | Returns now |
|---|---|---|
| `event.NewParshaEvent` | `event.CalEvent` | `event.ParshaEvent` |
| `event.NewHebrewDateEvent` | `event.CalEvent` | `event.HebrewDateEvent` |
| `event.NewMoladEvent` | `event.CalEvent` | `event.MoladEvent` |

`ParshaEvent` and `HebrewDateEvent` are newly exported, so you can assert them
and read `ParshaEvent.Parsha` and `ParshaEvent.IL`:

```go
if pe, ok := ev.(event.ParshaEvent); ok {
    fmt.Println(pe.Parsha.Name, pe.IL)
}
```

Code that assigned the result to a `CalEvent` variable still compiles. Code
that declared a variable with `:=` and later assigned a different event type
to it needs an explicit `event.CalEvent` type.

## 5. Timed events: `event.Timed`, `event.Linked`, `TimedKind`

`hebcal.TimedEvent` no longer embeds `event.HolidayEvent`, and
`hebcal.KiddushLevanaEvent` no longer embeds `TimedEvent`. Both are found
through an interface:

```go
type Timed interface {   // package event
    CalEvent
    Time() time.Time
}

type Linked interface {  // package event
    LinkedEvent() CalEvent
}
```

### Finding timed events

```go
// Before: silently skipped "Latest Kiddush Levana"
if te, ok := ev.(hebcal.TimedEvent); ok {
    fmt.Println(te.EventTime)
}
// or
if te, ok := hebcal.AsTimedEvent(ev); ok {
    fmt.Println(te.EventTime)
}

// After: every timed event, Kiddush Levana included
if te, ok := ev.(event.Timed); ok {
    fmt.Println(te.Time())
}
```

`hebcal.AsTimedEvent` is removed.

If your code asserted `hebcal.TimedEvent` and you generate Kiddush Levana
events (`Options.KiddushLevanaMaharil`), switching to `event.Timed` makes
that event take your timed path for the first time. That is usually the fix
you want, but check it.

### Field renames on `TimedEvent`

| Before | After |
|---|---|
| `te.EventTime` | `te.Time()` |
| `te.LinkedEvent` | `te.LinkedEvent()` (may return nil) |
| `te.Desc` | `te.Desc()` |
| `te.Date` | `te.Date()` |
| `te.Flags` | `te.Flags()` |
| `te.Emoji` | `te.Emoji()` |
| `te.ChanukahDay` | unchanged |
| `te.CholHaMoedDay` | removed; it was always 0 |

`KiddushLevanaEvent` has the same methods, plus its `Molad` and `AdjustedTo`
fields as before. `YizkorEvent.Date` and `YizkorEvent.LinkedEvent` are the
methods `Date()` and `LinkedEvent()`.

### Linked events

`TimedEvent` and `YizkorEvent` satisfy `event.Linked`:

```go
if l, ok := ev.(event.Linked); ok && l.LinkedEvent() != nil {
    fmt.Println(ev.Desc(), "belongs to", l.LinkedEvent().Desc())
}
```

### Which timed event is it?

Switch on the kind instead of comparing description strings:

```go
// Before
if te.Desc == "Candle lighting" || te.Desc == "Havdalah" { ... }

// After
switch kind, _ := hebcal.TimedKindOf(ev); kind {
case hebcal.CandleLighting, hebcal.Havdalah:
    ...
}
```

The kinds are `CandleLighting`, `Havdalah`, `ChanukahCandles`, `FastBegins`,
`FastEnds`, `FinishChametz`, `BiurChametz`, `KiddushLevana`, `Zman` (the daily
zmanim of `Options.DailyZmanim`) and the zero value `TimedOther`.
`TimedEvent.Kind()` and `KiddushLevanaEvent.Kind()` return it directly;
`hebcal.TimedKindOf(ev)` reads it from any `CalEvent` and reports false for an
event that is not timed.

Do not confuse the kinds with the flags of the same name: `hebcal.KiddushLevana`
is a `TimedKind`, `event.KiddushLevana` is a flag.

`Desc()` is unchanged and remains the translation key and the stable
identifier. Comparing it still works; the kind is simply the safer thing to
switch on.

One case to know about: Chanukah candle-lighting has the kind
`ChanukahCandles` and the holiday's description ("Chanukah: 3 Candles"). With
`NoHolidays` set, the Friday and Saturday candle-lighting during Chanukah is
an ordinary `CandleLighting` whose flags include `event.ChanukahCandles`. That
is how it behaved before too.

### `NewTimedEvent`

The signature is unchanged. Its `*Options` argument now only chooses the
clock format; the event does not keep the pointer. It may be nil.

## 6. Clock format

Three overlapping settings became one type, `event.ClockFormat`, with the
values `event.ClockAuto` (follow the country, the zero value), `event.Clock12`
and `event.Clock24`.

| Before | After |
|---|---|
| `CalOptions{Hour24: true}` | `Options{Clock: event.Clock24}` |
| `CalOptions{Hour12: true}` | `Options{Clock: event.Clock12}` |
| neither set | `Clock` left at its zero value |
| `event.ReformatTimeStr(s, suffix, cc, nil)` | `event.ReformatTimeStr(s, suffix, cc, event.ClockAuto)` |
| `event.ReformatTimeStr(s, suffix, cc, &yes)` | `event.ReformatTimeStr(s, suffix, cc, event.Clock12)` |
| `event.ReformatTimeStr(s, suffix, cc, &no)` | `event.ReformatTimeStr(s, suffix, cc, event.Clock24)` |
| `event.RenderMolad(m, month, locale, cc, hour12)` | same, with a `ClockFormat` |
| `MoladEvent.Hour12`, `MevarchimChodeshEvent.Hour12` (`*bool`) | `.Clock` (`ClockFormat`) |
| `event.NewMoladEvent(hd, m, month, cc)` | `event.NewMoladEvent(hd, m, month, cc, event.ClockAuto)` |
| `event.NewMoladEventHour12(hd, m, month, cc, hour12)` | `event.NewMoladEvent(hd, m, month, cc, clock)` |

If you had a `*bool` to convert:

```go
func clockFormat(hour12 *bool) event.ClockFormat {
    switch {
    case hour12 == nil:
        return event.ClockAuto
    case *hour12:
        return event.Clock12
    }
    return event.Clock24
}
```

`hebcal.ReformatTimeStr(timeStr, suffix, opts)` keeps its signature and reads
`opts.Clock`.

## 7. `HebrewCalendar` no longer modifies your options

`HebrewCalendar(opts)` used to write its normalizations back into `*opts`, and
every timed event kept a pointer to that struct. It now works on a private
copy, and events keep only the clock format they were generated with. A nil
`opts` is accepted and means the zero `Options`.

This is safer (one options value can be shared by concurrent calls), but two
habits no longer work.

**Reading normalized values back.** After the call, your struct is exactly as
you left it. These fields used to change and no longer do:

| Field | What `HebrewCalendar` used to write |
|---|---|
| `IL` | `true` when `Location.CountryCode == "IL"` |
| `Mask` | the mask derived from the boolean options |
| `CandleLightingMins` | negated, with the default 18 and the Israeli city customs applied |
| `HavdalahDeg` | 8.5 when neither Havdalah option was set |
| `HavdalahMins`, the fast offsets | their absolute values |
| `KiddushLevanaMaharil`, `Sedrot`, `Omer`, `DafYomi`, ... | `true` when `Mask` asked for them |
| `NoRoshChodesh`, `NoModern`, `NoMinorFast`, `NoSpecialShabbat` | `false` when `Mask` asked for them |
| `YerushalmiEdition` | `Vilna` when unset |
| `CandleLighting` | `false` for years before 1753 (Hebrew 5514) |

If you need one of these, compute it yourself. For the candle-lighting offset
of an Israeli location, `hebcal.IsraelCandleLightingMins(loc)` is exported.

**Changing the options to change rendering.** This no longer has any effect:

```go
events, _ := hebcal.HebrewCalendar(&opts)
opts.Hour24 = true           // before: every TimedEvent now rendered 24-hour
fmt.Println(events[0].Render("en"))
```

Set `opts.Clock` before calling `HebrewCalendar` instead.

## 8. Errors instead of panics

### `zmanim.New` and `zmanim.NewLocation`

Both used to panic on a coordinate out of range, and `New` on an unknown time
zone. Both now return an error:

```go
// Before
loc := zmanim.NewLocation("Home", "US", lat, long, 0, tzid)   // might panic
z := zmanim.New(&loc, date)                                   // might panic

// After
loc, err := zmanim.NewLocation("Home", "US", lat, long, 0, tzid)
if err != nil {
    return err
}
z, err := zmanim.New(&loc, date)
if err != nil {
    return err
}
```

The errors are `zmanim.ErrLatitude`, `zmanim.ErrLongitude` and (from `New`,
wrapped with the identifier) `zmanim.ErrTimeZone`; test with `errors.Is`.

If the location is known to be good (a `zmanim.LookupCity` result, a constant
in a test), `zmanim.MustNewLocation` and `zmanim.MustNew` keep the old
one-value form and panic on failure.

### `HebrewCalendar`

`HebrewCalendar` checks the location before generating anything, when the
calendar needs times from it, and returns the zmanim error. An unusable
location used to panic part-way through.

Its own option errors are now exported values, so you can test for them
instead of comparing message text. The messages themselves are unchanged.

| Error | When | Also matches |
|---|---|---|
| `ErrCandleLightingLocation` | `CandleLighting` without `Location` | `ErrLocationRequired` |
| `ErrKiddushLevanaLocation` | `KiddushLevanaMaharil` without `Location` | `ErrLocationRequired` |
| `ErrSunriseSunsetLocation` | `SunriseSunset` without `Location` | `ErrLocationRequired` |
| `ErrDailyZmanimLocation` | `DailyZmanim` without `Location` | `ErrLocationRequired` |
| `ErrHavdalahMinsAndDeg` | both Havdalah offsets set | `ErrMutuallyExclusive` |
| `ErrFastStartMinsAndDeg` | both fast-start offsets set | `ErrMutuallyExclusive` |
| `ErrFastEndMinsAndDeg` | both fast-end offsets set | `ErrMutuallyExclusive` |
| `ErrTishaBavEndMinsAndDeg` | both Tish'a B'Av offsets set | `ErrMutuallyExclusive` |
| `ErrStartRequiresEnd` | only one of `Start` and `End` set | |
| `ErrInvalidHebrewYear` | `IsHebrewYear` with `Year` below 1 | |

```go
_, err := hebcal.HebrewCalendar(&opts)
if errors.Is(err, hebcal.ErrLocationRequired) {
    // ask the user for a location
}
```

Two kinds of input that used to panic part-way through are reported too:
`ErrInvalidMonth` for a `Month` outside 1-12, and `ErrBeforeHebrewEpoch` for a
calendar that would begin before 1 Tishrei of Hebrew year 1 (a Gregorian year
of -3761 or earlier).

`hebcal.IsAssurBemelacha` (see below) also returns an error for an unusable
location instead of panicking.

### `omer.NewOmerEvent`

It used to panic for a day outside 1-49, and now returns `omer.ErrOmerDay`:

```go
// Before
ev := omer.NewOmerEvent(hd, day)           // might panic

// After
ev, err := omer.NewOmerEvent(hd, day)
// or, for a day computed from the calendar:
ev := omer.MustNewOmerEvent(hd, day)
```

### `sedra.Sedra.Lookup`

A lookup for a date before the Sedra's own year used to panic. It is now
answered by the year the date belongs to, as a date after the year already
was. Nothing to change in your code.

### What still panics

A Hebrew year below 1 passed to `sedra.New`, `molad.New` or
`hebcal.HolidaysForYear` panics, as it does in `github.com/hebcal/hdate`,
which these call. So does a lookup on a zero `sedra.Sedra`, and registering a
nil function with `dailylearning.AddCalendar`.

## 9. Other renames

| Before | After | Notes |
|---|---|---|
| `zmanim.Location.TimeZoneId` | `TimeZoneID` | field rename; also in struct literals |
| `hebcal.CalOptions` | `hebcal.Options` | the type `HebrewCalendar` takes; its fields are unchanged apart from `Clock` (section 6) |
| `hebcal.IsAssurBemlacha` | `hebcal.IsAssurBemelacha` | spelling |
| `hebcal.GetHolidaysForYear(year, il)` | `hebcal.HolidaysForYear(year, il)` | |
| `hebcal.GetHolidaysOnDate(hd, il)` | `hebcal.HolidaysOnDate(hd, il)` | |
| `hebcal.UserEvent` | `hebcal.UserEventSpec` | the *input* in `Options.UserEvents`; `event.UserEvent` is the event it produces. The `UserEvents` field keeps its name. |
| `hebcal.TimeOfDay(ev) int` | `hebcal.DayPartOf(ev) hebcal.DayPart` | typed result |
| `hebcal.TimeOfDayDawn` ... `TimeOfDayNight` | `hebcal.DayPartDawn` ... `DayPartNight` | same values, same order |
| `dailylearning.GetCalendars()` | `dailylearning.Calendars()` | |
| `dailylearning.GetStartDate(name)` | `dailylearning.StartDate(name)` | |
| `dailylearning.AddCalendar(name, fn, startDate)` | `dailylearning.AddCalendarFrom(name, fn, startDate)` | see section 10 |

If you stored a `TimeOfDay` result in an `int` field or variable, change its
type to `hebcal.DayPart` (or convert with `int(...)`). A sentinel such as `-1`
for "before everything" still works as an untyped constant.

`zmanim.AllCities()` now returns a copy of the built-in list. If you relied on
changing the list in place to change what `LookupCity` returns, that no longer
works.


## 10. If you implement `event.CalEvent` or register a schedule

### Event types

Rename your four getters and add the two new methods:

```go
func (ev myEvent) Date() hdate.HDate    { return ev.date }   // was GetDate
func (ev myEvent) Flags() event.Flags   { return event.DailyLearning } // was GetFlags
func (ev myEvent) Emoji() string        { return "" }        // was GetEmoji
func (ev myEvent) Categories() []string { return []string{"mySchedule"} } // was GetCategories

// Desc returns the untranslated description. If you had no GetDesc method,
// return what Basename returns: that is what event.Desc(ev) gave callers.
func (ev myEvent) Desc() string { return ev.Basename() }

// URL returns the event's page, or "" if it has none.
func (ev myEvent) URL() string { return "" }
```

If your struct has a field named `Date`, `Flags`, `Emoji` or `Categories`,
rename the field (for example to `date`): it now collides with the method.

If your type had a `GetDesc()` method, rename it to `Desc()`. If it embeds
`event.HolidayEvent` to inherit methods, note that it inherits `Desc()` and
`URL()` too, and the URL will be a hebcal.com holiday page built from your
description. Override `URL()` if that is not what you want. We stopped
embedding event types inside this module for that reason.

### Registering a schedule

`AddCalendar` no longer takes an optional start date:

```go
// Before
dailylearning.AddCalendar("mySchedule", fn)
dailylearning.AddCalendar("mySchedule", fn, startDate)

// After
dailylearning.AddCalendar("mySchedule", fn)
dailylearning.AddCalendarFrom("mySchedule", fn, startDate)
```

The registry is now safe to use from several goroutines, including
registering while calendars are being generated.

`github.com/hebcal/learning` has been updated; use a release of it made for
hebcal-go v0.50 or later.

## 11. Doing the renames mechanically

`gofmt -r` can do the method and constant renames. Run these from the root of
your module, with a clean working tree, and review the diff. They rewrite
every identifier of that name, so check that you have no unrelated methods
called `GetDate`, `GetFlags`, `GetEmoji` or `GetCategories` (protobuf-generated
getters are a common example; exclude those files or revert them).

```bash
gofmt -l -w -r 'a.GetDate() -> a.Date()' .
```

```bash
gofmt -l -w -r 'a.GetFlags() -> a.Flags()' .
```

```bash
gofmt -l -w -r 'a.GetEmoji() -> a.Emoji()' .
```

```bash
gofmt -l -w -r 'a.GetCategories() -> a.Categories()' .
```

```bash
gofmt -l -w -r 'event.Desc(a) -> a.Desc()' .
```

```bash
gofmt -l -w -r 'event.URL(a) -> a.URL()' .
```

```bash
gofmt -l -w -r 'event.HolidayFlags -> event.Flags' .
```

```bash
gofmt -l -w -r 'hebcal.CalOptions -> hebcal.Options' .
```

```bash
gofmt -l -w -r 'hebcal.GetHolidaysForYear -> hebcal.HolidaysForYear' .
```

```bash
gofmt -l -w -r 'hebcal.GetHolidaysOnDate -> hebcal.HolidaysOnDate' .
```

The flag constants, one command for all of them:

```bash
for pair in CHAG:Chag LIGHT_CANDLES:LightCandles YOM_TOV_ENDS:YomTovEnds \
  CHUL_ONLY:ChulOnly IL_ONLY:ILOnly LIGHT_CANDLES_TZEIS:LightCandlesTzeis \
  CHANUKAH_CANDLES:ChanukahCandles ROSH_CHODESH:RoshChodesh MINOR_FAST:MinorFast \
  SPECIAL_SHABBAT:SpecialShabbat PARSHA_HASHAVUA:ParshaHashavua DAF_YOMI:DafYomi \
  OMER_COUNT:OmerCount MODERN_HOLIDAY:ModernHoliday MAJOR_FAST:MajorFast \
  SHABBAT_MEVARCHIM:ShabbatMevarchim MOLAD:Molad USER_EVENT:User \
  HEBREW_DATE:HebrewDate MINOR_HOLIDAY:MinorHoliday EREV:Erev \
  CHOL_HAMOED:CholHamoed MISHNA_YOMI:MishnaYomi YOM_KIPPUR_KATAN:YomKippurKatan \
  ZMANIM:Zmanim YERUSHALMI_YOMI:YerushalmiYomi NACH_YOMI:NachYomi \
  DAILY_LEARNING:DailyLearning BEHAB:BeHaB KIDDUSH_LEVANA:KiddushLevana YIZKOR:Yizkor
do
  gofmt -l -w -r "event.${pair%%:*} -> event.${pair##*:}" .
done
```

`gofmt -r` only rewrites expressions. It does not touch method declarations
(`func (ev myEvent) GetDate()`), struct literals with removed fields, or
comments; the compiler will point at the first two.

Then fix what remains by following the compiler: field reads that became
methods (sections 4 and 5), `zmanim.New` and `NewLocation` now returning two
values (section 8), and the `Hour12`/`Hour24` options (section 6). Finish with
`go vet ./...` and the search in section 1.

## 12. Quick reference

| Before | After |
|---|---|
| `ev.GetDate()`, `ev.GetFlags()`, `ev.GetEmoji()`, `ev.GetCategories()` | `ev.Date()`, `ev.Flags()`, `ev.Emoji()`, `ev.Categories()` |
| `event.Desc(ev)` / `event.URL(ev)` | `ev.Desc()` / `ev.URL()` |
| `x.GetDesc()` | `x.Desc()` |
| `event.Descer`, `event.URLer` | removed; use `event.CalEvent` |
| `event.HolidayFlags` | `event.Flags` |
| `event.CHAG`, `event.LIGHT_CANDLES`, ... | `event.Chag`, `event.LightCandles`, ... (table in section 3) |
| `event.USER_EVENT` | `event.User` |
| `flags.String()` giving `"CHAG\|LIGHT_CANDLES"` | gives `"Chag\|LightCandles"` |
| `event.HolidayEvent{Date: d, Desc: s, Flags: f, Emoji: e}` | `event.NewHolidayEvent(d, s, f, e)` |
| `event.UserEvent{Date: d, Desc: s}` | `event.NewUserEvent(d, s)` |
| `he.Date`, `he.Desc`, `he.Flags`, `he.Emoji` | `he.Date()`, `he.Desc()`, `he.Flags()`, `he.Emoji()` |
| `omerEv.GetWeeks()` | `omerEv.Weeks()` |
| `ev.(hebcal.TimedEvent)`, `hebcal.AsTimedEvent(ev)` | `ev.(event.Timed)` |
| `te.EventTime` | `te.Time()` |
| `te.LinkedEvent`, `yizkor.LinkedEvent` | `ev.(event.Linked)`, then `.LinkedEvent()` |
| `te.Desc == "Havdalah"` | `kind, _ := hebcal.TimedKindOf(ev); kind == hebcal.Havdalah` |
| `hebcal.CalOptions` | `hebcal.Options` |
| `CalOptions.Hour24` / `.Hour12` | `Options.Clock` |
| `*bool` hour12 arguments and fields | `event.ClockFormat` |
| `event.NewMoladEventHour12(...)` | `event.NewMoladEvent(..., clock)` |
| reading `opts.IL`, `opts.Mask`, ... after `HebrewCalendar` | no longer written; compute them yourself |
| `zmanim.NewLocation(...)` (one result) | `loc, err := zmanim.NewLocation(...)` or `zmanim.MustNewLocation(...)` |
| `zmanim.New(loc, date)` (one result) | `z, err := zmanim.New(loc, date)` or `zmanim.MustNew(loc, date)` |
| `omer.NewOmerEvent(hd, day)` (one result) | `ev, err := omer.NewOmerEvent(hd, day)` or `omer.MustNewOmerEvent(hd, day)` |
| comparing `err.Error()` from `HebrewCalendar` | `errors.Is(err, hebcal.ErrLocationRequired)` and the others in section 8 |
| `loc.TimeZoneId` | `loc.TimeZoneID` |
| `hebcal.IsAssurBemlacha` | `hebcal.IsAssurBemelacha` |
| `hebcal.GetHolidaysForYear` / `GetHolidaysOnDate` | `hebcal.HolidaysForYear` / `HolidaysOnDate` |
| `hebcal.UserEvent` | `hebcal.UserEventSpec` |
| `hebcal.TimeOfDay(ev)`, `hebcal.TimeOfDayDawn` ... | `hebcal.DayPartOf(ev)`, `hebcal.DayPartDawn` ... |
| `dailylearning.GetCalendars()` / `GetStartDate(n)` | `dailylearning.Calendars()` / `StartDate(n)` |
| `dailylearning.AddCalendar(n, fn, start)` | `dailylearning.AddCalendarFrom(n, fn, start)` |

v0.80, from [the section above](#migrating-to-hebcal-go-v080):

| Before | After |
|---|---|
| `import "github.com/hebcal/hdate"` | `import "github.com/hebcal/hebcal-go/hdate"` |
| `import "github.com/hebcal/greg"` | `import "github.com/hebcal/hebcal-go/greg"` |
| `int64` R.D. (`hd.Abs()`, `hdate.Epoch`, `sedra.LookupByRD(rd)`, ...) | `greg.RD` |
| `hdate.DayOnOrBefore(dow, rd)` | `rd.OnOrBefore(dow)` |
| `hdate.New(y, m, d)` (one result) | `hd, err := hdate.New(y, m, d)` or `hdate.MustNew(y, m, d)` |
| `hdate.FromRD(rd)` (one result) | `hd, err := hdate.FromRD(rd)` or `hdate.MustFromRD(rd)` |
| `hdate.FromGregorian(y, m, d)` (one result) | `hd, err := hdate.FromGregorian(y, m, d)` or `hdate.MustFromGregorian(y, m, d)` |
| `hdate.FromProlepticGregorian(...)`, `hdate.FromTime(t)` (one result) | `hd, err := ...` |
| `hdate.ToRD(y, m, d)` (one result) | `rd, err := hdate.ToRD(y, m, d)` or `hdate.MustToRD(y, m, d)` |
| `greg.ToRD(y, m, d)` (one result) | `rd, err := greg.ToRD(y, m, d)` or `greg.MustToRD(y, m, d)` |
| `greg.ProlepticToRD(y, m, d)` (one result) | `rd, err := greg.ProlepticToRD(y, m, d)` |
| `hdate.GetYahrzeit`, `hdate.GetBirthdayOrAnniversary` | `hdate.Yahrzeit`, `hdate.BirthdayOrAnniversary` |
| `greg.IsLeapYear(y)` | `greg.DaysIn(time.February, y) == 29` |
| `greg.DateToRD(t)` | `greg.ToRD(t.Date())` |
| `hdate.HebrewStripNikkud(s)` | `locales.HebrewStripNikkud(s)` |
| `Options{DafYomi: true}` | `Options{DailyLearning: []string{"dafYomi"}}` |
| `Options{MishnaYomi: true}` | `Options{DailyLearning: []string{"mishnaYomi"}}` |
| `Options{NachYomi: true}` | `Options{DailyLearning: []string{"nachYomi"}}` |
| `Options{YerushalmiYomi: true}`, `YerushalmiEdition: hebcal.Vilna` / `Schottenstein` | `DailyLearning: []string{"yerushalmi-vilna"}` / `{"yerushalmi-schottenstein"}` |
| `event.DafYomi`, `event.MishnaYomi`, `event.YerushalmiYomi`, `event.NachYomi` | `event.DailyLearning` |
| `Options{Mask: event.DafYomi}` (turned the schedule on) | `Options{DailyLearning: []string{"dafYomi"}}` |
| a `Flags` stored as a number | re-encode it: flags after bit 10 were renumbered |
| `greg.ToRD(y, m, 40)` and the like, rolling over into the next month | an `ErrInvalidDate` error; add days to a valid date's `greg.RD` |
| any year, wrapping silently past ~9999 | Hebrew years 1-32767, Gregorian years -3761-29007; `ErrOutOfRange` outside |
