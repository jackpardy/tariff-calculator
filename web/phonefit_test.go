package web

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// asOnAPhone opens everything that folds on a page, with small fields' text
// the size Safari on an iPhone has it (styles.css, which only it follows),
// and lists what doesn't fit or can't be tapped: the page wider than the
// screen; a field or button past its edge; choices run together on a line; a
// field or button too short for a finger. Rows made to scroll sideways are
// left out, as is Feedback, the same on every page.
const asOnAPhone = `(() => {
	const sheet = new CSSStyleSheet();
	sheet.replaceSync('.input.is-small:not([type="file"]), .textarea.is-small { font-size: 16px; }');
	document.adoptedStyleSheets = [sheet];
	const aside = (e) => e.closest('.site-feedback, .tabs, .comp-tl-sheets, .comp-role-tabs');
	document.querySelectorAll('details').forEach((d) => { if (!aside(d)) { d.open = true; } });
	const W = window.innerWidth;
	const bad = [];
	if (document.documentElement.scrollWidth > W) { 
		const wide = [...document.querySelectorAll('main *')].filter((e) => !aside(e) && e.getBoundingClientRect().right > W + 1).pop();
		bad.push('the page is ' + document.documentElement.scrollWidth + ' wide' + (wide ? ', with ' + wide.outerHTML.slice(0, 120) : ''));
	}
	const name = (e) => (e.getAttribute('aria-label') || e.textContent.trim() || e.name || e.tagName).slice(0, 40);
	for (const e of document.querySelectorAll('button, .button, select, summary, .input, textarea')) {
		const r = e.getBoundingClientRect();
		if (!r.width || aside(e) || e.matches('.delete, [aria-hidden="true"]')) { continue; }
		if (r.right > W + 1) { bad.push(name(e) + ' goes ' + Math.round(r.right - W) + ' past the edge'); }
		if (r.height < 28) { bad.push(name(e) + ' is ' + Math.round(r.height) + ' high'); }
	}
	const choices = [...document.querySelectorAll('label.radio, label.checkbox')].map((e) => [e, e.getBoundingClientRect()]).filter(([, r]) => r.width);
	for (let i = 1; i < choices.length; i++) {
		const [before, a] = choices[i - 1], [e, b] = choices[i];
		if (Math.abs(a.top - b.top) < 4 && b.left >= a.right - 1 && b.left - a.right < 6) { bad.push(name(before) + ' and ' + name(e) + ' run together'); }
	}
	return [...new Set(bad)].slice(0, 8).join('; ');
})()`

// The competition's and club's pages, everything on them open, fit a phone
// and can be tapped, the organiser's too: an organiser has a laptop for the
// planning, but not always with them.
func TestPagesFitAPhoneInABrowser(t *testing.T) {
	ctx := browser(t)
	h, _ := competitionServerAt(t, dayBefore)
	admin := created(t, h, newCompetition())
	club := aClub(t, h, admin, "Waterford Institute", true, "Ann", "Bea")
	do(t, h, http.MethodPost, club.page+"/coaches", url.Values{"name": {"Alexandra O'Shaughnessy"}})
	publishedWith(t, h, admin, "Cal", "Dee")
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	srv := browserServer(t, h)
	defer srv.Close()

	pages := []string{
		"/competitions/new", enter,
		admin, admin + "/people", admin + "/fees", admin + "/settings", admin + "/desk", admin + "/day?day=0",
		admin + "/timetable", admin + "/timetable/setup", admin + "/officials", admin + "/timetable/delay", admin + "/timetable/leave",
		club.page + "/members", club.page + "/coaches", club.page + "/settings", club.members["Ann"],
	}
	for _, width := range []int64{320, 375} {
		for _, path := range pages {
			if code := do(t, h, http.MethodGet, path, nil).Code; code != http.StatusOK {
				t.Fatalf("%s answers %d", path, code)
			}
			var bad string
			step(t, ctx, fmt.Sprintf("%s at %d", path, width),
				chromedp.EmulateViewport(width, 800),
				chromedp.Navigate(srv.URL+path),
				chromedp.WaitReady("main", chromedp.ByQuery),
				chromedp.Evaluate(asOnAPhone, &bad),
			)
			if bad != "" {
				t.Errorf("%s at %d wide: %s", path, width, bad)
			}
		}
	}
}

// A page fresh from the server doesn't say "You're offline" because the
// phone says it is: Safari can go on saying so after a change of network. The
// connection dropping while it's open does.
func TestFreshPageIsNotOfflineInABrowser(t *testing.T) {
	ctx := browser(t)
	h := competitionServer(t)
	srv := browserServer(t, h)
	defer srv.Close()
	var fresh, dropped bool
	step(t, ctx, "a page on a phone that says it's offline",
		chromedp.ActionFunc(func(ctx context.Context) error {
			_, err := page.AddScriptToEvaluateOnNewDocument(`Object.defineProperty(navigator, 'onLine', { get: () => false })`).Do(ctx)
			return err
		}),
		chromedp.Navigate(srv.URL+"/competitions/new"),
		poll(`document.readyState === 'complete' && document.querySelector('[data-offline-when]').textContent !== ''`),
		chromedp.Evaluate(`!document.querySelector('.comp-offline').hidden`, &fresh),
		chromedp.Evaluate(`window.dispatchEvent(new Event('offline')), !document.querySelector('.comp-offline').hidden`, &dropped),
	)
	if fresh || !dropped {
		t.Errorf("the offline banner on a fresh page: %v, want none; once the connection drops: %v, want it", fresh, dropped)
	}
}

// Find a name on the day, on a phone, shows who it found right under it: how
// each area is running steps aside until it's cleared.
func TestFindANameOnTheDayOnAPhoneInABrowser(t *testing.T) {
	ctx := browser(t)
	h, _ := competitionServerAt(t, dayBefore)
	admin := created(t, h, newCompetition())
	publishedWith(t, h, admin, "Ann", "Bea", "Cal")
	srv := browserServer(t, h)
	defer srv.Close()
	const shown = `(() => {
		const seen = (e) => !!e && e.checkVisibility();
		return [...document.querySelectorAll('.comp-day-person')].filter(seen).map((e) => e.dataset.name).join(',') + '|' + seen(document.querySelector('.comp-day-card-flight'));
	})()`
	find := func(name string) chromedp.Action {
		return chromedp.Evaluate(fmt.Sprintf(`(() => { const s = document.querySelector('[data-list-search]'); s.value = %q; s.dispatchEvent(new Event('input', { bubbles: true })); })()`, name), nil)
	}
	var found, cleared string
	step(t, ctx, "finding a name",
		chromedp.EmulateViewport(375, 800),
		chromedp.Navigate(srv.URL+admin+"/day?day=0"),
		chromedp.WaitVisible(`[data-list-search]`, chromedp.ByQuery),
		find("bea"), poll(shown+`.startsWith('Bea|')`), chromedp.Evaluate(shown, &found),
		find(""), poll(shown+`.startsWith('|')`), chromedp.Evaluate(shown, &cleared),
	)
	if found != "Bea|false" || cleared != "|true" {
		t.Errorf("searching shows %q, want Bea and not the flight; cleared, %q, want the flight again", found, cleared)
	}
}

// A phone's keyboard leaves people's names, and what's searched for, as typed.
func TestNamesAreLeftAsTyped(t *testing.T) {
	h, _ := competitionServerAt(t, dayBefore)
	admin := created(t, h, newCompetition())
	publishedWith(t, h, admin, "Ann")
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	for path, field := range map[string]string{enter: `name="gymnast"`, admin + "/people": `data-list-search`, "/clubs/new": `id="club-name"`} {
		body := do(t, h, http.MethodGet, path, nil).Body.String()
		_, tag, ok := strings.Cut(body, field)
		tag, _, _ = strings.Cut(tag, ">")
		if !ok || !strings.Contains(tag, `autocorrect="off"`) || !strings.Contains(tag, `spellcheck="false"`) {
			t.Errorf("%s on %s can be corrected as it's typed: %s", field, path, tag)
		}
	}
}
