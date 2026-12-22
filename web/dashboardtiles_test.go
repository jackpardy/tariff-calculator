package web

import (
	"net/http"
	"net/url"
	"regexp"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// tiles are the entries page's tiles, "value label" each, with where they go.
func tiles(page string) map[string]string {
	out := map[string]string{}
	for _, m := range regexp.MustCompile(`(?:<a class="comp-tile[^"]*" href="([^"]*)"|<div class="comp-tile")>\s*<span class="comp-tile-value">([^<]*)</span>\s*<span class="comp-tile-label">([^<]*)</span>`).FindAllStringSubmatch(page, -1) {
		out[m[2]+" "+m[3]] = m[1]
	}
	return out
}

func TestDashboardTiles(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, newCompetition())
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	// A new competition has nothing to do.
	if got := tiles(do(t, h, http.MethodGet, admin, nil).Body.String()); len(got) != 0 {
		t.Errorf("a new competition has no tiles: %v", got)
	}
	redirected(t, h, enter, url.Values{
		"gymnast": {"C. Ryan"}, "level": {"BUCS L3"}, "ex1Option": {"builtin:bucs-l3-option-1"},
		"ex2Option": {"builtin:bucs-l3-second"}, "ex2Skills": {voluntary},
	})
	redirected(t, h, admin+"/concerns", url.Values{"text": {"Check element 7"}})

	page := do(t, h, http.MethodGet, admin, nil).Body.String()
	got := tiles(page)
	for tile, href := range map[string]string{
		"1 message or concern": "#concerns",
		"1 card with problems": admin + "?problems=1",
		"1 not checked":        admin + "?checked=no",
	} {
		if got[tile] != href {
			t.Errorf("tile %q goes to %q, not %q: %v", tile, got[tile], href, got)
		}
	}
	if len(got) != 4 { // and the days left
		t.Errorf("tiles: %v", got)
	}
	// The counts aren't said twice.
	for _, gone := range []string{"message or concern open", "Below the entries", `<p class="heading">with problems</p>`, `<p class="heading">not checked</p>`} {
		if regexp.MustCompile(regexp.QuoteMeta(gone)).MatchString(page) {
			t.Errorf("%q is in a tile now", gone)
		}
	}

	// Helpers see what they can do something about.
	cards := tiles(do(t, h, http.MethodGet, madeLink(t, h, admin, "Judges", "cards"), nil).Body.String())
	if _, ok := cards["1 message or concern"]; ok || cards["1 not checked"] == "" {
		t.Errorf("a cards link checks cards and resolves nothing: %v", cards)
	}
	chair := tiles(do(t, h, http.MethodGet, madeLink(t, h, admin, "Chair", "chair"), nil).Body.String())
	if _, ok := chair["1 not checked"]; ok || chair["1 card with problems"] == "" {
		t.Errorf("a chair's link can't check cards: %v", chair)
	}
}

func TestClosingTile(t *testing.T) {
	deadline := time.Date(2027, 2, 13, 23, 59, 0, 0, local)
	for _, c := range []struct {
		now          time.Time
		value, label string
	}{
		{time.Date(2026, 12, 22, 10, 0, 0, 0, local), "53 days", "until entries close, 13 Feb"},
		{time.Date(2027, 2, 12, 23, 59, 0, 0, local), "1 day", "until entries close, 13 Feb"},
		{time.Date(2027, 2, 13, 9, 0, 0, 0, local), "Today", "entries close at 23:59"},
		{time.Date(2027, 2, 14, 0, 0, 0, 0, local), "Entries closed", "13 Feb"},
	} {
		if got := closingTile(deadline, c.now); got.Value != c.value || got.Label != c.label {
			t.Errorf("at %v: %q %q", c.now, got.Value, got.Label)
		}
	}
}

// The page's script counts the list again, and still says one of one.
func TestListCountOfOneInBrowser(t *testing.T) {
	ctx := browser(t)
	h := competitionServer(t)
	admin := created(t, h, newCompetition())
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	redirected(t, h, enter, url.Values{
		"gymnast": {"C. Ryan"}, "level": {"BUCS L3"}, "ex1Option": {"builtin:bucs-l3-option-1"},
		"ex2Option": {"builtin:bucs-l3-second"}, "ex2Skills": {voluntary},
	})
	srv := browserServer(t, h)
	defer srv.Close()
	var count string
	step(t, ctx, "search the entries", chromedp.Navigate(srv.URL+admin),
		chromedp.SendKeys(`[data-list-search]`, "Ryan", chromedp.ByQuery),
		chromedp.Text(`[data-list-count]`, &count, chromedp.ByQuery))
	if count != "1 entry" {
		t.Errorf("the count says %q", count)
	}
}
