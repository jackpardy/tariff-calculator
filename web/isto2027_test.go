package web

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// ISTO's 2027 levels in the Routine Builder: one is found by its whole name
// or as "L6", as BUCS's are however they're typed, and the exercises are
// called what ISTO calls them, the set and the voluntary.
func TestISTO2027LevelInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, newTestServer(t).h)
	defer srv.Close()

	const app = `Alpine.$data(document.querySelector('[x-data]'))`
	found := func(query string) (names []string) {
		t.Helper()
		step(t, ctx, "searching for "+query,
			chromedp.Evaluate(app+`.chooser.q = '`+query+`'`, nil),
			chromedp.Sleep(100*time.Millisecond),
			chromedp.Evaluate(`[...document.querySelectorAll('.chooser-panel')].find((p) => p.offsetParent).querySelectorAll('.chooser-option').values().filter((o) => o.offsetParent).map((o) => o.textContent.trim()).toArray()`, &names),
		)
		return names
	}
	step(t, ctx, "opening New level",
		chromedp.Navigate(srv.URL+"/"),
		chromedp.WaitVisible(`#routine-view`, chromedp.ByQuery),
		chromedp.Evaluate(`[...document.querySelectorAll('a')].find((a) => a.textContent.trim() === 'Levels').click()`, nil),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`[...document.querySelectorAll('button')].find((b) => b.offsetParent && b.textContent.trim().startsWith('+ New level')).click()`, nil),
		chromedp.Sleep(300*time.Millisecond),
	)
	for query, want := range map[string][]string{
		"ISTO Level 6": {"ISTO Level 6"},
		"isto l6":      {"ISTO Level 6"},
		"level 6":      {"ISTO Level 6", "BUCS L6"},
		"BUCS L6":      {"BUCS L6"},
	} {
		if got := found(query); !slices.Equal(got, want) {
			t.Errorf("%q finds %q, want %q", query, got, want)
		}
	}

	var tabs []string
	var empty string
	found("ISTO Level 6")
	step(t, ctx, "opening the level",
		chromedp.Evaluate(`[...document.querySelectorAll('.chooser-option')].find((o) => o.offsetParent).click()`, nil),
		chromedp.Sleep(500*time.Millisecond),
		chromedp.Evaluate(app+`.entryTabs().map((t) => t.label)`, &tabs),
		chromedp.Evaluate(`document.getElementById('routine-view').textContent.trim()`, &empty),
	)
	if !slices.Equal(tabs, []string{"Set", "Voluntary"}) {
		t.Errorf("the tabs are %q", tabs)
	}
	if want := "No routine for this set yet. Choose one above: a new routine or one you've built."; empty != want {
		t.Errorf("the empty set says %q, want %q", empty, want)
	}
}

// A skill repeated at a Disability level counts once and is no problem, so
// nothing warns about it: not the builder, nor the view screen. At a level
// that doesn't allow it, both do.
func TestAllowedRepeatIsNoWarning(t *testing.T) {
	routine := `[{"rotation":4,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Tuck","backward":true},` +
		`{"rotation":0,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Tuck","backward":false},` +
		`{"rotation":4,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Tuck","backward":true}]`
	for set, warned := range map[string]bool{"builtin:isto-2027-disability-l1": false, "builtin:isto-2027-l2-vol": true} {
		form := url.Values{"routineData": {routine}, "requirementSet": {set}}
		if page := postForm(t, "/routine", form).Body.String(); strings.Contains(page, "duplicate-skill") != warned || !strings.Contains(page, "difficulty doesn&#39;t count again") {
			t.Errorf("%s in the builder: warned %v, want %v", set, !warned, warned)
		}
		if page := postForm(t, "/view", form).Body.String(); strings.Contains(page, "⚠") != warned {
			t.Errorf("%s on the view screen: warned %v, want %v", set, !warned, warned)
		}
	}
}
