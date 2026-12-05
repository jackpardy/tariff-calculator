package web

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// plannedAt makes a competition with an own level (Club novice) and BUCS L3,
// an entry in each, a timetable planned and published, and Mary able to judge.
func plannedAt(t *testing.T) (h http.Handler, admin, fay string) {
	t.Helper()
	h = competitionServer(t)
	form := newCompetition()
	form.Add("custom", ownLevel("Club novice", "level-a", "", ""))
	admin = created(t, h, form)
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	fay = withoutQuery(redirected(t, h, enter, url.Values{"gymnast": {"Fay"}, "level": {"Club novice"}, "ex1Option": {"set-x"}, "ex1Skills": {voluntary}, "ex2Option": {"set-x"}, "ex2Skills": {voluntary}}))
	redirected(t, h, enter, bucsEntry("Ann"))
	for _, name := range []string{"Mary", "Tom", "Una", "Vic", "Wes", "Xan"} {
		redirected(t, h, admin+"/officials/add", url.Values{"name": {name}, "judge-trampoline": {"1"}, "chair-trampoline": {""}})
	}
	tt := admin + "/timetable"
	redirected(t, h, tt+"/setup/days", url.Values{"day-0-name": {"Saturday"}, "day-0-start": {"09:00"}, "day-0-end": {"18:00"}})
	redirected(t, h, tt+"/plan", url.Values{})
	redirected(t, h, tt+"/publish", url.Values{"action": {"publish"}})
	return h, admin, fay
}

// A level renamed from Settings renames its flights in the draft and the
// published timetable: the gymnasts aren't marked as having moved, the seats
// name the new level, and the gymnast's own page shows it with its flight.
func TestRenameFollowsIntoTimetable(t *testing.T) {
	h, admin, fay := plannedAt(t)
	tt := admin + "/timetable"
	if page := do(t, h, http.MethodGet, fay, nil).Body.String(); !strings.Contains(page, "<strong>Club novice</strong>") {
		t.Fatalf("Fay sees her flight at Club novice before the rename")
	}
	redirected(t, h, admin+"/levels", url.Values{"level": {"builtin-level:bucs-l3", "builtin-level:fig-ag3"}, "keep": {"Club novice"},
		"custom": {ownLevel("Club starter", "level-a", "Club novice", "")}})

	page := do(t, h, http.MethodGet, tt, nil).Body.String()
	if strings.Contains(page, "Club novice") || strings.Contains(page, "Now Club starter") || !strings.Contains(page, "Club starter") {
		t.Error("the draft's flight is Club starter, its gymnast not marked as moved")
	}
	if !strings.Contains(page, "Everything fits") || strings.Contains(page, "no longer offered") {
		t.Error("nothing to report about a rename")
	}
	if strings.Contains(page, "Changes not published") {
		t.Error("the rename needn't wait for a publish: draft and published agree")
	}
	if own := do(t, h, http.MethodGet, fay, nil).Body.String(); !strings.Contains(own, "<strong>Club starter</strong>") || strings.Contains(own, "Club novice") {
		t.Errorf("Fay's own page shows Club starter with its flight: %s", own)
	}
	if strings.Contains(do(t, h, http.MethodGet, admin+"/officials", nil).Body.String(), "Club novice") {
		t.Log("officials still name the old level somewhere") // offers are carried only if asked
	}
}

// A level taken away leaves its flights, reported on the Flights card and in
// the notice, and no seat problems are reported for them.
func TestRemovedLevelFlightsAreReported(t *testing.T) {
	h, admin, _ := plannedAt(t)
	tt := admin + "/timetable"
	redirected(t, h, tt+"/officials", url.Values{"action": {"rota"}, "anyway": {"1"}})
	loc := redirected(t, h, admin+"/levels", url.Values{"level": {"builtin-level:fig-ag3"}, "keep": {"Club novice"}})
	if got := noticeOf(t, loc); !strings.Contains(got, " The timetable has 1 flight for BUCS L3: move or remove the entries, then plan again.") {
		t.Errorf("the notice says the timetable has flights for it: %q", got)
	}
	page := do(t, h, http.MethodGet, tt, nil).Body.String()
	if !strings.Contains(page, "1 flight is for BUCS L3, which is no longer offered: move or remove its entries, then plan again") || strings.Contains(page, "Everything fits") {
		t.Error("the Flights card reports the flight")
	}
	if regexp.MustCompile(`\d+ seat problem`).MatchString(page) || strings.Contains(page, "can&#39;t take the") {
		t.Errorf("no seat problems for the removed level: %s", regexp.MustCompile(`.{200}(\d+ seat problem|can&#39;t take the).{200}`).FindString(page))
	}
	// Assigning again leaves them be, with no seat counted empty for them.
	redirected(t, h, tt+"/officials", url.Values{"action": {"rota"}, "anyway": {"1"}})
	if page := do(t, h, http.MethodGet, tt, nil).Body.String(); strings.Contains(page, "BUCS L3 on Panel") && strings.Contains(page, "seats empty") {
		t.Error("seats at the removed level aren't counted empty")
	}
}

// The same for tumbling taken away through Events. (Its line changed in
// place would be a rename: TestRenameTypedLevel.)
func TestRemovedTumblingLevelFlightsAreReported(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Set("tumbling", "Novice\nElite")
	admin := created(t, h, form)
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	redirected(t, h, enter, url.Values{"gymnast": {"Tia"}, "discipline": {"tumbling"}, "level": {"Novice"}})
	tt := admin + "/timetable"
	redirected(t, h, tt+"/setup/days", url.Values{"day-0-name": {"Saturday"}, "day-0-start": {"09:00"}, "day-0-end": {"18:00"}})
	redirected(t, h, tt+"/plan", url.Values{})
	loc := redirected(t, h, admin+"/events", url.Values{"tumbling": {"Elite"}})
	if got := noticeOf(t, loc); !strings.Contains(got, "The timetable has 1 flight for Tumbling Novice") {
		t.Errorf("the notice: %q", got)
	}
	if page := do(t, h, http.MethodGet, tt, nil).Body.String(); !strings.Contains(page, "1 flight is for Tumbling Novice, which is no longer offered") {
		t.Error("the Flights card reports it")
	}
}
