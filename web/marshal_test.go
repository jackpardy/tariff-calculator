package web

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"tariffCalculator/store"
)

// marshalMay are the admin routes the marshals' link can use: written out
// here, not read from allowed, so a route let in by mistake shows.
var marshalMay = map[string]bool{
	"GET " + adminPrefix + "/day":            true,
	"POST " + adminPrefix + "/day/flight":    true,
	"POST " + adminPrefix + "/day/checkin":   true,
	"POST " + adminPrefix + "/day/clear":     true,
	"POST " + adminPrefix + "/day/officials": true,
	"POST " + adminPrefix + "/day/up":        true,
	"POST " + adminPrefix + "/day/times":     true,
	"POST " + adminPrefix + "/feedback":      true,
}

// The marshals' link can use On the day, what marking it needs and feedback
// about the app, and no other admin route: every other page goes to On the
// day, and every other change is refused and changes nothing. The same when
// it's on someone's own page (ADR 0010).
func TestMarshalLinkOnEveryRoute(t *testing.T) {
	s := newTestServer(t, atTime(dayBefore))
	h := s.h
	admin := created(t, h, newCompetition())
	club := aClub(t, h, admin, "UCD", true, "Ann", "Bea")
	redirected(t, h, admin+"/timetable/plan", url.Values{})
	redirected(t, h, admin+"/timetable/publish", url.Values{"action": {"publish"}})
	marshal := madeLink(t, h, admin, "", "marshal")
	s.clock.set(onTheDay(8, 0))
	c, err := s.st.CompetitionByAdmin(t.Context(), strings.TrimPrefix(admin, adminPath("")))
	if err != nil {
		t.Fatal(err)
	}
	links, err := s.st.Links(t.Context(), c.ID)
	if err != nil || len(links) != 1 || links[0].Name != "Marshals" || links[0].Kind != store.LinkMarshal {
		t.Fatalf("named Marshals when nothing is typed: %+v %v", links, err)
	}
	member := club.members["Ann"]
	redirected(t, h, member+"/links", url.Values{"link": {"https://x" + marshal}})
	tokens := map[string]string{
		"the link":          strings.TrimPrefix(marshal, adminPath("")),
		"on their own page": store.Via(strings.TrimPrefix(member, "/clubs/member/"), links[0].ID),
	}
	entry := checkinEntry(t, dayAll(t, h, admin+"/day?day=0"), "Ann")

	before := competitionRows(t, s)
	refused, open := 0, 0
	for how, token := range tokens {
		for _, pattern := range s.p.patterns {
			if !strings.Contains(pattern, " "+adminPrefix) {
				continue
			}
			method, path := filledIn(pattern, map[string]string{"token": token, "id": entry})
			var form url.Values
			if method == http.MethodPost {
				form = anyForm(url.Values{"entry": {entry}})
			}
			if marshalMay[pattern] {
				open++
				if method == http.MethodGet {
					if rec := do(t, h, method, path, form); rec.Code != http.StatusOK {
						t.Errorf("%s, %s: %d", how, pattern, rec.Code)
					}
				} else if !allowed(store.LinkMarshal, pattern) {
					t.Errorf("%s: should be let in", pattern)
				}
				continue
			}
			refused++
			rec := do(t, h, method, path, form)
			switch {
			case method == http.MethodGet && (rec.Code != http.StatusFound || rec.Header().Get("Location") != adminPath(token)+"/day"):
				t.Errorf("%s, %s: %d to %q, want On the day", how, pattern, rec.Code, rec.Header().Get("Location"))
			case method != http.MethodGet && (rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "This link can")):
				t.Errorf("%s, %s: %d", how, pattern, rec.Code)
			}
		}
	}
	if refused < 150 || open != 2*len(marshalMay) {
		t.Errorf("tried %d routes refused and %d let in", refused, open)
	}
	sameCompetitionRows(t, "the routes a marshal hasn't", before, competitionRows(t, s))
}

// Every link and form on the day's pages, as a marshal sees them, goes
// somewhere the marshals' link may, so no name, tab or button leads to a
// refusal; and the day can be run from them.
func TestMarshalDayPages(t *testing.T) {
	s := newTestServer(t, atTime(dayBefore))
	h := s.h
	admin, _, _, _ := scratchSetupOn(t, h, twoFlights)
	marshal := madeLink(t, h, admin, "Marshals", "marshal")
	s.clock.set(onTheDay(12, 0))

	// The day is run with it: each mark is made, and in the history as theirs.
	post := func(path string, form url.Values) {
		t.Helper()
		form.Set("day", "0")
		if to := redirected(t, h, marshal+path, form); !strings.HasPrefix(to, marshal+"/day") || strings.Contains(to, "notice=") {
			t.Errorf("%s %v: %s", path, form, to)
		}
	}
	page := dayAll(t, h, marshal+"/day?day=0")
	flight := dayFlights(t, page)[0].Name
	dara, key := panelSeat(t, page, flight, "Mary")
	post("/day/officials", url.Values{"person": {dara}, "flight": {key}, "status": {"here"}})
	post("/day/checkin", url.Values{"entry": {checkinEntry(t, page, "Dara")}, "status": {"scratched"}})
	post("/day/checkin", url.Values{"entry": {checkinEntry(t, page, "Finn")}, "status": {"scratched"}})
	post("/day/flight", url.Values{"flight": {key}, "what": {"start"}})
	post("/day/flight", url.Values{"flight": {key}, "what": {"warm-up"}})
	post("/day/flight", url.Values{"flight": {key}, "what": {"finish"}})
	post("/day/flight", url.Values{"flight": {key}, "what": {"undo-finish"}})
	post("/day/times", url.Values{"flight": {key}, "started": {"09:05"}, "warmUpOver": {"09:15"}, "finished": {""}})

	// What the organiser's page offers that a marshal's mustn't.
	theirs := dayAll(t, h, admin+"/day?day=0")
	for _, want := range []string{">What if they leave</a>", "/people/", ">Notify</summary>", "comp-menu"} {
		if !strings.Contains(theirs, want) {
			t.Fatalf("the organiser's page has %q", want)
		}
	}

	overview := do(t, h, http.MethodGet, marshal+"/day", nil).Body.String()
	pages := map[string]bool{marshal + "/day": true}
	followed, forms := 0, 0
	for todo := []string{marshal + "/day"}; len(todo) > 0; todo = todo[1:] {
		rec := do(t, h, http.MethodGet, todo[0], nil)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: %d", todo[0], rec.Code)
			continue
		}
		page := rec.Body.String()
		for _, never := range []string{"What if", "/people/", "Notify", "comp-menu", "Desk messages", "Venue screen", "Flag a concern", "/timetable"} {
			if strings.Contains(page, never) {
				t.Errorf("%s: a marshal's page says %q", todo[0], never)
			}
		}
		for _, m := range regexp.MustCompile(`href="(/competitions/admin/[^"]*)"`).FindAllStringSubmatch(page, -1) {
			link, _, _ := strings.Cut(unescape(m[1]), "#")
			if !strings.HasPrefix(link, marshal+"/day") {
				t.Errorf("%s: leads to %s", todo[0], link)
				continue
			}
			followed++
			if !pages[link] {
				pages[link] = true
				todo = append(todo, link)
			}
		}
		for _, m := range regexp.MustCompile(`<form[^>]* action="([^"]*)"`).FindAllStringSubmatch(page, -1) {
			path, ok := strings.CutPrefix(unescape(m[1]), strings.TrimSuffix(marshal, "/"))
			if !ok || !marshalMay["POST "+adminPrefix+path] {
				t.Errorf("%s: posts to %s", todo[0], m[1])
			}
			forms++
		}
	}
	if len(pages) < 3 || followed < 3 || forms < 8 {
		t.Errorf("walked %d pages, %d links, %d forms: %s", len(pages), followed, forms, overview)
	}

	history := do(t, h, http.MethodGet, admin+"/history", nil).Body.String()
	for _, want := range []string{"Made a link for Marshals (marshals)", `<td data-label="Who">Marshals</td><td data-label="What">Scratched: Dara`, `<td data-label="Who">Marshals</td><td data-label="What">Checked in official: Mary`} {
		if !strings.Contains(history, want) {
			t.Errorf("the history has %q: %s", want, history)
		}
	}
}

// Before there's a timetable to run, a marshal is told so, not to publish it.
func TestMarshalBeforePublishing(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, newCompetition())
	marshal := madeLink(t, h, admin, "Marshals", "marshal")
	rec := do(t, h, http.MethodGet, marshal+"/day", nil)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Not published yet") || strings.Contains(rec.Body.String(), "Publish it") {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
	if rec := do(t, h, http.MethodGet, marshal, nil); rec.Code != http.StatusFound || rec.Header().Get("Location") != marshal+"/day" {
		t.Errorf("the link as given opens On the day: %d %s", rec.Code, rec.Header().Get("Location"))
	}
}
