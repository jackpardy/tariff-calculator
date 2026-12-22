package web

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// "Sign off the 3 waiting" goes through a coach's waiting entries: on to the
// next after each answer, past one skipped, and back to the list saying what's
// left.
func TestCoachGoesThroughTheWaiting(t *testing.T) {
	h, clock := competitionServerAt(t, dayBefore)
	form := newCompetition()
	form.Set("signoff", "1")
	admin := created(t, h, form)
	c := aClub(t, h, admin, "UCD", true)
	coach := pathIn(t, do(t, h, http.MethodPost, c.page+"/coaches", url.Values{"name": {"Declan"}}).Body.String(), "/clubs/coach/")
	join := pathIn(t, do(t, h, http.MethodGet, c.page+"/members", nil).Body.String(), "/clubs/join/")
	// Three members, with an entry each.
	for _, name := range []string{"Eve", "Fay", "Gil"} {
		m := withoutQuery(redirected(t, h, join, url.Values{"name": {name}}))
		redirected(t, h, formAction(t, memberCompetitionPage(t, h, m), m+"/competitions/"), bucsEntry(""))
	}

	home := func() string { return html.UnescapeString(do(t, h, http.MethodGet, coach, nil).Body.String()) }
	button := regexp.MustCompile(`<a class="button is-primary comp-phone-wide" href="([^"]+)">Sign off the (\d+) waiting →</a>`)
	m := button.FindStringSubmatch(home())
	if m == nil || m[2] != "3" {
		t.Fatalf("the button: %v", m)
	}
	if page := home(); !strings.Contains(page, "3 waiting for you") || strings.Contains(page, "3 to sign off") || strings.Contains(page, ">The rest<") {
		t.Error("the heading, with no chip repeating it and no rest yet")
	}
	eve := m[1]
	link := regexp.MustCompile(`<a class="button is-small is-text" href="([^"]+)">Skip this one</a>`)
	open := func(path string) (action, skip string) {
		page := html.UnescapeString(do(t, h, http.MethodGet, path, nil).Body.String())
		s := link.FindStringSubmatch(page)
		if s == nil {
			t.Fatalf("no way to skip at %s", path)
		}
		return formAction(t, page, coach+"/members/"), s[1]
	}
	action, fay := open(eve)
	if !strings.Contains(action, "walk=1") || !strings.Contains(fay, "walk=1") {
		t.Errorf("the walk goes on: %s, %s", action, fay)
	}

	// Skipped on to Fay; signing her goes on to Gil, two still waiting.
	action, gil := open(fay)
	to := redirected(t, h, action, url.Values{"signed": {"1"}})
	if !strings.HasSuffix(withoutQuery(to), withoutQuery(gil)) || !strings.HasSuffix(noticeOf(t, to), "2 left to sign off.") {
		t.Errorf("on to Gil: %s", to)
	}
	// Gil is the last: back to the list, saying Eve was skipped.
	action, back := open(gil)
	if back != coach {
		t.Errorf("skipping the last goes back to the list: %s", back)
	}
	to = redirected(t, h, action, url.Values{"signed": {"1"}})
	if withoutQuery(to) != coach || !strings.HasSuffix(noticeOf(t, to), "1 you skipped still waiting.") {
		t.Errorf("after the last: %s", to)
	}
	page := home()
	if m := button.FindStringSubmatch(page); m == nil || m[2] != "1" {
		t.Errorf("one left on the button: %v", m)
	}
	// The one waiting comes first, the signed ones under "The rest".
	waiting, eveAt, rest, fayAt := strings.Index(page, "1 waiting for you"), strings.Index(page, ">Eve</a>"), strings.Index(page, ">The rest<"), strings.Index(page, ">Fay</a>")
	if !(waiting > 0 && waiting < eveAt && eveAt < rest && rest < fayAt) {
		t.Errorf("order: %d %d %d %d", waiting, eveAt, rest, fayAt)
	}
	// Opened from the list, it's as it was: no walk, no skip.
	plain := regexp.MustCompile(`<a href="([^"]+)">Eve</a>`).FindStringSubmatch(page)[1]
	if entry := do(t, h, http.MethodGet, plain, nil).Body.String(); strings.Contains(entry, "Skip this one") || strings.Contains(entry, "walk=1") {
		t.Error("an entry opened from the list")
	}
	action, _ = open(button.FindStringSubmatch(page)[1])
	to = redirected(t, h, action, url.Values{"signed": {"1"}})
	if withoutQuery(to) != coach || !strings.HasSuffix(noticeOf(t, to), "All the entries for Student Open are signed off.") {
		t.Errorf("all signed off: %s", to)
	}
	if page := home(); button.MatchString(page) || strings.Contains(page, "waiting for you") {
		t.Error("nothing left to go through")
	}

	// "Not yet" is an answer: it isn't waiting, and not everything is signed.
	action = strings.Replace(plain, coach, coach, 1) + "&walk=1"
	to = redirected(t, h, action, url.Values{"signed": {"0"}})
	if !strings.HasSuffix(noticeOf(t, to), "Nothing else is waiting for you there.") || button.MatchString(home()) {
		t.Errorf("not yet: %s", to)
	}

	// Waiting again, but the coach can't answer: no button.
	id := regexp.MustCompile(`/coaches/([^/"]+)/signs-off`).FindStringSubmatch(do(t, h, http.MethodGet, c.page+"/coaches", nil).Body.String())[1]
	gilMember := withoutQuery(redirected(t, h, join, url.Values{"name": {"Hal"}}))
	redirected(t, h, formAction(t, memberCompetitionPage(t, h, gilMember), gilMember+"/competitions/"), bucsEntry(""))
	if !button.MatchString(home()) {
		t.Fatal("Hal waits")
	}
	redirected(t, h, c.page+"/coaches/"+id+"/signs-off", url.Values{"on": {"0"}})
	if button.MatchString(home()) {
		t.Error("a coach who doesn't sign off has no button")
	}
	redirected(t, h, c.page+"/coaches/"+id+"/signs-off", url.Values{"on": {"1"}})
	clock.set(inDublin(2030, 4, 1, 10, 0))
	if button.MatchString(home()) {
		t.Error("sign-off closed: no button")
	}
}
