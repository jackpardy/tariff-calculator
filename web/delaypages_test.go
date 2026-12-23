package web

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestDelayPage(t *testing.T) {
	h := competitionServer(t)
	form := newCompetition()
	form.Set("tumbling", "Novice")
	admin := created(t, h, form)
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	redirected(t, h, enter, bucsEntry("Eve"))
	redirected(t, h, enter, url.Values{"gymnast": {"Dara"}, "discipline": {"tumbling"}, "level": {"Novice"}})
	tt := admin + "/timetable"
	if loc := do(t, h, http.MethodGet, tt+"/delay", nil).Header().Get("Location"); !strings.Contains(loc, "Plan+the+timetable+first") {
		t.Errorf("nothing to delay before planning: %q", loc)
	}
	page := do(t, h, http.MethodGet, redirected(t, h, tt+"/plan", url.Values{}), nil).Body.String()
	if !strings.Contains(page, tt+"/delay") {
		t.Error("the timetable links to the delay page")
	}
	text := func(path string) string {
		page := do(t, h, http.MethodGet, path, nil).Body.String()
		return html.UnescapeString(strings.Join(strings.Fields(regexp.MustCompile(`<[^>]+>`).ReplaceAllString(page, " ")), " "))
	}
	got := text(tt + "/delay")
	if !strings.Contains(got, "What if there's a delay?") || strings.Contains(got, "Flights that change") {
		t.Error("the form, and no result until asked")
	}

	// Panel 1 held up from 09:05 for 20 minutes: BUCS L3, under way, runs late.
	got = text(tt + "/delay?day=0&from=09:05&minutes=20&area=Panel+1")
	for _, want := range []string{"Day 1 09:15 → 09:35", "Everything still fits", "Flights that change (1)", "BUCS L3 Panel 1 09:00–09:15 Panel 1 09:00–09:35 under way: finishes 20 min late"} {
		if !strings.Contains(got, want) {
			t.Errorf("the delay shows %q: %s", want, got)
		}
	}
	// Eased: no time between flights and quicker turns, compared with the
	// delay alone.
	got = text(tt + "/delay?day=0&from=09:05&minutes=20&area=Panel+1&between=0&quicker=50&breaks=shorten&shorten=10")
	for _, want := range []string{"Easing it: breaks on the held-up areas can be up to 10 min shorter, 0 min changeovers, competing 50% quicker.", "Without that: Day 1's flights end 09:35"} {
		if !strings.Contains(got, want) {
			t.Errorf("the eased delay shows %q: %s", want, got)
		}
	}
	if got := text(tt + "/delay?day=0&from=09:05&minutes=20&quicker=fast"); !strings.Contains(got, "Quicker turns should be a whole number") {
		t.Errorf("a bad easing is refused: %s", got)
	}

	// The timetable itself is unchanged.
	if !strings.Contains(text(tt), "Warm-up 09:00 · competing 09:10 · finishes about 09:15") {
		t.Error("the timetable isn't changed")
	}
	for bad, want := range map[string]string{
		"day=0&from=8:00&minutes=20":              "should start between 09:00 and 18:00",
		"day=0&from=soon&minutes=20":              "Give the day",
		"day=0&from=10:00&minutes=0":              "from 1 to 600 minutes",
		"day=0&from=10:00&minutes=5&area=Panel+9": "Panel 9 isn't in use",
	} {
		if got := text(tt + "/delay?" + bad); strings.Contains(got, "Flights that change") || !strings.Contains(got, want) {
			t.Errorf("%s should be refused with %q: %s", bad, want, got)
		}
	}
}

// A delay that has a flight finish after midnight shows the times as the next
// day's, and can't be kept, from the page or a form left open.
func TestDelayPastMidnightIsNotKept(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, newCompetition())
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	redirected(t, h, enter, bucsEntry("Eve"))
	tt := admin + "/timetable"
	redirected(t, h, tt+"/setup/days", url.Values{"day-0-name": {"Saturday"}, "day-0-start": {"16:00"}, "day-0-end": {"23:00"}})
	redirected(t, h, tt+"/plan", url.Values{})
	draft := func() string { return do(t, h, http.MethodGet, tt, nil).Body.String() }
	version := func() string {
		return regexp.MustCompile(`name="version" value="([^"]+)"`).FindStringSubmatch(draft())[1]
	}
	if !strings.Contains(draft(), "16:00") {
		t.Fatalf("BUCS L3 starts at 16:00: %s", draft())
	}

	late := tt + "/delay?day=0&from=16:00&minutes=600"
	page := regexp.MustCompile(`<[^>]+>|\s+`).ReplaceAllString(do(t, h, http.MethodGet, late, nil).Body.String(), " ")
	page = strings.Join(strings.Fields(page), " ")
	for _, want := range []string{"Saturday 16:15 → 02:15 the next day", "Panel 1 02:00–02:15 the next day",
		"A flight would finish after midnight, so this can't be kept. Ease the delay, or first move some flights to another day."} {
		if !said(page, want) {
			t.Errorf("the page says %q: %s", want, page)
		}
	}
	if strings.Contains(page, "26:") || strings.Contains(page, "Keep this in the draft timetable Attendees") {
		t.Errorf("no times past 24:00, and nothing to keep: %s", page)
	}
	if notice := noticeOf(t, redirected(t, h, late, url.Values{"version": {version()}})); !strings.HasPrefix(notice, "Nothing was changed: A flight would finish after midnight") {
		t.Errorf("kept from a form left open: %q", notice)
	}
	if !strings.Contains(draft(), "16:00") {
		t.Error("the draft is as it was")
	}
	// Two hours can be kept.
	if notice := noticeOf(t, redirected(t, h, tt+"/delay?day=0&from=16:00&minutes=120", url.Values{"version": {version()}})); notice != "The delay's timetable is now the draft." {
		t.Errorf("a shorter one is kept: %q", notice)
	}
	if !strings.Contains(draft(), "18:00") {
		t.Error("BUCS L3 starts at 18:00 in the draft")
	}
}
