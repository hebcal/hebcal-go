package hebcal

// TEMPORARY benchmark scaffolding: compares strategies for finding a day's
// holidays inside HebrewCalendar. Not for commit.

import (
	"container/list"
	"os"
	"strconv"
	"sort"
	"sync"

	"github.com/hebcal/hdate"

	"github.com/hebcal/hebcal-go/event"
)

const (
	modeLinear     = iota // current code: scan whole year per day
	modePerReqMap         // user's prototype: map built per request per year
	modeCachedMap         // map built once, cached beside HolidaysForYear
	modeCachedDense       // date-sorted slice + per-day offsets, cached
	modeLRUDense          // dense index in bounded LRU (no unbounded cache)
)

var holidayLookupMode = modeLinear
var lruCapacity = 64

type yearIndex struct {
	start  int64
	byDate []event.HolidayEvent
	off    []uint16
	m      map[hdate.HDate][]event.HolidayEvent
}

func (yi *yearIndex) onDay(abs int64) []event.HolidayEvent {
	d := abs - yi.start
	if d < 0 || int(d)+1 >= len(yi.off) {
		return nil
	}
	return yi.byDate[yi.off[d]:yi.off[d+1]:yi.off[d+1]]
}

func buildYearIndex(year int, evs []event.HolidayEvent, withMap bool) *yearIndex {
	start := hdate.ToRD(year, hdate.Tishrei, 1)
	days := int(hdate.ToRD(year+1, hdate.Tishrei, 1) - start)
	byDate := make([]event.HolidayEvent, len(evs))
	copy(byDate, evs)
	sort.SliceStable(byDate, func(i, j int) bool { return byDate[i].Date().Abs() < byDate[j].Date().Abs() })
	off := make([]uint16, days+1)
	j := 0
	for d := 0; d <= days; d++ {
		for j < len(byDate) && byDate[j].Date().Abs()-start < int64(d) {
			j++
		}
		off[d] = uint16(j)
	}
	yi := &yearIndex{start: start, byDate: byDate, off: off}
	if withMap {
		yi.m = make(map[hdate.HDate][]event.HolidayEvent, len(evs))
		for _, ev := range evs {
			yi.m[ev.Date()] = append(yi.m[ev.Date()], ev)
		}
	}
	return yi
}

var (
	idxMu    sync.RWMutex
	idxCache = map[holidaysYearKey]*yearIndex{}
)

func cachedYearIndex(year int, il bool) *yearIndex {
	key := holidaysYearKey{year, il}
	idxMu.RLock()
	yi, ok := idxCache[key]
	idxMu.RUnlock()
	if ok {
		return yi
	}
	yi = buildYearIndex(year, HolidaysForYear(year, il), true)
	idxMu.Lock()
	idxCache[key] = yi
	idxMu.Unlock()
	return yi
}

type lruEntry struct {
	key holidaysYearKey
	yi  *yearIndex
}

var (
	lruMu   sync.Mutex
	lruList = list.New()
	lruMap  = map[holidaysYearKey]*list.Element{}
	lruMiss int
)

func lruYearIndex(year int, il bool) *yearIndex {
	key := holidaysYearKey{year, il}
	lruMu.Lock()
	if e, ok := lruMap[key]; ok {
		lruList.MoveToFront(e)
		yi := e.Value.(*lruEntry).yi
		lruMu.Unlock()
		return yi
	}
	lruMiss++
	lruMu.Unlock()
	// build without touching the unbounded HolidaysForYear cache
	all := getAllHolidaysForYear(year)
	evs := make([]event.HolidayEvent, 0, len(all))
	for _, ev := range all {
		if (il && !ev.Flags().Has(event.ChulOnly)) || (!il && !ev.Flags().Has(event.ILOnly)) {
			evs = append(evs, ev)
		}
	}
	yi := buildYearIndex(year, evs, false)
	lruMu.Lock()
	lruMap[key] = lruList.PushFront(&lruEntry{key, yi})
	for lruList.Len() > lruCapacity {
		old := lruList.Back()
		lruList.Remove(old)
		delete(lruMap, old.Value.(*lruEntry).key)
	}
	lruMu.Unlock()
	return yi
}

func resetExperimentCaches() {
	holidaysForYearMu.Lock()
	holidaysForYearCache = make(map[holidaysYearKey][]event.HolidayEvent)
	holidaysForYearMu.Unlock()
	idxMu.Lock()
	idxCache = map[holidaysYearKey]*yearIndex{}
	idxMu.Unlock()
	lruMu.Lock()
	lruList.Init()
	lruMap = map[holidaysYearKey]*list.Element{}
	lruMiss = 0
	lruMu.Unlock()
}

func init() {
	if v := os.Getenv("HOLIDAY_MODE"); v != "" {
		holidayLookupMode, _ = strconv.Atoi(v)
	}
	if v := os.Getenv("HOLIDAY_LRU"); v != "" {
		lruCapacity, _ = strconv.Atoi(v)
	}
}
