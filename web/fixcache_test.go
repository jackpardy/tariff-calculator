package web

import (
	"context"
	"fmt"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
	"unsafe"

	"tariffCalculator/competitions"
	"tariffCalculator/store"
)

// A timetable that doesn't fit works out its fixes once, and again only
// when its entries or setup change.
func TestFixesKept(t *testing.T) {
	p := newCompetitionPages(nil)
	var entries []competitions.SchedEntry
	for i := range 30 {
		id := fmt.Sprintf("e%d", i)
		entries = append(entries, competitions.SchedEntry{
			PlanEntry: competitions.PlanEntry{ID: id, Level: "L1", Club: "UCD"}, Discipline: competitions.Trampoline, People: []string{id},
		})
	}
	events := []string{"L1"}
	setup := competitions.DefaultSetup([]string{competitions.Trampoline})
	setup.Days[0].End = "10:00"
	first := p.fixesOf("c", entries, events, setup)
	if want := competitions.Fixes(entries, events, setup, 1); len(first) == 0 || !reflect.DeepEqual(first, want) {
		t.Fatalf("fixes %+v, want %+v", first, want)
	}
	if again := p.fixesOf("c", entries, events, setup); unsafe.SliceData(again) != unsafe.SliceData(first) {
		t.Error("with nothing changed, they're worked out once")
	}
	setup.Days[0].End = "10:30"
	if later := p.fixesOf("c", entries, events, setup); unsafe.SliceData(later) == unsafe.SliceData(first) ||
		!reflect.DeepEqual(later, competitions.Fixes(entries, events, setup, 1)) {
		t.Error("a change to the setup works them out again")
	}
	if fewer := p.fixesOf("c", entries[:20], events, setup); !reflect.DeepEqual(fewer, competitions.Fixes(entries[:20], events, setup, 1)) {
		t.Error("a change to the entries works them out again")
	}
}

func TestFixCacheBounded(t *testing.T) {
	p := newCompetitionPages(nil)
	setup := competitions.Setup{
		Days:  []competitions.Day{{Name: "Saturday", Start: "09:00", End: "10:00"}},
		Areas: []competitions.Area{{Name: "Panel 1", Discipline: competitions.Trampoline}},
	}
	for i := range maxFixCache {
		p.fixesOf(fmt.Sprintf("comp-%d", i), nil, nil, setup)
	}
	// Touch comp-0 so comp-1 becomes the least recently used entry.
	p.fixesOf("comp-0", nil, nil, setup)
	p.fixesOf("comp-extra", nil, nil, setup)
	p.fixes.mu.Lock()
	n := len(p.fixes.by)
	_, keptHot := p.fixes.by["comp-0"]
	_, keptCold := p.fixes.by["comp-1"]
	p.fixes.mu.Unlock()
	if n > maxFixCache {
		t.Errorf("fixCache holds %d competitions, want at most %d", n, maxFixCache)
	}
	if !keptHot || keptCold {
		t.Errorf("LRU eviction wrong: comp-0 kept=%v (want true), comp-1 kept=%v (want false)", keptHot, keptCold)
	}
}

func TestLimiterPeriodicSweep(t *testing.T) {
	l := newLimiter(2, time.Hour)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	if !l.allow("1.1.1.1", now) || !l.allow("1.1.1.1", now) || l.allow("1.1.1.1", now) {
		t.Fatal("limiter should allow 2 per window and refuse the 3rd")
	}
	if !l.allow("2.2.2.2", now.Add(time.Minute)) {
		t.Fatal("separate address should be allowed")
	}
	// After the window passes, a later call sweeps stale addresses.
	if !l.allow("3.3.3.3", now.Add(2*time.Hour)) {
		t.Fatal("fresh address after window should be allowed")
	}
	l.mu.Lock()
	_, kept1 := l.seen["1.1.1.1"]
	_, kept2 := l.seen["2.2.2.2"]
	l.mu.Unlock()
	if kept1 || kept2 {
		t.Errorf("stale addresses not swept: 1.1.1.1=%v 2.2.2.2=%v", kept1, kept2)
	}
}

func TestStatusRecorderUnwrap(t *testing.T) {
	w := httptest.NewRecorder()
	rec := &statusRecorder{ResponseWriter: w}
	if rec.Unwrap() != w {
		t.Error("statusRecorder.Unwrap did not return underlying ResponseWriter")
	}
}

func TestTrimRunes(t *testing.T) {
	if got := trimRunes("  héllo world  ", 5); got != "héllo" {
		t.Errorf("trimRunes = %q, want %q", got, "héllo")
	}
}

func TestRecoverJobCatchesPanic(t *testing.T) {
	rep := newProblems(time.Now)
	func() {
		defer recoverJob(rep, "test job")
		panic("boom")
	}()
	if got := rep.items(); len(got) != 1 || got[0].Where != "test job" {
		t.Errorf("recovered panic should be reported to problems: %+v", got)
	}
}

func TestAppFinishStopsBackgroundLoops(t *testing.T) {
	st, err := store.Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := New(st)
	app.Notify()
	go app.DeleteExpired()
	start := time.Now()
	app.Finish(2 * time.Second)
	if took := time.Since(start); took >= time.Second {
		t.Errorf("Finish took %s, expected background loops to stop promptly", took)
	}
	done := make(chan struct{})
	go func() {
		app.bgWG.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Error("background WaitGroup still blocked after Finish returned")
	}
	if app.bgCtx.Err() == nil {
		t.Error("Finish should cancel background context")
	}
}

func TestFactCacheBounded(t *testing.T) {
	st, err := store.Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	p := newCompetitionPages(st)
	ctx := context.Background()
	ids := make([]string, 0, maxFactCache+1)
	for i := range maxFactCache + 1 {
		c, _, err := st.CreateCompetition(ctx, competitions.Competition{
			Name:     fmt.Sprintf("Comp %d", i),
			Date:     "2027-03-01",
			Deadline: time.Date(2027, 2, 20, 18, 0, 0, 0, time.UTC),
		})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, c.ID)
	}
	for i := range maxFactCache {
		if _, err := p.entriesOf(ctx, ids[i]); err != nil {
			t.Fatal(err)
		}
	}
	// Touch ids[0] so ids[1] is the least recently used entry.
	if _, err := p.entriesOf(ctx, ids[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := p.entriesOf(ctx, ids[maxFactCache]); err != nil {
		t.Fatal(err)
	}
	p.facts.mu.Lock()
	n := len(p.facts.by)
	_, keptHot := p.facts.by[ids[0]]
	_, keptCold := p.facts.by[ids[1]]
	p.facts.mu.Unlock()
	if n > maxFactCache {
		t.Errorf("factCache holds %d competitions, want at most %d", n, maxFactCache)
	}
	if !keptHot || keptCold {
		t.Errorf("LRU eviction wrong: ids[0] kept=%v (want true), ids[1] kept=%v (want false)", keptHot, keptCold)
	}
}
