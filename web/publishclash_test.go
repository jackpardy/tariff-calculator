package web

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// Publishing a timetable that has someone in two places at once says so
// first, and only once: what's published already isn't asked about again.
func TestPublishAsksAboutTwoPlaces(t *testing.T) {
	h, _ := competitionServerAt(t, dayBefore)
	form := newCompetition()
	form.Set("tumbling", "Novice")
	admin := created(t, h, form)
	club := aClub(t, h, admin, "UCD", true, "Ann")
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	redirected(t, h, enter, url.Values{"gymnast": {"Bob"}, "discipline": {"tumbling"}, "level": {"Novice"}})
	tt := admin + "/timetable"
	redirected(t, h, tt+"/plan", url.Values{})

	// Both at 09:00. Ann enters tumbling too, and is put in Bob's flight.
	redirected(t, h, formAction(t, memberCompetitionPage(t, h, club.members["Ann"]), club.members["Ann"]+"/competitions/"), url.Values{"discipline": {"tumbling"}, "level": {"Novice"}})
	redirected(t, h, formAction(t, clubEntriesPage(t, h, club.page), club.page+"/competitions/"), url.Values{"which": {"all"}})
	page := do(t, h, http.MethodGet, tt, nil).Body.String()
	to := regexp.MustCompile(`<option value="([^"]+)" data-group="tumbling">[^<]*Tumbling Novice`).FindStringSubmatch(page)
	waiting := regexp.MustCompile(`(?s)not in a flight</strong>.*?name="entry" value="([^"]+)"`).FindStringSubmatch(page)
	if to == nil || waiting == nil {
		t.Fatalf("Ann's tumbling can be put in Bob's flight: %v %v %s", to, waiting, page)
	}
	redirected(t, h, tt+"/entry", url.Values{"entry": {waiting[1]}, "to": {to[1]}, "anyway": {"1"}})

	rec := do(t, h, http.MethodPost, tt+"/publish", url.Values{"action": {"publish"}})
	ask := unescape(rec.Body.String())
	if rec.Code != http.StatusOK || !strings.Contains(ask, "This has people in two places at once:") || !regexp.MustCompile(`Ann is in .+ at once`).MatchString(ask) || !strings.Contains(ask, "Publish anyway") {
		t.Fatalf("asked first: %d %s", rec.Code, ask)
	}
	if page := do(t, h, http.MethodGet, club.members["Ann"], nil).Body.String(); strings.Contains(page, "09:00") {
		t.Error("nothing's published yet")
	}
	redirected(t, h, tt+"/publish", url.Values{"action": {"publish"}, "anyway": {"1"}})

	// Changed otherwise, it isn't asked about again.
	redirected(t, h, enter, bucsEntry("Cat"))
	redirected(t, h, tt+"/publish", url.Values{"action": {"publish"}})
}

// The plan's notice counts the gymnasts, and the entries too where someone
// is in more than one event.
func TestPlannedCountsPeople(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Set("tumbling", "Novice")
	admin := created(t, h, form)
	club := aClub(t, h, admin, "UCD", true, "Ann", "Bea")
	planned := func() string {
		return noticeOf(t, redirected(t, h, admin+"/timetable/plan", url.Values{"anyway": {"1"}}))
	}
	if got := planned(); !strings.HasPrefix(got, "Planned 2 gymnasts.") {
		t.Errorf("each in one event: %q", got)
	}
	redirected(t, h, formAction(t, memberCompetitionPage(t, h, club.members["Ann"]), club.members["Ann"]+"/competitions/"), url.Values{"discipline": {"tumbling"}, "level": {"Novice"}})
	redirected(t, h, formAction(t, clubEntriesPage(t, h, club.page), club.page+"/competitions/"), url.Values{"which": {"all"}})
	if got := planned(); !strings.HasPrefix(got, "Planned 3 entries, from 2 gymnasts.") {
		t.Errorf("Ann in two: %q", got)
	}
}
