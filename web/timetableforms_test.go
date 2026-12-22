package web

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/chromedp/chromedp"
)

// Everything a flight's card opens (Move a gymnast, Move or redraw, Change
// the times, the panel's seats) stays inside the card, however long the
// flights' names in its dropdowns are.
func TestTimetableFormsStayInTheirCard(t *testing.T) {
	h := competitionServer(t)
	level := "Club novice for those in their very first season"
	form := newCompetition()
	form.Add("custom", ownLevel(level, "level-a", "", ""))
	admin := created(t, h, form)
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	for _, name := range []string{"Siobhán McLoughlin-Fitzgerald", "Gráinne Fitzgerald"} {
		redirected(t, h, enter, url.Values{"gymnast": {name}, "level": {level}, "ex1Option": {"set-x"}, "ex1Skills": {voluntary}, "ex2Option": {"set-x"}, "ex2Skills": {voluntary}})
	}
	redirected(t, h, enter, bucsEntry("Ann"))
	redirected(t, h, admin+"/officials/add", url.Values{"name": {"Mary"}, "judge-trampoline": {"1"}, "chair-trampoline": {""}})
	tt := admin + "/timetable"
	redirected(t, h, tt+"/setup/days", url.Values{"day-0-name": {"Saturday"}, "day-0-start": {"09:00"}, "day-0-end": {"18:00"}})
	redirected(t, h, tt+"/setup/areas", url.Values{"area-0-name": {"Panel 1"}, "area-0-discipline": {"trampoline"}, "area-1-name": {"Panel 2"}, "area-1-discipline": {"trampoline"}, "add": {"1"}})
	redirected(t, h, tt+"/plan", url.Values{})

	ctx := browser(t)
	srv := browserServer(t, h)
	defer srv.Close()
	// Open everything on every card and fill every dropdown, then list what
	// sticks out of its card.
	const openAll = `(() => {
		document.querySelectorAll('.comp-flight details').forEach((d) => { d.open = true; });
		document.querySelectorAll('.comp-flight select').forEach((s) => s.dispatchEvent(new FocusEvent('focusin', { bubbles: true })));
		return document.querySelectorAll('.comp-flight select').length;
	})()`
	const out = `(() => {
		const bad = [];
		for (const card of document.querySelectorAll('.comp-flight')) {
			const right = card.getBoundingClientRect().right;
			for (const e of card.querySelectorAll('select, input, button, summary')) {
				const r = e.getBoundingClientRect();
				if (r.width && r.right > right + 1) { bad.push((e.getAttribute('aria-label') || e.name || e.textContent.trim()) + ' by ' + Math.round(r.right - right)); }
			}
		}
		return bad.join('; ');
	})()`
	for _, width := range []int64{320, 375, 769, 1280} {
		var selects int
		var bad string
		step(t, ctx, fmt.Sprintf("opening the forms at %d", width),
			chromedp.EmulateViewport(width, 900),
			chromedp.Navigate(srv.URL+tt),
			chromedp.WaitVisible(".comp-flight", chromedp.ByQuery),
			chromedp.Evaluate(openAll, &selects),
			chromedp.Evaluate(out, &bad),
		)
		if selects < 4 {
			t.Fatalf("expected the flights' dropdowns, found %d", selects)
		}
		if bad != "" {
			t.Errorf("at %d wide, outside the card: %s", width, bad)
		}
	}
}
