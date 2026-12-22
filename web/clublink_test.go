package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Once entries have closed, the club link enters no more clubs, unless their
// members can still ask to enter late; a club entered already goes to its
// page. It says which before a club tries.
func TestClubLinkOnceClosed(t *testing.T) {
	h, clock := competitionServerAt(t, dayBefore)
	admin := created(t, h, newCompetition())
	link := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/club/")
	ucd := aClub(t, h, admin, "UCD", false, "Ann")
	made := func(name string) string { return withoutQuery(redirected(t, h, "/clubs", url.Values{"name": {name}})) }
	dcu, tcd := made("DCU"), made("TCD")
	redirected(t, h, admin+"/late/settings", url.Values{"late-level": {"1"}}) // changes, not new entries
	clock.set(afterDeadline)

	if page := do(t, h, http.MethodGet, link, nil).Body.String(); !strings.Contains(page, "Open its page") || strings.Contains(page, ">Enter it<") {
		t.Errorf("closed, it only opens an entered club's page: %s", page)
	}
	rec := do(t, h, http.MethodPost, link, url.Values{"clubAdmin": {dcu}})
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(unescape(rec.Body.String()), "Entries for Student Open have closed, so DCU can't be entered.") {
		t.Errorf("a new club is refused: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(do(t, h, http.MethodGet, dcu, nil).Body.String(), "Student Open") {
		t.Error("DCU isn't entered")
	}
	if notice := noticeOf(t, redirected(t, h, link, url.Values{"clubAdmin": {ucd.page}})); notice != "UCD is entered in Student Open already." {
		t.Errorf("an entered club goes to its page: %q", notice)
	}

	// Taking late entries: entered, and told what members can do.
	redirected(t, h, admin+"/late/settings", url.Values{"late-new": {"1"}})
	if notice := noticeOf(t, redirected(t, h, link, url.Values{"clubAdmin": {tcd}})); notice != "TCD is entered in Student Open. Entries have closed, so members can only ask the organiser to enter late." {
		t.Errorf("with late entries: %q", notice)
	}
}

// A club entered before the competition opens isn't told its members can
// enter now.
func TestClubLinkBeforeItOpens(t *testing.T) {
	h, _ := competitionServerAt(t, dayBefore)
	form := newCompetition()
	form.Set("opens", "later")
	admin := created(t, h, form)
	link := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/club/")
	club := withoutQuery(redirected(t, h, "/clubs", url.Values{"name": {"UCD"}}))
	if notice := noticeOf(t, redirected(t, h, link, url.Values{"clubAdmin": {club}})); notice != "UCD is entered in Student Open. Members can add their entries once the organiser opens it." {
		t.Errorf("not open yet: %q", notice)
	}
}
