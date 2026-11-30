package web

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// The organiser can mark a pair's "may need a new partner" flag dealt with,
// from the entry's page; it's in the history, and the entrant's page loses it.
func TestPartnerFlagMarkedDealtWith(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, eventsCompetition())
	clubLink := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/club/")
	ucd := withoutQuery(redirected(t, h, "/clubs", url.Values{"name": {"UCD"}}))
	redirected(t, h, clubLink, url.Values{"clubAdmin": {ucd}})
	a := withoutQuery(redirected(t, h, pathIn(t, do(t, h, http.MethodGet, ucd+"/members", nil).Body.String(), "/clubs/join/"), url.Values{"name": {"A"}}))
	dcu := withoutQuery(redirected(t, h, "/clubs", url.Values{"name": {"DCU"}}))
	b := withoutQuery(redirected(t, h, pathIn(t, do(t, h, http.MethodGet, dcu+"/members", nil).Body.String(), "/clubs/join/"), url.Values{"name": {"Adam Brown"}}))
	save := formAction(t, memberCompetitionPage(t, h, a), a+"/competitions/")
	redirected(t, h, save, url.Values{"discipline": {"synchro"}, "level": {"BUCS L3"}, "partnerName": {"Adam Brown"}, "partnerClub": {"DCU"},
		"ex1Option": {"builtin:bucs-l3-option-1"}, "ex2Option": {"builtin:bucs-l3-second"}, "ex2Skills": {voluntary}})
	redirected(t, h, pathIn(t, memberCompetitionPage(t, h, a), "/competitions/partner/"), url.Values{"link": {"http://example.com" + b}})
	redirected(t, h, formAction(t, clubEntriesPage(t, h, ucd), ucd+"/competitions/"), url.Values{"which": {"all"}})
	redirected(t, h, dcu+"/members/"+memberIDs(t, h, dcu)["Adam"]+"/remove", url.Values{"anyway": {"1"}})

	dash := html.UnescapeString(do(t, h, http.MethodGet, admin, nil).Body.String())
	e := regexp.MustCompile(`<li><a href="(` + regexp.QuoteMeta(admin) + `/entries/[^"]+)">A & Adam Brown`).FindStringSubmatch(dash)
	if e == nil {
		t.Fatal("the pair's line links to it")
	}
	if page := do(t, h, http.MethodGet, e[1], nil).Body.String(); !strings.Contains(page, "Mark as dealt with") {
		t.Fatal("the entry's page has the button")
	}
	redirected(t, h, e[1]+"/partner-dealt-with", url.Values{})
	if page := html.UnescapeString(do(t, h, http.MethodGet, e[1], nil).Body.String()); strings.Contains(page, "may need a new partner") {
		t.Error("the flag is still on the entry's page")
	}
	if page := html.UnescapeString(memberCompetitionPage(t, h, a)); strings.Contains(page, "tell the organiser, or change your partner") {
		t.Error("the entrant's page still has it")
	}
	if !strings.Contains(do(t, h, http.MethodGet, admin+"/history", nil).Body.String(), "dealt with") {
		t.Error("the history")
	}
}
