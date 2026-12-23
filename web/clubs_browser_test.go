package web

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// awaited has Evaluate wait for a promise's value.
func awaited(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) }

// Remove from this device asks in place, then takes exactly that link out of
// everything the browser keeps, its pages' offline copies with it.
func TestRemoveASavedLinkInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, newTestServer(t).h)
	defer srv.Close()

	// Two clubs run here, one of them saved as coached too; a member link of
	// the first one's name stays.
	const set = `(() => {
		const link = (path, name) => ({ name, url: location.origin + path });
		localStorage.setItem('trampolineClubs', JSON.stringify([link('/clubs/admin/gone', 'UCD'), link('/clubs/admin/gone2', 'UCD')]));
		localStorage.setItem('trampolineCoachLinks', JSON.stringify([link('/clubs/admin/gone', 'UCD again')]));
		localStorage.setItem('trampolineMemberLinks', JSON.stringify([link('/clubs/member/stays', 'Ann · UCD')]));
		localStorage.setItem('trampolineRequirementSets', JSON.stringify([{ id: 's1', set: {}, kept: location.origin + '/clubs/admin/gone' }]));
		localStorage.setItem('trampolineOpenLevels:/clubs/admin/gone', '[]');
		localStorage.setItem('trampolineOpenLevels:/clubs/admin/gone2', '[]');
		return caches.open('pages-v1').then((c) => Promise.all(['/clubs/admin/gone', '/clubs/admin/gone/members', '/clubs/coach/gone~x', '/clubs/admin/gone2', '/clubs/member/stays']
			.map((p) => c.put(p, new Response('x', { headers: { 'Content-Type': 'text/html' } }))))).then(() => true);
	})()`
	const kept = `caches.open('pages-v1').then((c) => c.keys()).then((keys) => JSON.stringify({
		cache: keys.map((k) => new URL(k.url).pathname).sort(),
		storage: Object.keys(localStorage).filter((k) => k.startsWith('trampoline')).sort().map((k) => k + '=' + localStorage.getItem(k).replaceAll(location.origin, '')),
	}))`
	const row = `[...document.querySelectorAll('.comp-hub-row')].find((li) => li.querySelector('a').textContent === 'UCD')`
	var ok bool
	var before, asked, after, names, byHand string
	step(t, ctx, "asking to remove, then keeping",
		chromedp.Navigate(srv.URL+"/competitions"),
		chromedp.WaitReady(`body`, chromedp.ByQuery),
		chromedp.Evaluate(set, &ok, awaited),
		chromedp.Navigate(srv.URL+"/competitions"),
		chromedp.WaitVisible(`[data-remove-link]`, chromedp.ByQuery),
		chromedp.Evaluate(kept, &before, awaited),
		chromedp.Evaluate(row+`.querySelector('[data-remove-link]').click()`, nil),
		chromedp.Evaluate(row+`.querySelector('.comp-ask').textContent`, &asked),
		// Where the browser won't copy, the link is shown.
		chromedp.Evaluate(`Object.defineProperty(navigator, 'clipboard', { value: { writeText: () => Promise.reject(new Error('no')) }, configurable: true })`, nil),
		chromedp.Evaluate(row+`.querySelector('.comp-ask [data-copy]').click()`, nil),
		chromedp.Sleep(200*time.Millisecond),
		chromedp.Evaluate(`(() => { const i = document.querySelector('.comp-ask input'); return i.checkVisibility() ? i.value.replace(location.origin, '') : ''; })()`, &byHand),
		chromedp.Evaluate(row+`.querySelector('[data-ask-keep]').click()`, nil),
		chromedp.Evaluate(kept, &after, awaited),
	)
	if !strings.Contains(asked, "Remove UCD from this device?") || !strings.Contains(asked, "keeps working elsewhere") {
		t.Errorf("the ask: %q", asked)
	}
	if byHand != "/clubs/admin/gone" {
		t.Errorf("the link to copy by hand: %q", byHand)
	}
	if after != before {
		t.Errorf("Keep it keeps everything: %s then %s", before, after)
	}

	step(t, ctx, "removing",
		chromedp.Evaluate(row+`.querySelector('[data-remove-link]').click()`, nil),
		chromedp.Evaluate(row+`.querySelector('[data-ask-remove]').click()`, nil),
		chromedp.Sleep(500*time.Millisecond),
		chromedp.Evaluate(kept, &after, awaited),
		chromedp.Evaluate(`[...document.querySelectorAll('.comp-hub-row > a')].map((a) => a.textContent).join()`, &names),
	)
	if names != "UCD,Ann · UCD" {
		t.Errorf("the rows left: %q", names)
	}
	if strings.Contains(after, `gone\"`) || strings.Contains(after, "gone/members") || strings.Contains(after, "gone~x") || strings.Contains(after, `gone"`) {
		t.Errorf("nothing of it is left: %s", after)
	}
	for _, want := range []string{"/clubs/admin/gone2", "/clubs/member/stays", "trampolineOpenLevels:/clubs/admin/gone2", `trampolineRequirementSets=[{\"id\":\"s1\",\"set\":{}}]`} {
		if !strings.Contains(after, want) {
			t.Errorf("%s stays: %s", want, after)
		}
	}

	var empty bool
	step(t, ctx, "removing the rest",
		chromedp.Evaluate(`(async () => { for (;;) { const b = document.querySelector('.comp-hub-row [data-remove-link]'); if (!b) { return true; } b.click(); document.querySelector('[data-ask-remove]').click(); await new Promise((r) => setTimeout(r, 200)); } })()`, &ok, awaited),
		chromedp.Evaluate(`!document.querySelector('[data-hub-empty]').hidden && [...document.querySelectorAll('[data-hub-list]')].every((b) => b.hidden)`, &empty),
	)
	if !empty {
		t.Error("the last one gone leaves the page saying there's nothing")
	}
}

// Tick all ticks a group of levels and no other, says how many, and unticks.
func TestTickAllLevelsInABrowser(t *testing.T) {
	ctx := browser(t)
	srv := browserServer(t, newTestServer(t).h)
	defer srv.Close()

	const group = `document.querySelector('#new-competition > fieldset details.comp-level-group:not(#own-levels)')`
	const state = `(() => { const g = ` + group + `; return [g.querySelector('[data-tick-all] button').textContent, g.querySelector('[data-tick-all] span').textContent, g.querySelectorAll('input:checked').length, g.querySelectorAll('input').length, document.querySelectorAll('input[name=level]:checked').length].join('|'); })()`
	var at, one, all, none string
	step(t, ctx, "ticking",
		chromedp.Navigate(srv.URL+"/competitions/new"),
		chromedp.WaitVisible(`#new-competition`, chromedp.ByQuery),
		chromedp.Evaluate(group+`.open = true`, nil),
		chromedp.Evaluate(state, &at),
		chromedp.Evaluate(group+`.querySelector('input').click()`, nil),
		chromedp.Evaluate(state, &one),
		chromedp.Evaluate(group+`.querySelector('[data-tick-all] button').click()`, nil),
		chromedp.Evaluate(state, &all),
		chromedp.Evaluate(group+`.querySelector('[data-tick-all] button').click()`, nil),
		chromedp.Evaluate(state, &none),
	)
	parts := strings.Split(all, "|")
	n := parts[3]
	if at != "Tick all "+n+"|0 ticked|0|"+n+"|0" || one != "Tick all "+n+"|1 ticked|1|"+n+"|1" || all != "Untick all|"+n+" ticked|"+n+"|"+n+"|"+n || none != at {
		t.Errorf("at %q, one %q, all %q, none %q", at, one, all, none)
	}
}

// A club saved here comes first on a competition's club link; and on the club's
// page, Enter a member and Take a member out open under both buttons.
func TestClubChoiceAndTakeOutInABrowser(t *testing.T) {
	ctx := browser(t)
	s := newTestServer(t)
	admin := created(t, s.h, newCompetition())
	clubLink := pathIn(t, do(t, s.h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/club/")
	c := aClub(t, s.h, admin, "UCD", true, "X")
	comp := compIDOf(t, s.h, c.page)
	redirected(t, s.h, c.page+"/members/"+memberIDs(t, s.h, c.page)["X"]+"/competitions/"+comp+"/offer", url.Values{"marshal": {"1"}})
	srv := browserServer(t, s.h)
	defer srv.Close()

	const order = `[...document.querySelectorAll('.comp-club-choice')].map((b) => b.querySelector('h2').textContent + ':' + b.querySelector('.button').classList.contains('is-primary')).join()`
	var fresh, saved string
	step(t, ctx, "the club link, without and with a saved club",
		chromedp.Navigate(srv.URL+clubLink),
		chromedp.WaitVisible(`.comp-club-choice`, chromedp.ByQuery),
		chromedp.Evaluate(order, &fresh),
		chromedp.Navigate(srv.URL+c.page),
		chromedp.WaitVisible(`h1`, chromedp.ByQuery),
		chromedp.Navigate(srv.URL+clubLink),
		chromedp.WaitVisible(`#saved-club`, chromedp.ByQuery),
		chromedp.Evaluate(order, &saved),
	)
	if fresh != "New here?:true,Already have a club?:false" || saved != "Already have a club?:true,New here?:false" {
		t.Errorf("fresh %q, saved %q", fresh, saved)
	}

	const shown = `[...document.querySelectorAll('.comp-opens-pair > .comp-opens-form')].map((f) => f.checkVisibility()).join() + ' ' + (() => { const [a, b] = document.querySelectorAll('.comp-opens-pair > details > summary'); const f = document.querySelector('.comp-opens-pair > .comp-opens-form:not([hidden])'); return a.offsetTop === b.offsetTop && (!f || f.offsetTop >= a.offsetTop + a.offsetHeight) && (!f || f.offsetLeft === a.parentElement.offsetLeft); })()`
	var shut, first, second string
	step(t, ctx, "taking a member out",
		chromedp.EmulateViewport(1280, 800),
		chromedp.Navigate(srv.URL+c.page+"/competitions/"+comp),
		chromedp.WaitVisible(`.comp-opens-pair summary`, chromedp.ByQuery),
		chromedp.Evaluate(shown, &shut),
		chromedp.Click(`.comp-opens-pair > details:nth-of-type(1) > summary`, chromedp.ByQuery),
		chromedp.Sleep(200*time.Millisecond),
		chromedp.Evaluate(shown, &first),
		chromedp.Click(`.comp-opens-pair > details:nth-of-type(2) > summary`, chromedp.ByQuery),
		chromedp.Sleep(200*time.Millisecond),
		chromedp.Evaluate(shown, &second),
	)
	if shut != "false,false true" || first != "true,false true" || second != "false,true true" {
		t.Errorf("shut %q, first %q, second %q", shut, first, second)
	}
}

// A coach's "waiting for you" and "The rest" headings go while the list is
// searched, and come back.
func TestCoachHeadingsWhileSearchingInABrowser(t *testing.T) {
	ctx := browser(t)
	s := newTestServer(t)
	form := newCompetition()
	form.Set("signoff", "1")
	admin := created(t, s.h, form)
	c := aClub(t, s.h, admin, "UCD", true)
	coach := pathIn(t, do(t, s.h, http.MethodPost, c.page+"/coaches", url.Values{"name": {"Declan"}}).Body.String(), "/clubs/coach/")
	join := pathIn(t, do(t, s.h, http.MethodGet, c.page+"/members", nil).Body.String(), "/clubs/join/")
	for _, name := range []string{"Eve", "Fay"} {
		m := withoutQuery(redirected(t, s.h, join, url.Values{"name": {name}}))
		redirected(t, s.h, formAction(t, memberCompetitionPage(t, s.h, m), m+"/competitions/"), bucsEntry(""))
	}
	first := regexp.MustCompile(`href="(` + regexp.QuoteMeta(coach) + `/members/[^"]+)">Eve</a>`).FindStringSubmatch(do(t, s.h, http.MethodGet, coach, nil).Body.String())[1]
	redirected(t, s.h, html.UnescapeString(first), url.Values{"signed": {"1"}})
	srv := browserServer(t, s.h)
	defer srv.Close()

	const shown = `[...document.querySelectorAll('.comp-group-row, [data-list-row]')].filter((r) => r.checkVisibility()).map((r) => r.querySelector('th, a').textContent.trim()).join()`
	var before, searching, after string
	step(t, ctx, "searching the coach's list",
		chromedp.Navigate(srv.URL+coach),
		chromedp.WaitVisible(`[data-list-search]`, chromedp.ByQuery),
		chromedp.Evaluate(shown, &before),
		chromedp.SendKeys(`[data-list-search]`, "ev", chromedp.ByQuery),
		chromedp.Evaluate(shown, &searching),
		chromedp.SendKeys(`[data-list-search]`, "\b\b", chromedp.ByQuery),
		chromedp.Evaluate(shown, &after),
	)
	if before != "1 waiting for you,Fay,The rest,Eve" || searching != "Eve" || after != before {
		t.Errorf("before %q, searching %q, after %q", before, searching, after)
	}
}
