package web

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"tariffCalculator/competitions"
	"tariffCalculator/store"
)

// Two phones at the same moment: a mark written between a tap's page reading
// the last one and writing its own wins, and the page says so, as for any
// tap that comes too late. The other phone is a transaction held open, so
// this tap reads before it and writes after it.
func TestTapBeatenWhileBeingMarked(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	pages := newCompetitionPages(st)
	pages.yearsAhead = 100 // the test's competition is in 2030
	h := routesWithPages(pages)
	admin, _, _, _ := scratchSetupOn(t, h, twoFlights)
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "tariff.db")+"?_pragma=busy_timeout(5000)&_txlock=immediate")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	var competition string
	if err := db.QueryRow(`SELECT id FROM competitions`).Scan(&competition); err != nil {
		t.Fatal(err)
	}
	page := dayAll(t, h, admin+"/day?day=0")
	entry := checkinEntry(t, page, "Dara")
	official, flight := panelSeat(t, page, "BUCS L3 · flight 1 of 2", "Dara")

	ago := func(d time.Duration) string { return time.Now().Add(-d).UTC().Format("2006-01-02T15:04:05.000000Z") }
	// tap posts a tap made 5 minutes ago while the other phone's write waits
	// to be committed, and says where it went back to.
	tap := func(path string, form url.Values, other string, args ...any) string {
		t.Helper()
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if _, err := tx.Exec(other, args...); err != nil {
			t.Fatal(err)
		}
		sent := time.Now().UnixMilli()
		form.Set("day", "0")
		form.Set("tapped", strconv.FormatInt(sent-(5*time.Minute).Milliseconds(), 10))
		form.Set("sent", strconv.FormatInt(sent, 10))
		committed := make(chan error, 1)
		go func() {
			time.Sleep(500 * time.Millisecond)
			committed <- tx.Commit()
		}()
		to := redirected(t, h, path, form)
		if err := <-committed; err != nil {
			t.Fatal(err)
		}
		notice, err := url.QueryUnescape(to)
		if err != nil {
			t.Fatal(err)
		}
		return notice
	}

	to := tap(admin+"/day/checkin", url.Values{"entry": {entry}, "status": {"here"}},
		`INSERT INTO checkins (competition_id, entry_id, status, at, who) VALUES ($1, $2, 'scratched', $3, 'Chair')`, competition, entry, ago(time.Minute))
	if !strings.Contains(to, "for Dara wasn't recorded: they were marked again later") {
		t.Errorf("a gymnast: %s", to)
	}
	to = tap(admin+"/day/officials", url.Values{"person": {official}, "flight": {flight}, "status": {"here"}},
		`INSERT INTO official_checkins (competition_id, person, flight, status, who, at)
		SELECT $1, $2, value, 'missing', 'Chair', $3 FROM json_each($4)`, competition, official, ago(time.Minute),
		`["`+strings.Join(flightKeysOf(t, st, admin), `","`)+`"]`)
	if !strings.Contains(to, "for Dara wasn't recorded: they were marked again later") {
		t.Errorf("an official: %s", to)
	}
	to = tap(admin+"/day/flight", url.Values{"flight": {flight}, "what": {"start"}},
		`INSERT INTO flight_times (competition_id, flight, started_at, who) VALUES ($1, $2, $3, 'Chair')`, competition, flight, ago(10*time.Minute))
	if !strings.Contains(to, "Someone has already done that for") {
		t.Errorf("a flight: %s", to)
	}

	checkins, err := st.Checkins(context.Background(), competition)
	if err != nil || checkins[entry].Status != store.Scratched {
		t.Errorf("the other phone's mark stands: %+v %v", checkins[entry], err)
	}
	for _, what := range []string{"Checked in", "Marked a flight started"} {
		if history := do(t, h, http.MethodGet, admin+"/history", nil).Body.String(); strings.Contains(history, what) {
			t.Errorf("the history says nothing happened: %s", what)
		}
	}
}

// flightKeysOf are the keys of every flight of the published timetable.
func flightKeysOf(t *testing.T, st *store.Store, admin string) []string {
	t.Helper()
	c, err := st.CompetitionByAdmin(context.Background(), strings.TrimPrefix(admin, "/competitions/admin/"))
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, f := range c.Published.Flights {
		keys = append(keys, competitions.FlightKey(f))
	}
	return keys
}

// The organiser's Late requests page says when the requests' messages can't
// be read, rather than showing the requests with none.
func TestLateRequestsWithUnreadableMessages(t *testing.T) {
	ls := lateCompetition(t)
	redirected(t, ls.s.h, ls.ivy+"/late", l4Entry("Ivy"))
	db, err := sql.Open("sqlite", "file:"+filepath.Join(ls.s.dir, "tariff.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	res, err := db.Exec(`INSERT INTO concern_posts (concern_id, id, by_sender, who, text, at)
		SELECT id, 'broken', 'neither yes nor no', '', '', '' FROM concerns WHERE late`)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		t.Fatal("no late request's thread to break")
	}
	if rec := do(t, ls.s.h, http.MethodGet, ls.admin+"/late", nil); rec.Code != http.StatusInternalServerError {
		t.Errorf("the page: %d", rec.Code)
	}
}
