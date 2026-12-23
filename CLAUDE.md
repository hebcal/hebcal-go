# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

There is no Makefile. Standard Go tooling:

- Build: `go build -v ./...`
- Test all: `go test ./...` (CI runs `go test -v ./...`)
- Test one package: `go test ./sedra/`
- Test one function: `go test -run TestSedra ./sedra/`
- Coverage: `go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out`
- Vet / format check: `go vet ./...` and `gofmt -l .` (CI-adjacent hygiene; keep `gofmt -l .` empty)

CI (`.github/workflows/go.yml`) builds and tests with the Go version `go.mod` declares (`go-version-file`), currently 1.18 -- keep code buildable on that version. CodeQL runs on push/PR to `main`.

## Architecture

This is a **library** (no `main`, no `cmd/`), published as `github.com/hebcal/hebcal-go`. It is a Go port of the original C `hebcal` and is kept behavior-compatible with the JS `@hebcal/core`. Recent commit history shows deliberate reconciliation against `@hebcal/core` (URLs, `Erev` flags, candle-lighting), so when changing holiday logic, URLs, or flags, check the JS implementation for parity.

### The event model (`event/`)

Everything the calendar emits satisfies `event.CalEvent`, which has eight methods: `Date`, `Desc`, `Basename`, `Render(locale)`, `Flags`, `Emoji`, `Categories`, `URL`. Getters have no `Get` prefix. `Desc()` is the untranslated description and the event's stable identifier ("Sukkot III (CH''M)"; consumers hash it into iCalendar UIDs, so never change what an event returns). `Basename()` groups related events ("Sukkot"). `URL()` is `""` for an event with no page. `CalEvent` is also implemented outside this module (the schedules in `github.com/hebcal/learning`), so adding a method to it is a breaking change for them.

Four abilities are optional interfaces, found with a type assertion or a helper:

| Interface | Method | Helper | Who has it |
|---|---|---|---|
| `event.BriefRenderer` | `RenderBrief(locale)` | `event.RenderBrief(ev, l)` falls back to `Render` | holidays, Hebrew dates, Mevarchim, Omer, timed events |
| `event.Memoer` | `Memo(locale)` | `event.Memo(ev, l)` falls back to `""` | Yom Kippur Katan, Mevarchim, timed events, Kiddush Levana |
| `event.Timed` | `Time() time.Time` | — | `hebcal.TimedEvent`, `hebcal.KiddushLevanaEvent` |
| `event.Linked` | `LinkedEvent() CalEvent` | — | `hebcal.TimedEvent`, `hebcal.YizkorEvent` |

To find the events with a clock time, assert `event.Timed`, never the concrete `hebcal.TimedEvent`: that assertion misses Kiddush Levana.

`event.Flags` is a bitmask (`event/flags.go`) with MixedCaps constants — `Chag`, `LightCandles`, `YomTovEnds`, `ChulOnly`/`ILOnly`, `ChanukahCandles`, `ParshaHashavua`, `DailyLearning`, `Erev`, `CholHamoed`, etc. (`User`, not `UserEvent`, because that is the event type). Flags drive downstream filtering and rendering. `Flags.String()` prints the constants' names (`"Chag|LightCandles"`), for logs and test failures; nothing should parse it. Adding a flag means adding its name to `flagNames` (same file) and handling it in `getMaskFromOptions` in `hebcal/hebcal.go`. Every daily learning event carries the one `DailyLearning` flag, whatever its schedule; there is no flag per schedule. The constants are numbered by `iota` and nothing stores a `Flags` as a number, so removing a flag simply renumbers the ones after it (note it in MIGRATION.md).

Concrete event types live in `event/`: `HolidayEvent`, `ParshaEvent`, `HebrewDateEvent`, `MevarchimChodeshEvent`, `MoladEvent`, `UserEvent` (yahrzeit/birthday). Conventions for an event type:

- What the interface reads (date, description, flags, emoji) is an **unexported field** behind the interface method, and the type is built with a constructor that returns the concrete type (`NewHolidayEvent`, `NewUserEvent`, `NewParshaEvent`, `NewHebrewDateEvent`, `NewMoladEvent`, `NewMevarchimChodeshEvent`, `omer.NewOmerEvent`). A `Desc()` method cannot coexist with a `Desc` field. Fields with no method of the same name stay exported (`HolidayEvent.ChanukahDay`, `ParshaEvent.Parsha`, `MoladEvent.Molad`).
- **Never embed one concrete event type in another.** Embedding promotes every method, present and future: `TimedEvent` once embedded `HolidayEvent` and had to override `URL()` to avoid `/holidays/havdalah-2026`. Hold the other event in an unexported field and write each method out, as `KiddushLevanaEvent` does with its `TimedEvent`.
- Clock times are rendered through `event.ClockFormat` (`ClockAuto`, `Clock12`, `Clock24`) and a country code; see `event.ReformatTimeStr`.

URL generation lives in `event/url.go` (holidays, parsha, Hebrew date) and `omer/url.go`; Hebrew years outside 5513-6260 have no page.

### The calendar engine (`hebcal/`)

`hebcal.HebrewCalendar(opts *Options) ([]event.CalEvent, error)` in `hebcal/hebcal.go` is the primary entry point. `Options` (`hebcal/options.go`) is large and toggles nearly all behavior: date range (`Year`/`IsHebrewYear`/`NumYears`, or explicit `Start`/`End` HDates), `IL` (Israel vs. Diaspora schedule — affects both holidays and Torah readings), suppression flags (`NoHolidays`, `NoMinorFast`, `NoModern`, `NoRoshChodesh`, …), opt-in event streams (`Sedrot`, `Omer`, `DailyLearning` (schedule names such as `"dafYomi"`), `ShabbatMevarchim`, `Molad`, `YomKippurKatan`, `CandleLighting`), and `Clock` (an `event.ClockFormat`).

**`HebrewCalendar` never writes to the caller's `Options`.** `newCalConfig` copies it and normalizes the copy into the unexported `calConfig` (defaults, the Israel schedule implied by an Israeli location, the resolved mask, a negated candle-lighting offset), and the internal helpers take `*calConfig`. Events keep only the resolved `clock` (country code and `ClockFormat`), never a pointer to the options, so one options value can be shared by concurrent calls. `options_immutable_test.go` guards this, including under `-race`; a new normalization must go on the copy.

- `holidays.go` — `HolidaysForYear(year, il)` / `getAllHolidaysForYear` build the fixed holiday set for a Hebrew year, including computed dates (`tzomGedaliahDate`, `taanitEstherDate`, Birkat HaChama). The result is memoized in an LRU of 500 years in both schedules (`holidays_lru.go`; keep it bounded, since a public server is asked about thousands of years) and also carries an index by day (`holidayYear`), so `HebrewCalendar` and `HolidaysOnDate` look up one day's holidays without scanning the year; use `holidaysForYear(year, il).dayRange`/`onDay` rather than looping over `HolidaysForYear`.
- `candles.go` — candle-lighting / havdalah / fast start-end / Chanukah / biur chametz. `TimedEvent` is the timed `CalEvent`; times come from `zmanim`. Its `Kind()` is a `TimedKind` (`CandleLighting`, `Havdalah`, `ChanukahCandles`, `FastBegins`, `FastEnds`, `FinishChametz`, `BiurChametz`, `KiddushLevana`, `Zman`): switch on the kind, not on the description string, which is only the translation key and identifier. `TimedKindOf(ev)` reads it from a `CalEvent`. `checkCandleOptions` validates location config.
- Holiday "related" events (candle-lighting, havdalah, mevarchim, chametz) are appended by `appendHolidayAndRelated`.
- `errors.go` — the option errors `HebrewCalendar` returns, as exported values (`ErrCandleLightingLocation`, `ErrHavdalahMinsAndDeg`, ...). Each also matches its kind, `ErrLocationRequired` or `ErrMutuallyExclusive`, with `errors.Is`. Their messages are part of the observable output; do not reword them.
- `DayPartOf(ev)` (in `holidays.go`) returns the `DayPart` that orders the events of one day.

### Dates: `greg/` and `hdate/`

These were the separate modules `github.com/hebcal/greg` and `github.com/hebcal/hdate` (copied in at v1.1.0 and v1.4.0, which stay published, unchanged, for their old users). Date math and month names now change here.

- `greg/` is the leaf package. It defines `type RD int32`, the Rata Die day number (R.D. 1 is Monday, 1/1/1 CE proleptic Gregorian), with `Weekday()` and `OnOrBefore(time.Weekday)`. It exports only `ToRD`/`MustToRD`, `FromRD`, `ProlepticToRD`, `ProlepticFromRD`, `DaysIn`, `MinYear`/`MaxYear` and the sentinels `ErrOutOfRange`/`ErrInvalidDate`; keep it that narrow. `ToRD` uses the Julian calendar before 9/14/1752.
- `hdate/` imports `greg`: `HDate` (8 bytes: `abs greg.RD`, `year int16`, `month uint8`, `day uint8`), `HMonth`, `Epoch`, the anniversary functions `Yahrzeit` and `BirthdayOrAnniversary`. Stripping nikud is `locales.HebrewStripNikkud`; hdate has no copy. The elapsed-days cache stores the RD of each 1 Tishrei. `hdate/joffe.go` is MIT-licensed, under its author's notice, unlike the rest of the module (GPL v2 or later): keep code ported from his work in that file (or in `benjoffe_test.go`, the test-only rest of his algorithm), with the notice, and keep this module's own code out of it.
- **The range.** Hebrew years `hdate.MinYear` (1) to `hdate.MaxYear` (32767, `math.MaxInt16`, which holds Gregorian 12/31/29007 and ends 1/25/29008, R.D. 10,594,613); Gregorian years `greg.MinYear` (-3761) to `greg.MaxYear` (29007) in `greg.ToRD`/`ProlepticToRD`. The start of each year comes from `elapsedDays` in `hdate/joffe.go`, a port of Ben Joffe's branch-free 32-bit `year_to_rd` (https://www.benjoffe.com/fast-hebrew-date). `fromRD` takes its year from the same file's `estimateYear` (his year estimate: the year, or the year before within a year's first 59 days) and one check against the next 1 Tishrei. `elapsedDays` serves years 0 to `cycleYears+1`: the calendar repeats exactly every `cycleYears` (689,472) years, so `DaysInYear` reduces a larger year into that first cycle. Widening past `MaxInt16` means an `int32` year and a 12-byte `HDate`. `HebrewCalendar`'s separate 100-9999 Gregorian window for sedrot, zmanim and daily learning (`disableOutsideGregorianRange`) is unrelated to the type range. Outside it, `hdate.New`, `FromRD`, `FromGregorian`, `FromProlepticGregorian`, `FromTime`, `hdate.ToRD` and `greg.ToRD`/`ProlepticToRD` return an error matching `ErrOutOfRange` (hdate's sentinels are greg's values); `greg.FromRD`/`ProlepticFromRD` are total. `MaxYear` is what makes the `int16` year safe. Compute a year's last day as `29 Elul` of it, not as the day before next year's 1 Tishrei, which does not exist for `MaxYear`.
- **Keep `int64` where values exceed days.** The molad's chalakim (765433 a month) overflow `int32` after about Hebrew year 227: `molad` keeps them `int64` and converts only the day number to `greg.RD`. Do the same for anything that multiplies an R.D. by parts, seconds or another large factor. Elsewhere, type day-number variables as `greg.RD` rather than converting at each use.

### Supporting packages

- `sedra/` — `sedra.New(year, il)` then `Lookup(hd)` / `LookupByRD(rd)` for weekly Torah reading; encodes the fixed parsha schedules for all year types.
- `zmanim/` — halachic times from lat/long/elevation. `zmanim.New` and `zmanim.NewLocation` return an error (`ErrLatitude`, `ErrLongitude`, `ErrTimeZone`) rather than panic; `MustNew`/`MustNewLocation` are for locations known to be good. `HebrewCalendar` checks the location once in `newCalConfig`, which is what lets the internal `newZmanim` use `MustNew`. `zmanim/cities.go` + `location.go` hold the small built-in city database with timezones.
- `omer/`, `molad/` — Sefirat HaOmer and molad (new-moon) calculations.
- `dailylearning/` — a **plugin registry** only, guarded by a `sync.RWMutex`. `AddCalendar(name, fn)` or `AddCalendarFrom(name, fn, startDate)` registers a schedule; `Lookup(name, hd, il)` retrieves an event. Names are case-insensitive. The actual schedules (929, Daily Rambam, etc.) live in the separate module `github.com/hebcal/learning`, which calls `AddCalendar` from its `init`; importing that module is what enables `event.DailyLearning` events here.

### External hebcal modules this depends on

`github.com/hebcal/locales` (holiday-name translations/transliterations), `.../gematriya`, `.../noaa-go` (sunrise/sunset). Changes to holiday names often belong in those repos, not here. Date math is in this module's own `greg/` and `hdate/`; this module no longer depends on `github.com/hebcal/greg` or `github.com/hebcal/hdate`.

## Reference originating issues in commits and release notes

When committing or releasing work that addresses a GitHub feature request or bug,
reference the originating issue (full URL) in the commit message and/or release
notes.

**Why:** Keeps the public history and release notes traceable back to the user
request that motivated the change.

**How to apply:** Example — the 929 daily bible chapter schedule in
github.com/hebcal/learning addresses
https://github.com/hebcal/hebcal/issues/300 ("Add events of '929 daily bible
chapter project'"); cite it in the v0.2.0 release notes. Ask the user for the
issue link if a change clearly maps to a request but you don't have the number.

## When to panic and when to return an error

The rule this module follows, after an audit of every `panic`:

- **Return an error** for anything a caller's data can get wrong: coordinates,
  a time zone name, a day of the Omer, a month number, a date range, options
  that contradict each other. The errors a caller might branch on are
  exported values (`zmanim.ErrLatitude`, `omer.ErrOmerDay`,
  `hebcal.ErrInvalidMonth`, ...), tested with `errors.Is`.
- **Offer a `Must...` twin** where the value is often known to be good
  (`zmanim.MustNew`, `zmanim.MustNewLocation`, `omer.MustNewOmerEvent`,
  `hdate.MustNew`, `hdate.MustFromRD`, `hdate.MustFromGregorian`,
  `hdate.MustToRD`, `greg.MustToRD`). It
  panics, by name and on purpose, and is for tests and for values the code has
  just computed or checked.
- **Make the function total** when there is a right answer after all: a
  `Sedra` asked about a date outside its year delegates to that year, and
  rendering a holiday trims a prefix rather than slicing at a fixed offset.
- **Panic** only for a broken invariant or a misuse no input can cause: the
  sedra tables not covering a year type (they cover all fourteen), a lookup on
  a zero `sedra.Sedra`, registering a nil `dailylearning.CalendarFunc` (found
  at start-up, like `database/sql.Register`).

Dates follow the same rule. The `hdate` and `greg` functions that build a
date from a caller's year return `ErrOutOfRange` outside the supported range
(see "Dates" above), and the `Must` twins panic. A few functions that take a
year and return no error panic for a year outside `[hdate.MinYear,
hdate.MaxYear]`, by way of `hdate.MustNew`: `sedra.New`, `molad.New` and
`HolidaysForYear`, and `HDate`'s `Next`, `Prev`, `Before`, `After` and the like
at the two ends of the range. `HebrewCalendar` checks its range first and
returns `ErrInvalidHebrewYear`, `ErrBeforeHebrewEpoch` or
`ErrAfterHebrewMaxYear`.

## Breaking changes go in MIGRATION.md

`MIGRATION.md` is the upgrade guide for library consumers, linked from the
README. When a change breaks callers (a renamed or removed identifier, a
changed signature, a field that became a method), add its before-and-after to
the guide in the same commit, and to the quick-reference table at its end.

## Deliberate divergences from @hebcal/core

Everything else should match `@hebcal/core`; these differences are on purpose:

- **Rosh Hashana's year is gematriya in Hebrew** ("רֹאשׁ הַשָּׁנָה תשפ״ז"), a
  number in every other locale. `@hebcal/core` writes a number in Hebrew too.
- **Tammuz is spelled with two m's** in event descriptions (from `hdate`'s month names),
  where `@hebcal/core` and hebcal.com write "Tamuz". Translations and URLs
  already handle both spellings.
