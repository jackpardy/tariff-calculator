package web

import (
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Someone without a club makes one from a competition's club link and comes
// back entered, with the admin link's notice first; a competition that has
// meanwhile closed, stopped or been deleted doesn't take it, but the club is
// still made and its page says why.
func TestNewClubFromACompetition(t *testing.T) {
	s := newTestServer(t, atTime(dayBefore))
	h := s.h
	admin := created(t, h, newCompetition())
	clubLink := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/club/")
	get := func(path string) string {
		return html.UnescapeString(do(t, h, http.MethodGet, path, nil).Body.String())
	}

	page := get(clubLink)
	newAt, haveAt := strings.Index(page, "New here?"), strings.Index(page, "Already have a club?")
	if newAt < 0 || haveAt < newAt || !strings.Contains(page, `href="`+clubLink+`/new"`) || !strings.Contains(page, "already entered") {
		t.Errorf("the club link offers a new club first: %s", page)
	}
	form := get(clubLink + "/new")
	if !strings.Contains(form, `action="`+clubLink+`/new"`) || !strings.Contains(form, "entered in Student Open") {
		t.Errorf("the form: %s", form)
	}
	rec := do(t, h, http.MethodPost, clubLink+"/new", url.Values{"name": {""}, "live": {"1"}})
	if body := html.UnescapeString(rec.Body.String()); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(body, "needs a name") || !strings.Contains(body, `action="`+clubLink+`/new"`) {
		t.Errorf("no name keeps the competition: %d %s", rec.Code, body)
	}

	to := redirected(t, h, clubLink+"/new", url.Values{"name": {"UCD"}, "live": {"1"}})
	club := get(to)
	link, entered := strings.Index(club, "Club admin link (keep it secret)"), strings.Index(club, "UCD is entered in Student Open.")
	if !strings.Contains(to, "new=created") || link < 0 || entered < link || !strings.Contains(club, "Go to Student Open →") {
		t.Errorf("the admin link first, then that it's entered: %s %s", to, club)
	}
	if rec := do(t, h, http.MethodGet, withoutQuery(to)+"/competitions/"+compIDOf(t, h, withoutQuery(to)), nil); rec.Code != http.StatusOK {
		t.Errorf("the way there: %d", rec.Code)
	}

	notEntered := func(name, why string, posted url.Values) {
		t.Helper()
		posted.Set("name", name)
		to := redirected(t, h, clubLink+"/new", posted)
		page := get(to)
		if !strings.Contains(page, "Club admin link (keep it secret)") || !strings.Contains(page, name+" wasn't entered in Student Open: "+why) || strings.Contains(page, "is entered in") {
			t.Errorf("%s: made, not entered (%s): %s", name, why, page)
		}
		if strings.Contains(get(withoutQuery(to)), "Go to Student Open") {
			t.Errorf("%s: not in it", name)
		}
	}
	// Paused since the form was shown.
	redirected(t, h, admin+"/live", url.Values{"opens": {"later"}})
	notEntered("Paused", "it isn't taking entries at the moment", url.Values{"live": {"1"}})
	// Not live when the form was shown: it takes clubs, as the club link does.
	if to := redirected(t, h, clubLink+"/new", url.Values{"name": {"Early"}}); !strings.Contains(get(to), "Early is entered in Student Open.") {
		t.Error("a club can be entered before it goes live")
	}
	redirected(t, h, admin+"/live", url.Values{"opens": {"now"}})

	s.clock.set(inDublin(2030, 4, 1, 10, 0))
	if page := get(clubLink); !strings.Contains(page, "Entries have closed, so a new club can't be entered") || strings.Contains(page, "already entered") {
		t.Errorf("closed, the card doesn't promise it: %s", page)
	}
	notEntered("Late", "entries have closed", url.Values{"live": {"1"}})

	deleteIt(t, h, admin)
	notEntered("After", "its organiser has deleted it", url.Values{"live": {"1"}})
}

// The limit on making clubs covers those made from a competition.
func TestNewClubFromACompetitionIsLimited(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, newCompetition())
	clubLink := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/club/")
	for i := range maxClubsPerHour {
		redirected(t, h, "/clubs", url.Values{"name": {string(rune('A' + i))}})
	}
	if rec := do(t, h, http.MethodPost, clubLink+"/new", url.Values{"name": {"One more"}}); rec.Code != http.StatusTooManyRequests {
		t.Errorf("past the limit: %d", rec.Code)
	}
}

// A member who has just joined can copy their link there and then.
func TestJoinedCopyMyLink(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, newCompetition())
	c := aClub(t, h, admin, "UCD", true)
	join := pathIn(t, do(t, h, http.MethodGet, c.page+"/members", nil).Body.String(), "/clubs/join/")
	to := redirected(t, h, join, url.Values{"name": {"Róisín"}})
	page := html.UnescapeString(do(t, h, http.MethodGet, to, nil).Body.String())
	full := "http://example.com" + withoutQuery(to)
	for _, want := range []string{"You've joined.</strong> This page is yours, and it's saved on this phone.", "send it to yourself now.", `data-copy="` + full + `"`, "Copy my link", "<noscript>"} {
		if !strings.Contains(page, want) {
			t.Errorf("want %q: %s", want, page)
		}
	}
	if later := do(t, h, http.MethodGet, withoutQuery(to), nil).Body.String(); strings.Contains(later, "Copy my link") {
		t.Error("only just after joining")
	}
}
