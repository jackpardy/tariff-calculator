package web

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// typedPlanned makes a competition offering one discipline's typed levels
// (tumbling or DMT, one a line) beside trampoline and the other discipline's
// Novice, with Tia and Una entered
// at the first, Tia's entry checked, the first level split into men and
// women, flown separately and limited to 6, and a timetable planned and
// published. It returns Tia's own page.
func typedPlanned(t *testing.T, discipline, levels string) (h http.Handler, admin, tia string) {
	t.Helper()
	h = competitionServer(t)
	form := newCompetition()
	form.Set(discipline, levels)
	other := map[string]string{"tumbling": "dmt", "dmt": "tumbling"}[discipline]
	form.Set(other, "Novice")
	admin = created(t, h, form)
	first := strings.SplitN(levels, "\n", 2)[0]
	event := map[string]string{"tumbling": "Tumbling ", "dmt": "DMT "}[discipline] + first
	redirected(t, h, admin+"/split", url.Values{"split": {"some"}, "splitLevel": {event}})
	limit := regexp.MustCompile(`name="(limit-\d+)"[^>]*aria-label="Limit for ` + event + `"`).FindStringSubmatch(do(t, h, http.MethodGet, admin+"/settings", nil).Body.String())
	if limit == nil {
		t.Fatalf("a limit for %s", event)
	}
	redirected(t, h, admin+"/limits", url.Values{limit[1]: {"6"}})
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	tia = withoutQuery(redirected(t, h, enter, url.Values{"gymnast": {"Tia"}, "discipline": {discipline}, "level": {first}, "category": {"Women"}}))
	redirected(t, h, enter, url.Values{"gymnast": {"Una"}, "discipline": {discipline}, "level": {first}, "category": {"Women"}})
	page := do(t, h, http.MethodGet, admin, nil).Body.String()
	ids := regexp.MustCompile(`href="` + regexp.QuoteMeta(admin) + `/entries/([^"#]+)"`).FindStringSubmatch(page)
	if ids == nil {
		t.Fatalf("an entry to check: %s", page)
	}
	redirected(t, h, admin+"/entries/"+ids[1]+"/check", url.Values{"checked": {"1"}})
	tt := admin + "/timetable"
	redirected(t, h, tt+"/setup/days", url.Values{"day-0-name": {"Saturday"}, "day-0-start": {"09:00"}, "day-0-end": {"18:00"}})
	redirected(t, h, tt+"/setup/timings", timingsWith(url.Values{"per-" + discipline: {"2"}, "between-" + discipline: {"10"}, "max-" + discipline: {"15"},
		"per-" + other: {"2"}, "between-" + other: {"10"}, "max-" + other: {"15"}, "separate": {"some"}, "separateLevel": {event}}))
	if page := do(t, h, http.MethodGet, tt+"/setup", nil).Body.String(); !strings.Contains(page, `name="separateLevel" value="`+event+`" checked`) {
		t.Fatalf("%s is flown men and women separately", event)
	}
	redirected(t, h, tt+"/plan", url.Values{})
	redirected(t, h, tt+"/publish", url.Values{"action": {"publish"}})
	if page := do(t, h, http.MethodGet, tt, nil).Body.String(); !strings.Contains(page, event) {
		t.Fatalf("the timetable has a flight for %s: %s", event, page)
	}
	return h, admin, tia
}

// A tumbling or DMT level renamed in place, its line changed, takes with it
// its entries (checks kept), its split and limit, and its flights in the
// draft and published timetable, as a renamed trampoline level does; the
// other discipline's level of the same name stays where it is.
func TestRenameTypedLevel(t *testing.T) {
	for _, c := range []struct{ discipline, other, from, to string }{
		{"tumbling", "dmt", "Tumbling Novice", "Tumbling Starter"},
		{"dmt", "tumbling", "DMT Novice", "DMT Starter"},
	} {
		t.Run(c.discipline, func(t *testing.T) {
			h, admin, tia := typedPlanned(t, c.discipline, "Novice\nElite")
			tt := admin + "/timetable"
			loc := redirected(t, h, admin+"/events", url.Values{c.discipline: {"Starter\nElite"}, c.other: {"Novice"}})
			// Tia's entry, checked, was the first on the page; find it again.
			ids := regexp.MustCompile(`href="` + regexp.QuoteMeta(admin) + `/entries/([^"#]+)"`)
			if got, want := noticeOf(t, loc), "Events changed. "+c.from+" is now "+c.to+": its 2 entries moved with it."; got != want {
				t.Errorf("the notice: %q, want %q", got, want)
			}
			dash := do(t, h, http.MethodGet, admin, nil).Body.String()
			if strings.Contains(dash, "no longer offered") || strings.Contains(dash, "doesn&#39;t offer") || !strings.Contains(dash, c.to) {
				t.Error("the entries are at the new name, with no problem about their level")
			}
			if own := do(t, h, http.MethodGet, tia, nil).Body.String(); !strings.Contains(own, "Entered at "+c.to+".") || strings.Contains(own, c.from) ||
				!strings.Contains(own, "<strong>"+c.to+" Women</strong>") {
				t.Error("Tia's own page follows, with her flight")
			}
			settings := do(t, h, http.MethodGet, admin+"/settings", nil).Body.String()
			if !strings.Contains(settings, `name="splitLevel" value="`+c.to+`" checked`) || strings.Contains(settings, `value="`+c.from+`"`) {
				t.Error("the split follows the rename")
			}
			if !strings.Contains(settings, c.to+" 6") {
				t.Error("the limit follows")
			}
			if other := map[string]string{"tumbling": "DMT Novice", "dmt": "Tumbling Novice"}[c.discipline]; !strings.Contains(settings, `aria-label="Limit for `+other+`"`) {
				t.Errorf("%s, of the same name, stays", other)
			}
			if page := do(t, h, http.MethodGet, tt+"/setup", nil).Body.String(); !strings.Contains(page, `name="separateLevel" value="`+c.to+`" checked`) {
				t.Error("the timetable's separate flights follow the rename")
			}
			page := do(t, h, http.MethodGet, tt, nil).Body.String()
			if strings.Contains(page, c.from) || !strings.Contains(page, c.to) || strings.Contains(page, "no longer offered") {
				t.Error("the draft's flights are at the new name, nothing reported")
			}
			if strings.Contains(page, "Changes not published") {
				t.Error("the published timetable follows too: draft and published agree")
			}
			checked := ids.FindStringSubmatch(dash)
			if entry := do(t, h, http.MethodGet, admin+"/entries/"+checked[1], nil).Body.String(); !strings.Contains(entry, "Checked") {
				t.Error("the organiser's check is kept")
			}
		})
	}
}

// A level taken away and another added elsewhere isn't a rename: entries
// stay at the old name, flagged.
func TestRemoveAndAddTypedLevelIsNoRename(t *testing.T) {
	h, admin, _ := typedPlanned(t, "tumbling", "Novice\nElite")
	redirected(t, h, admin+"/split", url.Values{"split": {""}})
	loc := redirected(t, h, admin+"/events", url.Values{"tumbling": {"Elite\nStarter"}})
	got := noticeOf(t, loc)
	if strings.Contains(got, "is now") || !strings.Contains(got, "2 entries are in a level no longer offered (Tumbling Novice)") ||
		!strings.Contains(got, "The timetable has 1 flight for Tumbling Novice") {
		t.Errorf("the notice: %q", got)
	}
}
