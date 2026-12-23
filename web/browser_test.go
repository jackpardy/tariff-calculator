package web

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// Browser tests load pages in headless Chrome, so the JavaScript that builds a
// page's requests runs too: a page can render fine on the server and still be
// broken in a browser (the tariff sheet's hx-vals once was). They need Chrome
// or Chromium, which CI's Ubuntu runners have; without one they're skipped,
// except in CI (the CI environment variable set), where they fail.

// findChrome is the path to a Chrome or Chromium to run, or "".
func findChrome() string {
	if path := os.Getenv("CHROME_PATH"); path != "" {
		return path
	}
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "headless-shell"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	for _, path := range []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	} {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// browser starts headless Chrome for a test, or skips the test without one
// (fails it, in CI), or when built with -race: Chrome's timings under the
// detector fail them by timing alone, and they test the page, not the race.
func browser(t *testing.T) context.Context {
	t.Helper()
	if raceDetector {
		t.Skip("browser tests aren't run under the race detector (too slow to time)")
	}
	chrome := findChrome()
	switch {
	case chrome == "" && os.Getenv("CI") != "":
		t.Fatal("no Chrome or Chromium to run browser tests in CI (set CHROME_PATH)")
	case chrome == "":
		t.Skip("no Chrome or Chromium to run browser tests (set CHROME_PATH)")
	}
	// Chrome can take longer than chromedp's 20 seconds to start on a busy CI
	// runner, which failed the tests now and then; give it a minute.
	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(chrome), chromedp.NoSandbox, chromedp.WSURLReadTimeout(time.Minute))
	alloc, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancelCtx := chromedp.NewContext(alloc)
	ctx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)
	t.Cleanup(func() { cancelTimeout(); cancelCtx(); cancelAlloc() })
	// Start it on this context, so a step's own timeout ending doesn't close
	// the browser with it.
	if err := chromedp.Run(ctx); err != nil {
		t.Fatalf("starting Chrome: %v", err)
	}
	return ctx
}

// requestLog is the requests a test's server has answered, for a failure to
// say what did and didn't arrive.
type requestLog struct {
	mu      sync.Mutex
	started time.Time
	lines   []string
}

// serverLogs is each browser test's log, by test.
var serverLogs sync.Map

// browserServer serves a handler to a browser test, keeping a log of the
// requests it answered (method, path, status, and when, since the server
// started) that a failing step prints (see step). Use it, not
// httptest.NewServer, in a browser test.
func browserServer(t *testing.T, h http.Handler) *httptest.Server {
	t.Helper()
	log := &requestLog{started: time.Now()}
	serverLogs.Store(t, log)
	t.Cleanup(func() { serverLogs.Delete(t) })
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &loggedWriter{ResponseWriter: w, status: http.StatusOK}
		h.ServeHTTP(rec, r)
		log.mu.Lock()
		defer log.mu.Unlock()
		log.lines = append(log.lines, fmt.Sprintf("%6dms %s %s -> %d", time.Since(log.started).Milliseconds(), r.Method, r.URL.RequestURI(), rec.status))
	}))
}

// loggedWriter notes the status a handler answered with.
type loggedWriter struct {
	http.ResponseWriter
	status int
}

func (r *loggedWriter) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach the writer underneath.
func (r *loggedWriter) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// requestsSeen lists the requests a test's server answered, the last 15 (page
// assets left out), or "" without a log.
func requestsSeen(t *testing.T) string {
	v, ok := serverLogs.Load(t)
	if !ok {
		return ""
	}
	log := v.(*requestLog)
	log.mu.Lock()
	defer log.mu.Unlock()
	var lines []string
	for _, l := range log.lines {
		if !strings.Contains(l, " GET /static/") {
			lines = append(lines, l)
		}
	}
	if len(lines) > 15 {
		lines = lines[len(lines)-15:]
	}
	if len(lines) == 0 {
		return "\n  the server answered no requests (page assets apart)"
	}
	return "\n  the server answered, " + fmt.Sprint(time.Since(log.started).Milliseconds()) + "ms in:\n    " + strings.Join(lines, "\n    ")
}

// stepTimeout is how long one step of a browser test may take.
const stepTimeout = 15 * time.Second

// step runs a browser test's step with its own timeout, failing the test
// with the step's name if it doesn't finish, and where the page was then (its
// address, what had the focus, its notices), so a failure on CI, which can't
// be watched, says what it was looking at.
func step(t *testing.T, ctx context.Context, name string, actions ...chromedp.Action) {
	t.Helper()
	stepCtx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()
	if err := chromedp.Run(stepCtx, actions...); err != nil {
		t.Fatalf("%s: %v\n  the page then: %s%s", name, err, pageState(ctx), requestsSeen(t))
	}
}

// pageState says where a browser test's page is, briefly, for a failure.
func pageState(ctx context.Context) string {
	quick, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	var state string
	if err := chromedp.Run(quick, chromedp.Evaluate(`(() => {
		const el = document.activeElement;
		const focus = el && el !== document.body ? el.outerHTML.slice(0, 160) : 'nothing';
		const notes = [...document.querySelectorAll('.notification, [role=status], [role=alert]')].map((n) => n.textContent.trim()).filter(Boolean).slice(0, 3);
		return location.pathname + location.search + '; focus: ' + focus + (notes.length ? '; notices: ' + notes.join(' | ') : '');
	})()`, &state)); err != nil {
		return "unreadable (" + err.Error() + ")"
	}
	return state
}

// sheetRoutine is the routine saved in the browser for the sheet to show: a
// tuck back (0.5) and a tuck barani (0.6).
const sheetRoutine = `{"current":"r1","routines":[{"id":"r1","name":"Sheet test","skills":[
	{"rotation":4,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Tuck","backward":true},
	{"rotation":4,"twist_distribution":[1],"takeoff_position":"Feet","shape":"Tuck"}]}]}`

// The tariff sheet page loads the routine saved in the browser and shows it:
// the page's script must post the routine for the sheet to appear at all.
func TestTariffSheetLoadsInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	// Save the routine for this origin on another page, then load the sheet,
	// so it builds once, with the routine: opening the sheet to save it from
	// there and reloading let a wait see the first, empty sheet (it builds as
	// it loads).
	step(t, ctx, "opening the sheet with a routine saved",
		chromedp.Navigate(srv.URL+"/"),
		chromedp.Evaluate(`localStorage.setItem('trampolineRoutines', `+"`"+sheetRoutine+"`"+`)`, nil),
		chromedp.Navigate(srv.URL+"/tariff-sheet"),
	)
	// The sheet should appear in a moment. If it doesn't, say what the page
	// shows instead (still loading, or why it couldn't build the sheet).
	wait, cancel := context.WithTimeout(ctx, 10*time.Second)
	err := chromedp.Run(wait, chromedp.WaitVisible(`#tariff-sheet tbody tr`, chromedp.ByQuery))
	cancel()
	if err != nil {
		var shown string
		read, cancel := context.WithTimeout(ctx, 5*time.Second)
		_ = chromedp.Run(read, chromedp.Text(`body`, &shown, chromedp.ByQuery))
		cancel()
		t.Fatalf("the tariff sheet didn't load: %v\npage: %.300s%s", err, strings.TrimSpace(shown), requestsSeen(t))
	}

	var rows int
	var total, text string
	step(t, ctx, "reading the sheet",
		chromedp.Evaluate(`document.querySelectorAll('#tariff-sheet tbody tr').length`, &rows),
		chromedp.Text(`#tariff-sheet tfoot td.diff`, &total, chromedp.ByQuery),
		chromedp.Text(`#tariff-sheet`, &text, chromedp.ByQuery),
	)
	if rows != 10 {
		t.Errorf("the sheet has %d rows, want a full exercise of 10", rows)
	}
	if strings.TrimSpace(total) != "1.1" {
		t.Errorf("total difficulty %q, want 1.1 (tuck back 0.5 + tuck barani 0.6)", total)
	}
	for _, want := range []string{"Tuck Back", "Tuck Barani"} {
		if !strings.Contains(text, want) {
			t.Errorf("the sheet doesn't show %s", want)
		}
	}
}

// The builder's Check against chooser opens on its button, finds
// requirements by a search, takes the first match on Enter, shows it on the
// button, checks the routine against it, and lists it under Used lately.
func TestCheckAgainstChooserInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	var chosen, saved, label, recent string
	step(t, ctx, "choosing requirements by a search",
		chromedp.Navigate(srv.URL+"/"),
		chromedp.WaitReady(`.requirement-picker .chooser-button`, chromedp.ByQuery),
		chromedp.Click(`.requirement-picker .chooser-button`, chromedp.ByQuery),
		chromedp.WaitVisible(`.requirement-picker .chooser-search`, chromedp.ByQuery),
		chromedp.SendKeys(`.requirement-picker .chooser-search`, "bucs l7", chromedp.ByQuery),
		// Alpine shows and hides the options a moment after the search changes.
		chromedp.Poll(`!document.querySelector('.requirement-picker .chooser-option[data-ref="builtin:bucs-fig"]')?.offsetParent && !!document.querySelector('.requirement-picker .chooser-option[data-ref="builtin:bucs-l7-second"]')?.offsetParent`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Evaluate(`[...document.querySelectorAll('.requirement-picker .chooser-option[data-ref]')].filter((o) => o.offsetParent).map((o) => o.dataset.ref).join()`, &chosen),
		chromedp.SendKeys(`.requirement-picker .chooser-search`, "\r", chromedp.ByQuery),
		chromedp.WaitNotVisible(`.requirement-picker .chooser-panel`, chromedp.ByQuery),
		chromedp.Text(`.requirement-picker .chooser-chosen`, &label, chromedp.ByQuery),
		chromedp.Evaluate(`JSON.parse(localStorage.getItem('trampolineRoutines')).routines[0].requirements`, &saved),
		chromedp.Evaluate(`JSON.parse(localStorage.getItem('recentRequirements')).check.join()`, &recent),
	)
	if chosen != "builtin:bucs-l7-second" {
		t.Errorf("searching bucs l7 should leave BUCS L7's voluntary alone, got %q", chosen)
	}
	if saved != "builtin:bucs-l7-second" || recent != saved {
		t.Errorf("Enter should check the routine against the match and remember it: saved %q, recent %q", saved, recent)
	}
	if !strings.Contains(label, "BUCS L7") {
		t.Errorf("the button should show what's chosen, got %q", label)
	}
}

// Requirements written beside the routine in the builder: Copy and change
// opens a copy of the built-in set chosen, each rule saying whether the
// routine meets it; Save keeps it as one of yours and checks the routine
// against it.
func TestWriteRequirementsInTheBuilderInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	var chips, name, saved, setName string
	step(t, ctx, "copying and changing the requirements checked against",
		chromedp.Navigate(srv.URL+"/"),
		chromedp.Evaluate(`localStorage.setItem('trampolineRoutines', `+"`"+`{"current":"r1","routines":[{"id":"r1","name":"Test","requirements":"builtin:bucs-l7-second","skills":[
			{"rotation":4,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Tuck","backward":true}]}]}`+"`"+`)`, nil),
		chromedp.Reload(),
		chromedp.WaitReady(`.requirement-picker .chooser-button`, chromedp.ByQuery),
		chromedp.Evaluate(`[...document.querySelectorAll('.requirement-picker button')].find((b) => b.textContent.trim() === 'Copy and change').click()`, nil),
		chromedp.WaitVisible(`#requirements-writer-editor .rule-card`, chromedp.ByQuery),
		chromedp.Evaluate(`[...document.querySelectorAll('#requirements-writer-editor .rule-card-title .chip')].map((c) => c.textContent.trim()).join()`, &chips),
		chromedp.Value(`#requirements-writer-editor [name=name]`, &name, chromedp.ByQuery),
		chromedp.SetValue(`#requirements-writer-editor [name=name]`, "Our L7", chromedp.ByQuery),
		chromedp.Evaluate(`Alpine.$data(document.querySelector('.requirement-picker')).saveWriting()`, nil),
		chromedp.WaitNotVisible(`.requirements-writer`, chromedp.ByQuery),
		chromedp.Evaluate(`JSON.parse(localStorage.getItem('trampolineRoutines')).routines[0].requirements`, &saved),
		chromedp.Evaluate(`JSON.parse(localStorage.getItem('trampolineRequirementSets')).find((s) => s.id === JSON.parse(localStorage.getItem('trampolineRoutines')).routines[0].requirements)?.set.name || ''`, &setName),
	)
	if chips != "Not met,Not met,Not met" { // one skill: too few, too easy, and not the elements allowed
		t.Errorf("each rule says whether the routine meets it: %q", chips)
	}
	if name != "Copy of BUCS L7 · second exercise" {
		t.Errorf("a copy, named so: %q", name)
	}
	if strings.HasPrefix(saved, "builtin:") || setName != "Our L7" {
		t.Errorf("saved as one of yours and checked against: %q %q", saved, setName)
	}
}

// A rule's skill list is searchable: typing finds the skill, and Enter picks
// it, as choosing from the list does.
func TestSkillListSearchInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	var title string
	step(t, ctx, "searching a rule's skill list",
		chromedp.Navigate(srv.URL+"/"),
		chromedp.WaitReady(`.requirement-picker .chooser-button`, chromedp.ByQuery),
		chromedp.Evaluate(`Alpine.$data(document.querySelector('.requirement-picker')).writeRequirements('')`, nil),
		chromedp.WaitVisible(`#requirements-writer-editor #add-rule`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond), // htmx sets the editor up just after it's swapped in
		chromedp.SetValue(`#requirements-writer-editor #add-rule`, "include", chromedp.ByQuery),
		chromedp.Evaluate(`document.querySelector('#requirements-writer-editor #add-rule').dispatchEvent(new Event('change', {bubbles: true}))`, nil),
	)
	step(t, ctx, "a rule's skill list with its search",
		chromedp.WaitVisible(`#requirements-writer-editor .rule-card .select-search-input`, chromedp.ByQuery),
	)
	step(t, ctx, "typing a skill",
		chromedp.SendKeys(`#requirements-writer-editor .rule-card .select-search-input`, "barani", chromedp.ByQuery),
		chromedp.WaitVisible(`#requirements-writer-editor .select-search-option`, chromedp.ByQuery),
	)
	step(t, ctx, "picking it with Enter",
		chromedp.SendKeys(`#requirements-writer-editor .rule-card .select-search-input`, "\r", chromedp.ByQuery),
		chromedp.Poll(`document.querySelector('#requirements-writer-editor .rule-card-title')?.textContent.toLowerCase().includes('barani')`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Text(`#requirements-writer-editor .rule-card-title`, &title, chromedp.ByQuery),
	)
	if !strings.Contains(strings.ToLower(title), "barani") {
		t.Errorf("the barani is picked: %q", title)
	}
}

// Changing a field of the requirements editor redraws it without moving the
// page (the browser's scroll anchoring once threw it to the bottom).
func TestEditorKeepsItsPlaceInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	var before, after float64
	step(t, ctx, "changing a field in the editor",
		chromedp.EmulateViewport(1000, 700),
		chromedp.Navigate(srv.URL+"/requirements"),
		chromedp.WaitReady(`[x-data]`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`Alpine.$data(document.querySelector('[x-data]')).newSet()`, nil),
		chromedp.WaitVisible(`#set-editor #add-rule`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`(() => { const a = document.getElementById('add-rule'); a.value = 'linked'; a.dispatchEvent(new Event('change', {bubbles: true})); })()`, nil),
		chromedp.WaitVisible(`#set-editor [name="r0.max"]`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`(() => { const f = document.querySelector('[name="r0.max"]'); f.scrollIntoView({block: 'center'}); return window.scrollY; })()`, &before),
		chromedp.Evaluate(`(() => { const f = document.querySelector('[name="r0.max"]'); f.focus(); f.value = '2'; f.dispatchEvent(new Event('change', {bubbles: true})); })()`, nil),
		chromedp.Poll(`document.querySelector('.rule-card-title')?.textContent.includes('At most 2')`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Sleep(200*time.Millisecond),
		chromedp.Evaluate(`window.scrollY`, &after),
	)
	if before == 0 || after != before {
		t.Errorf("the page moved from %v to %v", before, after)
	}
}

// In a level's editor, requirements are written for an exercise right
// there: saved into the level and chosen for it, kept out of Your
// requirements unless ticked.
func TestWriteRequirementsInALevelInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	var chosen, listed bool
	var name string
	var inLevel bool
	step(t, ctx, "writing requirements for a level's exercise",
		chromedp.Navigate(srv.URL+"/requirements"),
		chromedp.WaitReady(`[x-data]`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`Alpine.$data(document.querySelector('[x-data]')).newLevel()`, nil),
		chromedp.WaitVisible(`#level-editor input[name=structure][value=voluntary]`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`(() => {
			document.getElementById('level-name').value = 'Club open';
			const v = document.querySelector('#level-editor input[name=structure][value=voluntary]');
			v.checked = true;
			v.dispatchEvent(new Event('change', {bubbles: true}));
		})()`, nil),
		chromedp.Poll(`!!document.querySelector('#level-editor [name="first.0"]')`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`[...document.querySelectorAll('#level-editor button')].find((b) => b.textContent.includes('Write new')).click()`, nil),
		chromedp.Poll(`!!document.querySelector('#level-write-area #set-editor')`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Evaluate(`document.querySelector('#level-write-area [name=name]').value`, &name),
		chromedp.Evaluate(`Alpine.$data(document.querySelector('[x-data]')).saveForLevel()`, nil),
		chromedp.Poll(`!Alpine.$data(document.querySelector('[x-data]')).levelWriting`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Poll(`(() => { const s = JSON.parse(localStorage.getItem('trampolineRequirementSets') || '[]')[0]; return !!s && document.querySelector('#level-editor [name="first.0"]')?.value === s.id; })()`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Evaluate(`(() => { const s = JSON.parse(localStorage.getItem('trampolineRequirementSets'))[0]; return document.querySelector('#level-editor [name="first.0"]').value === s.id; })()`, &chosen),
		chromedp.Evaluate(`JSON.parse(localStorage.getItem('trampolineRequirementSets'))[0].inLevel === true`, &inLevel),
		chromedp.Evaluate(`Alpine.$data(document.querySelector('[x-data]')).requirementSets().length > 0`, &listed),
	)
	if name != "Club open · both exercises" {
		t.Errorf("named after the level: %q", name)
	}
	if !chosen || !inLevel || listed {
		t.Errorf("chosen for the exercise %v, the level's own %v, in Your requirements %v", chosen, inLevel, listed)
	}
}

// Save on a new level closes the editor and lists the level, picked out.
func TestSaveClosesTheLevelEditorInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	var open, stayed bool
	var rows int
	var picked bool
	step(t, ctx, "saving a new level",
		chromedp.Navigate(srv.URL+"/requirements"),
		chromedp.WaitReady(`[x-data]`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`Alpine.$data(document.querySelector('[x-data]')).newLevel()`, nil),
		chromedp.WaitVisible(`#level-editor input[name=structure][value=voluntary]`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`document.getElementById('level-name').value = 'Club open'`, nil),
		// First try with problems: the editor stays. Then Save anyway closes it.
		chromedp.Evaluate(`Alpine.$data(document.querySelector('[x-data]')).saveEditing()`, nil),
		chromedp.Sleep(1*time.Second),
		chromedp.Evaluate(`!!Alpine.$data(document.querySelector('[x-data]')).editing`, &stayed),
		chromedp.Evaluate(`Alpine.$data(document.querySelector('[x-data]')).saveEditing()`, nil),
		chromedp.Poll(`(Alpine.$data(document.querySelector('[x-data]')).answerSaveAnyway(true), !Alpine.$data(document.querySelector('[x-data]')).editing)`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Evaluate(`!!document.getElementById('level-editor')`, &open),
		chromedp.Evaluate(`Alpine.$data(document.querySelector('[x-data]')).levels.length`, &rows),
		chromedp.Evaluate(`!!document.querySelector('[data-item-id].comp-picked')`, &picked),
	)
	if !stayed || open || rows != 1 || !picked {
		t.Errorf("stayed open on problems %v, editor still open %v, levels saved %d, row picked out %v", stayed, open, rows, picked)
	}
}

// A set routine is built on the requirements page, skill by skill, with the
// builder's search and skill card, and saved with the rest.
func TestBuildASetRoutineOnTheRequirementsPageInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	var tabs int
	var label, saved string
	// Steps of their own, each with its own time: CI's runners are slower.
	step(t, ctx, "opening + New set routine",
		chromedp.Navigate(srv.URL+"/requirements"),
		chromedp.WaitReady(`[x-data]`, chromedp.ByQuery),
		chromedp.Poll(`!!window.Alpine && !!Alpine.$data(document.querySelector('[x-data]'))`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Evaluate(`Alpine.$data(document.querySelector('[x-data]')).makingSetRoutine = true`, nil),
	)
	step(t, ctx, "the skill form loading",
		chromedp.Poll(`!!document.getElementById('skill-search') && !!document.getElementById('add-btn')`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Evaluate(`document.querySelectorAll('.set-routine-maker .picker-tab').length`, &tabs),
		// textContent: innerText is "" for a moment while the form shows.
		chromedp.Evaluate(`document.getElementById('add-btn').textContent.trim()`, &label),
	)
	// The search too is wired up just after the form is shown: it searches
	// again until there are results.
	step(t, ctx, "finding Seat Drop",
		chromedp.Evaluate(`Alpine.$data(document.querySelector('.set-routine-maker')).name = 'Club L1'`, nil),
		chromedp.Poll(`(() => {
			if (document.querySelector('#search-results .picker-skill')) { return true; }
			// The search only runs when the text changes: each try differs by a
			// space it ignores.
			const i = document.getElementById('skill-search');
			i.value = i.value === 'seat drop' ? 'seat drop ' : 'seat drop';
			i.dispatchEvent(new Event('input', {bubbles: true}));
			return false;
		})()`, nil, chromedp.WithPollingInterval(500*time.Millisecond)),
	)
	// htmx wires a result up just after it's shown: a click before then does
	// nothing, so it clicks again until the card has it.
	step(t, ctx, "loading it onto the card",
		chromedp.Poll(`(() => {
			if (document.querySelector('.skill-card-name')?.textContent.includes('Seat Drop')) { return true; }
			document.querySelector('#search-results .picker-skill')?.click();
			return false;
		})()`, nil, chromedp.WithPollingInterval(300*time.Millisecond)),
	)
	step(t, ctx, "adding it",
		chromedp.Evaluate(`Alpine.$data(document.querySelector('.set-routine-maker')).addFromForm()`, nil),
		chromedp.Poll(`Alpine.$data(document.querySelector('.set-routine-maker')).skills.length === 1`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
	)
	step(t, ctx, "saving the set routine",
		chromedp.Evaluate(`Alpine.$data(document.querySelector('.set-routine-maker')).save()`, nil),
		chromedp.Poll(`(JSON.parse(localStorage.getItem('trampolineRequirementSets') || '[]')).length === 1`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Evaluate(`(() => { const s = JSON.parse(localStorage.getItem('trampolineRequirementSets'))[0].set; return s.name + ': ' + s.rules.find((r) => r.type === 'sequence').sequence.map((m) => m.label).join(', '); })()`, &saved),
	)
	if tabs != 0 || !strings.Contains(label, "Add to the set routine") {
		t.Errorf("a cut-down form, adding to the set routine: %d tabs, %q", tabs, label)
	}
	if saved != "Club L1: Seat Drop" {
		t.Errorf("saved: %q", saved)
	}
}

// A body-landing tile takes off where the skill before it landed: after a
// seat drop, ½ Twist To Seat is a swivel hips; after a back drop, To Feet is
// back to feet; at the start of a routine, from feet.
func TestLandingTilesFollowInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	const seatDrop = `{"rotation":0,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Straight","seat_landing":true}`
	const backDrop = `{"rotation":1,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Straight","backward":true}`
	for _, tc := range []struct {
		name, before, group, tile, want, note string
	}{
		{"after a seat drop", seatDrop, "From a body landing", "½ Twist To Seat", "Seat Half Twist To Seat", "From seat, after Seat Drop · also called Swivel Hips"},
		{"after a back drop", backDrop, "From a body landing", "To Feet", "Back To Feet", "From back, after Back Drop"},
		{"first", "", "From a body landing", "½ Twist To Seat", "Half Twist To Seat", "From feet, at the start of the routine"},
	} {
		var name, note string
		step(t, ctx, "opening the builder "+tc.name,
			chromedp.Navigate(srv.URL+"/"),
			chromedp.Evaluate(`localStorage.setItem('trampolineRoutines', `+"`"+`{"current":"r1","routines":[{"id":"r1","name":"Test","skills":[`+tc.before+`]}]}`+"`"+`)`, nil),
			chromedp.Reload(),
			chromedp.WaitReady(`#skill-editor .skill-card-name`, chromedp.ByQuery),
			chromedp.Evaluate(`[...document.querySelectorAll('.picker-tab')].find((b) => b.textContent.trim() === 'Body landings').click()`, nil),
		)
		// htmx wires a tile up just after it's shown: it clicks again until the card has it.
		step(t, ctx, "choosing "+tc.tile+" "+tc.name,
			chromedp.Poll(`(() => {
				if (document.querySelector('#skill-editor .skill-card-follows')) { return true; }
				[...document.querySelectorAll('.picker-group[aria-label="`+tc.group+`"] .picker-option')].find((b) => b.textContent.trim() === '`+tc.tile+`').click();
				return false;
			})()`, nil, chromedp.WithPollingInterval(300*time.Millisecond)),
			chromedp.Text(`#skill-editor .skill-card-name`, &name, chromedp.ByQuery),
			chromedp.Text(`#skill-editor .skill-card-follows`, &note, chromedp.ByQuery),
		)
		if strings.TrimSpace(name) != tc.want || strings.TrimSpace(note) != tc.note {
			t.Errorf("%s, %s: %q (%q), want %q (%q)", tc.name, tc.tile, name, note, tc.want, tc.note)
		}
	}
}

// Typing a landing in the search ("to feet") puts its tile first, which
// takes off where the skill before landed: after a back drop, Back To Feet.
func TestLandingSearchFollowsInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	const backDrop = `{"rotation":1,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Straight","backward":true}`
	var name, note string
	step(t, ctx, "opening the builder after a back drop",
		chromedp.Navigate(srv.URL+"/"),
		chromedp.Evaluate(`localStorage.setItem('trampolineRoutines', `+"`"+`{"current":"r1","routines":[{"id":"r1","name":"Test","skills":[`+backDrop+`]}]}`+"`"+`)`, nil),
		chromedp.Reload(),
		chromedp.WaitReady(`#skill-editor .skill-card-name`, chromedp.ByQuery),
		chromedp.SendKeys(`#skill-search`, "to feet", chromedp.ByQuery),
		chromedp.WaitVisible(`#search-results .picker-skill`, chromedp.ByQuery),
	)
	step(t, ctx, "choosing the first result",
		chromedp.Poll(`(() => {
			if (document.querySelector('#skill-editor .skill-card-follows')) { return true; }
			document.querySelector('#search-results .picker-skill').click();
			return false;
		})()`, nil, chromedp.WithPollingInterval(300*time.Millisecond)),
		chromedp.Text(`#skill-editor .skill-card-name`, &name, chromedp.ByQuery),
		chromedp.Text(`#skill-editor .skill-card-follows`, &note, chromedp.ByQuery),
	)
	if strings.TrimSpace(name) != "Back To Feet" || strings.TrimSpace(note) != "From back, after Back Drop" {
		t.Errorf("searching to feet after a back drop: %q (%q), want Back To Feet (From back, after Back Drop)", name, note)
	}
}

// Add to routine stays where it is once pressed, though adding clears the
// search and its results close above it, and the message saying what was
// added, which lies over it on a phone, lets a press through: pressing the
// same place again adds the same skill again. A double tap adds it once. The
// room its results had goes a moment later, or as soon as the picker's used.
func TestAddStaysUnderTheFingerInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	const addTop = `document.getElementById('add-btn').getBoundingClientRect().top`
	const pickerRoom = `document.querySelector('#main-form .picker').style.minHeight`
	// press presses what's at the middle of where Add was, as a finger would.
	const press = `(() => { const at = document.elementFromPoint(window.addAt.x, window.addAt.y); at?.click(); return at?.id || at?.className || ''; })()`
	var before, after float64
	var pressed, room string
	var twice, anchored bool
	step(t, ctx, "finding a skill with the search on a phone",
		openBuilder(srv.URL, 390, 844, true, cardRoutines(1, false)),
		chromedp.SendKeys(`#skill-search`, "rudi", chromedp.ByQuery),
		poll(`document.querySelectorAll('#search-results .picker-skill').length > 4`),
		poll(`(() => { if (document.querySelector('#skill-editor .skill-card-name')?.textContent.includes('Rudi')) { return true; } document.querySelector('#search-results .picker-skill').click(); return false; })()`),
		chromedp.Evaluate(`document.getElementById('add-btn').scrollIntoView({block: 'end'}); document.activeElement.blur(); 0`, nil),
		chromedp.Sleep(200*time.Millisecond),
		chromedp.Evaluate(`(() => { const r = document.getElementById('add-btn').getBoundingClientRect(); window.addAt = {x: r.left + r.width / 2, y: r.top + r.height / 2}; return r.top; })()`, &before),
	)
	step(t, ctx, "adding it with a double tap, then again",
		chromedp.Evaluate(press+`; `+press, nil),
		poll(savedSkills(0, "rotation")+`.split(',').length === 2`),
		poll(`document.getElementById('skill-search').value === '' && document.querySelector('.tool-toast').getClientRects().length > 0`),
		chromedp.Sleep(450*time.Millisecond), // no longer a double tap
		chromedp.Evaluate(addTop, &after),
		chromedp.Evaluate(savedSkills(0, "rotation")+`.split(',').length === 2`, &twice),
		chromedp.Evaluate(press, &pressed),
		poll(savedSkills(0, "rotation")+`.split(',').length === 3`),
	)
	step(t, ctx, "the room going",
		poll(pickerRoom+` === ''`),
		chromedp.Evaluate(`document.documentElement.style.overflowAnchor === ''`, &anchored),
		chromedp.Sleep(450*time.Millisecond),
		chromedp.Evaluate(`document.getElementById('add-btn').click()`, nil),
		poll(pickerRoom+` !== ''`),
		chromedp.SendKeys(`#skill-search`, "b", chromedp.ByQuery),
		chromedp.Evaluate(pickerRoom, &room),
	)
	if math.Abs(after-before) >= 1 {
		t.Errorf("Add moved from %v to %v once pressed", before, after)
	}
	if !twice {
		t.Error("a double tap adds it once")
	}
	if pressed != "add-btn" {
		t.Errorf("pressing the same place again presses %q, not Add", pressed)
	}
	if !anchored || room != "" {
		t.Errorf("Add is let go (%v), and searching again takes the room at once (%q)", anchored, room)
	}
}

// A card is dragged into a new order by its head, which is a button (it
// opens the card), so the drag mustn't ignore it as it does ↑, ↓ and Edit.
func TestCardsDragByTheirHeadInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	const routine = `{"current":"r1","routines":[{"id":"r1","name":"Test","skills":[{"rotation":4,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Tuck","backward":true},{"rotation":0,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Tuck"}]}]}`
	var got struct{ Head, Up bool }
	step(t, ctx, "opening the builder with two skills",
		chromedp.Navigate(srv.URL+"/"),
		chromedp.Evaluate(`localStorage.setItem('trampolineRoutines', `+"`"+routine+"`"+`)`, nil),
		chromedp.Reload(),
		chromedp.WaitReady(`#routine-skills .card-toggle`, chromedp.ByQuery),
		chromedp.Poll(`!!Sortable.get(document.getElementById('routine-skills'))`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Evaluate(`(() => {
			const list = document.getElementById('routine-skills');
			const filter = Sortable.get(list).options.filter;
			const card = list.querySelector('.routine-skill-container');
			const ignored = (el) => !!Sortable.utils.closest(el, filter, list);
			return {Head: !ignored(card.querySelector('.card-toggle')), Up: ignored(card.querySelector('button:not(.card-toggle)'))};
		})()`, &got),
	)
	if !got.Head {
		t.Error("a drag from the card's head is ignored, so cards can't be dragged by their name")
	}
	if !got.Up {
		t.Error("a drag from ↑, ↓ or Edit should be ignored, so those stay clickable")
	}
}

// The picker's categories start closed: one opens its skills, another
// switches to it, and pressing the open one again closes it.
func TestPickerCategoriesOpenAndCloseInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	const shown = `[...document.querySelectorAll('.builder-add .picker-list')].filter((l) => l.offsetParent !== null).map((l) => l.getAttribute('aria-label')).join() || 'none'`
	tab := func(name string) chromedp.Action {
		return chromedp.Click(`//button[contains(@class, "picker-tab") and normalize-space() = "`+name+`"]`, chromedp.BySearch)
	}
	var start, jumps, singles, closed, expanded string
	step(t, ctx, "opening and closing the categories",
		chromedp.Navigate(srv.URL+"/"),
		chromedp.WaitVisible(`.builder-add .picker-tab`, chromedp.ByQuery),
		chromedp.Sleep(200*time.Millisecond),
		chromedp.Evaluate(shown, &start),
		tab("Jumps"), chromedp.Sleep(150*time.Millisecond), chromedp.Evaluate(shown, &jumps),
		tab("Singles"), chromedp.Sleep(150*time.Millisecond), chromedp.Evaluate(shown, &singles),
		chromedp.Evaluate(`[...document.querySelectorAll('.builder-add .picker-tab')].map((b) => b.getAttribute('aria-expanded')).join()`, &expanded),
		tab("Singles"), chromedp.Sleep(150*time.Millisecond), chromedp.Evaluate(shown, &closed),
	)
	if start != "none" || jumps != "Jumps" || singles != "Singles" || closed != "none" {
		t.Errorf("open categories: at the start %s, Jumps %s, Singles %s, Singles again %s; want none, Jumps, Singles, none", start, jumps, singles, closed)
	}
	if expanded != "false,false,true,false,false" {
		t.Errorf("the buttons should say which is open: %s", expanded)
	}
}

// A level made from the new-competition form: the form is kept, the level made
// and saved on the Requirements page, and back on the form its fields are as
// they were and the new level is ticked, ready to create the competition.
func TestNewLevelFromTheCompetitionFormInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, newTestServer(t).h)
	defer srv.Close()

	const app = `Alpine.$data(document.querySelector('[x-data]'))`
	var openAtFirst, groupOpen bool
	var hint, notice, name, date, tumbling, opens string
	var ownOpen, builtinTicked, ownTicked, noticeBack bool
	step(t, ctx, "filling in the form and asking for a new level",
		chromedp.Navigate(srv.URL+"/competitions/new"),
		chromedp.WaitVisible(`#own-levels summary`, chromedp.ByQuery),
		chromedp.Evaluate(`document.querySelector('#own-levels [data-own-none]').textContent.trim()`, &hint),
		chromedp.Evaluate(`document.getElementById('own-levels').open`, &openAtFirst),
		chromedp.SetValue(`#comp-name`, "Spring Open", chromedp.ByQuery),
		chromedp.SetValue(`#comp-date`, "2030-03-16", chromedp.ByQuery),
		chromedp.SetValue(`input[name=deadlineDate]`, "2030-03-09", chromedp.ByQuery),
		chromedp.Click(`input[name=opens][value=now]`, chromedp.ByQuery),
		chromedp.Evaluate(`document.querySelector('input[name=level][value="builtin-level:bucs-l3"]').checked = true`, nil),
		chromedp.Evaluate(`document.querySelector('textarea[name=tumbling]') ? (document.querySelector('textarea[name=tumbling]').value = 'Open') : null`, nil),
		chromedp.Click(`#own-levels [data-own-new]`, chromedp.ByQuery),
		chromedp.WaitVisible(`#level-name`, chromedp.ByID),
	)
	if !strings.Contains(hint, "Levels you make on the Requirements page appear here") {
		t.Errorf("the group is shown with no levels, saying where they come from: %q", hint)
	}
	step(t, ctx, "making and saving the level",
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Text(`.editor-head`, &notice, chromedp.ByQuery),
		// The editor, as it opened for the form, but with both exercises chosen.
		chromedp.Evaluate(app+`.openLevel({format: 1, name: 'Club open', first: {options: ['builtin:bucs-l7-second']}}, 'New level'); `+app+`.editing.forForm = true`, nil),
		chromedp.Sleep(500*time.Millisecond),
		chromedp.Evaluate(app+`.saveEditing()`, nil),
		chromedp.WaitVisible(`#new-competition`, chromedp.ByID),
		chromedp.Sleep(300*time.Millisecond),
	)
	if !strings.Contains(notice, "Making a level for your competition") || !strings.Contains(notice, "Back without saving") {
		t.Errorf("the editor says who it's for: %q", notice)
	}
	step(t, ctx, "back on the form",
		chromedp.Evaluate(`document.getElementById('comp-name').value`, &name),
		chromedp.Evaluate(`document.getElementById('comp-date').value`, &date),
		chromedp.Evaluate(`document.querySelector('input[name=opens]:checked').value`, &opens),
		chromedp.Evaluate(`document.querySelector('textarea[name=tumbling]') ? document.querySelector('textarea[name=tumbling]').value : 'Open'`, &tumbling),
		chromedp.Evaluate(`document.querySelector('input[name=level][value="builtin-level:bucs-l3"]').checked`, &builtinTicked),
		chromedp.Evaluate(`document.querySelector('#own-levels').open`, &ownOpen),
		chromedp.Evaluate(`document.querySelector('input[name=level][value="builtin-level:bucs-l3"]').closest('details').open`, &groupOpen),
		chromedp.Evaluate(`!!document.querySelector('#own-levels input[name=custom]:checked')`, &ownTicked),
		chromedp.Evaluate(`(document.querySelector('.notification.is-success')?.textContent.trim() ?? '') === 'Added Club open.'`, &noticeBack),
	)
	if name != "Spring Open" || date != "2030-03-16" || opens != "now" || tumbling != "Open" || !builtinTicked {
		t.Errorf("the form is as it was: %q %q %q %q built-in ticked %v", name, date, opens, tumbling, builtinTicked)
	}
	if !openAtFirst || !groupOpen {
		t.Errorf("own levels open with none made %v; the built-in group holding a tick open on return %v", openAtFirst, groupOpen)
	}
	if !ownOpen || !ownTicked || !noticeBack {
		t.Errorf("the new level is shown, ticked and said: open %v ticked %v notice %v", ownOpen, ownTicked, noticeBack)
	}

	var dash string
	step(t, ctx, "creating the competition",
		chromedp.Evaluate(`document.getElementById('new-competition').requestSubmit()`, nil),
		chromedp.Sleep(1500*time.Millisecond),
		chromedp.Evaluate(`document.body.innerText`, &dash),
	)
	for _, want := range []string{"Spring Open", "Club open", "BUCS L3"} {
		if !strings.Contains(dash, want) {
			t.Errorf("the competition holds %q: %s", want, dash)
		}
	}
}

// A refused new-competition form comes back with the own levels still ticked,
// and their group open.
func TestRefusedFormKeepsOwnLevelsTickedInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, newTestServer(t).h)
	defer srv.Close()

	var ticked, open bool
	step(t, ctx, "submitting a form with no name",
		chromedp.Navigate(srv.URL+"/competitions/new"),
		chromedp.WaitVisible(`#own-levels summary`, chromedp.ByQuery),
		chromedp.Evaluate(`localStorage.setItem('trampolineLevels', JSON.stringify([{id: 'l1', level: {format: 1, name: 'Club open', first: {options: ['builtin:bucs-l7-second']}}}]))`, nil),
		chromedp.Navigate(srv.URL+"/competitions/new"),
		chromedp.WaitVisible(`#own-levels summary`, chromedp.ByQuery),
		chromedp.Evaluate(`document.querySelector('#own-levels input[name=custom]').checked = true`, nil),
		chromedp.SetValue(`input[name=date]`, "2030-03-16", chromedp.ByQuery),
		chromedp.SetValue(`input[name=deadlineDate]`, "2030-03-09", chromedp.ByQuery),
		chromedp.Evaluate(`document.getElementById('new-competition').noValidate = true; document.getElementById('new-competition').requestSubmit()`, nil),
		chromedp.Sleep(1500*time.Millisecond),
		chromedp.WaitVisible(`#own-levels summary`, chromedp.ByQuery),
		chromedp.Evaluate(`!!document.querySelector('#own-levels input[name=custom]:checked')`, &ticked),
		chromedp.Evaluate(`document.getElementById('own-levels').open`, &open),
	)
	if !ticked || !open {
		t.Errorf("after the refusal the own level is ticked %v and its group open %v", ticked, open)
	}
}

// Close, and Back without saving, in a level editor opened for the form ask
// about changes first, then go back to the form as it was, with no new level.
func TestLeaveTheLevelEditorForTheFormInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, newTestServer(t).h)
	defer srv.Close()

	const app = `Alpine.$data(document.querySelector('[x-data]'))`
	var asked, stayed, back bool
	var name string
	var levels int
	step(t, ctx, "asking for a new level",
		chromedp.Navigate(srv.URL+"/competitions/new"),
		chromedp.WaitVisible(`#own-levels [data-own-new]`, chromedp.ByQuery),
		chromedp.SetValue(`#comp-name`, "Spring Open", chromedp.ByQuery),
		chromedp.Click(`#own-levels [data-own-new]`, chromedp.ByQuery),
		chromedp.WaitVisible(`#level-name`, chromedp.ByID),
		chromedp.Sleep(500*time.Millisecond),
		// Typed as a person does, and Close clicked with no blur before it.
		chromedp.Click(`#level-name`, chromedp.ByID),
		chromedp.SendKeys(`#level-name`, "Half done", chromedp.ByID),
		chromedp.Click(`.editor-head .buttons button:nth-child(2)`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(app+`.confirmClose`, &asked),
		chromedp.Evaluate(`location.pathname === '/requirements'`, &stayed),
	)
	if !asked || !stayed {
		t.Fatalf("Close asks first and stays: asked %v, still on Requirements %v", asked, stayed)
	}
	step(t, ctx, "discarding",
		chromedp.Evaluate(app+`.leaveForForm(true)`, nil),
		chromedp.WaitVisible(`#new-competition`, chromedp.ByID),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`location.pathname === '/competitions/new'`, &back),
		chromedp.Evaluate(`document.getElementById('comp-name').value`, &name),
		chromedp.Evaluate(`document.querySelectorAll('#own-levels input[name=custom]').length`, &levels),
	)
	if !back || name != "Spring Open" || levels != 0 {
		t.Errorf("back on the form as it was, no new level: back %v, name %q, own levels %d", back, name, levels)
	}
}

// The builder says what it's for to someone with nothing made yet, for that
// whole visit, so nothing moves as they add a skill; it isn't there the next
// time, nor on a screen too short for it.
func TestBuilderIntroInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, routes())
	defer srv.Close()

	const shown = `(() => { const p = document.querySelector('.builder-intro'); return !!p && p.offsetParent !== null; })()`
	// Whether each category can be tapped, rather than being under the card.
	const reachable = `[...document.querySelectorAll('.builder-add .picker-tab')].every((b) => { const r = b.getBoundingClientRect(); return b.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)); })`
	var first, added, again, short, phone, reach bool
	step(t, ctx, "the first visit, and the next",
		chromedp.EmulateViewport(375, 553),
		chromedp.Navigate(srv.URL+"/"),
		chromedp.WaitVisible(`.builder-add .picker-tab`, chromedp.ByQuery),
		chromedp.Sleep(200*time.Millisecond),
		chromedp.Evaluate(shown, &first),
		chromedp.Evaluate(reachable, &reach),
		chromedp.EmulateViewport(667, 330),
		chromedp.Evaluate(shown, &short),
		chromedp.EmulateViewport(375, 553),
		chromedp.Evaluate(shown, &phone),
		chromedp.Click(`//button[normalize-space() = "Add to routine"]`, chromedp.BySearch),
		chromedp.WaitVisible(`.routine-skill`, chromedp.ByQuery),
		chromedp.Evaluate(shown, &added),
		chromedp.Reload(),
		chromedp.WaitVisible(`.routine-skill`, chromedp.ByQuery),
		chromedp.Evaluate(shown, &again),
	)
	if !first || !phone || !added || again || short {
		t.Errorf("shown at first %v, back upright %v, after adding %v, next time %v, on its side %v; want true, true, true, false, false", first, phone, added, again, short)
	}
	if !reach {
		t.Error("on a small phone the categories are under the skill card")
	}
}
