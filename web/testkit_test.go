package web

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/html"

	"tariffCalculator/store"
	"tariffCalculator/views"
)

// The shared test kit: a server with a clock and mailer of the test's
// choosing, the usual entry and club, and named readers for the pages the
// day runs on (the venue screen, On the day and My competition), so tests
// check a card or a row rather than a word anywhere on the page.

// testClock is a clock a test sets by hand.
type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

// set moves the clock to a time.
func (c *testClock) set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = t
}

// testServer is the app on a fresh store, with what a test may reach into.
type testServer struct {
	h     http.Handler
	p     *competitionPages
	st    *store.Store
	mail  *fakeMailer // nil unless withMail
	clock *testClock  // nil unless atTime
	dir   string      // the data directory, with its database
}

// serverOption changes a test server before it's used.
type serverOption func(*testServer)

// atTime runs the server (its pages, notifier and store) on a clock set
// to now, which the test can move.
func atTime(now time.Time) serverOption {
	return func(s *testServer) {
		s.clock = &testClock{t: now}
		s.p.now, s.p.notify.now = s.clock.now, s.clock.now
		s.st.SetClock(s.clock.now)
	}
}

// withMail turns email on, to a fake mailer.
func withMail() serverOption {
	return func(s *testServer) {
		s.mail = &fakeMailer{}
		s.p.notify.mail, s.p.notify.base = s.mail, "https://tariff.example"
	}
}

var (
	templateOnce sync.Once
	templateDB   []byte
)

// migratedTemplate is a store's file after every migration, made once: a
// copy opens in milliseconds, where migrating a new file takes tens (and
// well over a second under the race detector).
func migratedTemplate(t *testing.T) []byte {
	t.Helper()
	templateOnce.Do(func() {
		dir, err := os.MkdirTemp("", "web-template")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)
		st, err := store.Open(context.Background(), dir)
		if err != nil {
			t.Fatal(err)
		}
		st.Close()
		if templateDB, err = os.ReadFile(filepath.Join(dir, "tariff.db")); err != nil {
			t.Fatal(err)
		}
	})
	if templateDB == nil {
		t.Fatal("the migrated template failed to build")
	}
	return templateDB
}

// newTestServer is the app with storage in a fresh directory, started from
// a copy of the migrated template.
func newTestServer(t *testing.T, opts ...serverOption) *testServer {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tariff.db"), migratedTemplate(t), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	s := &testServer{p: newCompetitionPages(st), st: st, dir: dir}
	// No cap on emails a second unless a test sets one (TestSendRateCap).
	s.p.notify.send.perSecond = 1e6
	// The tests' competitions are in 2030: no two-year cap unless a test sets one (TestDateTooFarAhead).
	s.p.yearsAhead = 100
	for _, o := range opts {
		o(s)
	}
	t.Cleanup(func() { s.p.notify.send.stop(time.Second) }) // before the store closes
	h := routesWithPages(s.p)
	// Each request waits for what it sent, so a test sees it once the
	// request answers.
	// It checks the cache after (checkingFacts).
	s.h = checkingFacts(t, s.p, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r)
		s.p.notify.send.flush()
	}))
	return s
}

// tellDue tells the changes that are due, and waits until they're sent.
func tellDue(p *competitionPages) {
	p.notify.tell(context.Background())
	p.notify.send.flush()
}

// competitionServerAt is the app on a clock set to now.
func competitionServerAt(t *testing.T, now time.Time) (http.Handler, *testClock) {
	t.Helper()
	s := newTestServer(t, atTime(now))
	return s.h, s.clock
}

// inDublin is a time on the competitions' clock.
func inDublin(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, local)
}

// bucsEntry is the usual BUCS L3 entry form: the first set option and a
// voluntary. A name makes it an individual's (a member's entry has none).
func bucsEntry(name string) url.Values {
	v := url.Values{"level": {"BUCS L3"}, "ex1Option": {"builtin:bucs-l3-option-1"}, "ex2Option": {"builtin:bucs-l3-second"}, "ex2Skills": {voluntary}}
	if name != "" {
		v.Set("gymnast", name)
	}
	return v
}

// testClub is a club entered in a competition, and its members' pages by
// name.
type testClub struct {
	page    string
	members map[string]string
}

// aClub makes a club with this name and enters it in the competition, with
// a member for each name. With entered, each member enters BUCS L3 and the
// club sends them; otherwise they've only joined.
func aClub(t *testing.T, h http.Handler, admin, name string, entered bool, members ...string) testClub {
	t.Helper()
	clubLink := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/club/")
	c := testClub{page: withoutQuery(redirected(t, h, "/clubs", url.Values{"name": {name}})), members: map[string]string{}}
	redirected(t, h, clubLink, url.Values{"clubAdmin": {c.page}})
	join := pathIn(t, do(t, h, http.MethodGet, c.page+"/members", nil).Body.String(), "/clubs/join/")
	for _, m := range members {
		c.members[m] = withoutQuery(redirected(t, h, join, url.Values{"name": {m}}))
		if entered {
			redirected(t, h, formAction(t, memberCompetitionPage(t, h, c.members[m]), c.members[m]+"/competitions/"), bucsEntry(""))
		}
	}
	if entered && len(members) > 0 {
		redirected(t, h, formAction(t, clubEntriesPage(t, h, c.page), c.page+"/competitions/"), url.Values{"which": {"all"}})
	}
	return c
}

// unescape undoes HTML escaping, in text or an attribute.
func unescape(s string) string {
	return html.UnescapeString(s)
}

// Reading pages.

func parsePage(t *testing.T, page string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func attrOf(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasClass(n *html.Node, class string) bool {
	return n.Type == html.ElementNode && strings.Contains(" "+attrOf(n, "class")+" ", " "+class+" ")
}

// byClass are the elements under n with a class, in order.
func byClass(n *html.Node, class string) []*html.Node {
	var out []*html.Node
	for d := range n.Descendants() {
		if hasClass(d, class) {
			out = append(out, d)
		}
	}
	return out
}

// firstByClass is the first element under n with a class, or nil.
func firstByClass(n *html.Node, class string) *html.Node {
	if all := byClass(n, class); len(all) > 0 {
		return all[0]
	}
	return nil
}

// byTag are the elements under n with a tag, in order.
func byTag(n *html.Node, tag string) []*html.Node {
	var out []*html.Node
	for d := range n.Descendants() {
		if d.Type == html.ElementNode && d.Data == tag {
			out = append(out, d)
		}
	}
	return out
}

// textOf is the text in n as it's read out, with its spaces collapsed: what's
// aria-hidden, such as a chip's mark, is left out. "" for nil.
func textOf(n *html.Node) string {
	if n == nil {
		return ""
	}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			switch {
			case c.Type == html.TextNode:
				b.WriteString(c.Data + " ")
			case attrOf(c, "aria-hidden") != "true":
				walk(c)
			}
		}
	}
	walk(n)
	return strings.Join(strings.Fields(b.String()), " ")
}

// The venue screen.

// screenCard is an area on the venue screen: a card, or a strip when it's
// quiet.
type screenCard struct {
	Late      string
	Behind    bool
	Now       string // the flight or break on now, "—" for nothing
	NowTimes  string // e.g. "09:00–10:30"
	Planned   bool   // on by the plan only ("not started yet")
	Gymnasts  []string
	Scratched []string // those struck through
	Up        []string // who's on and next, "name · routine", once the marshal taps
	Next      string   // the next flight, "—" for none
	WarmUp    string   // the next flight's warm-up
	Competing string   // and its competing
	Finished  bool     // finished for the day
	Strip     string   // the strip's text, for a quiet area
}

// screenCards are the venue screen's areas, by name.
func screenCards(t *testing.T, body string) map[string]screenCard {
	t.Helper()
	doc := parsePage(t, body)
	out := map[string]screenCard{}
	for _, card := range byClass(doc, "screen-card") {
		var c screenCard
		name := textOf(firstByClass(card, "screen-area"))
		if late := firstByClass(card, "screen-late"); late != nil {
			c.Late, c.Behind = textOf(late), hasClass(late, "is-behind")
		}
		parts := byClass(card, "screen-part")
		if len(parts) != 2 {
			t.Fatalf("%s's card has %d parts", name, len(parts))
		}
		now, next := parts[0], parts[1]
		c.Now = textOf(firstByClass(now, "screen-flight"))
		if sub := firstByClass(now, "screen-sub"); sub != nil {
			times, planned := strings.CutSuffix(textOf(sub), " · not started yet")
			c.NowTimes, c.Planned = times, planned
		}
		for _, li := range byTag(now, "li") {
			if n := firstByClass(li, "screen-name"); n != nil && !hasAttr(li, "hidden") {
				c.Gymnasts = append(c.Gymnasts, textOf(n))
				if hasClass(li, "comp-scratched") {
					c.Scratched = append(c.Scratched, textOf(n))
				}
			}
		}
		c.Up = screenUpIn(renderNode(now))
		label := textOf(firstByClass(next, "screen-label"))
		c.Finished = label == "Finished for the day"
		if !c.Finished {
			c.Next = textOf(firstByClass(next, "screen-flight"))
			c.WarmUp, _ = strings.CutPrefix(label, "Next · warm-up ")
			c.WarmUp, c.Competing, _ = strings.Cut(c.WarmUp, " · competing ")
			if c.WarmUp == "Next" {
				c.WarmUp = ""
			}
		}
		out[name] = c
	}
	for _, strip := range byClass(doc, "screen-strip") {
		name := textOf(firstByClass(strip, "screen-band"))
		out[name] = screenCard{Strip: strings.TrimSpace(strings.TrimPrefix(textOf(strip), name))}
	}
	return out
}

// renderNode is a node as HTML again.
func renderNode(n *html.Node) string {
	var b strings.Builder
	if err := html.Render(&b, n); err != nil {
		return ""
	}
	return b.String()
}

// On the day.

// undoable counts the check-in rows offering Undo: it's in every row, hidden
// until something is marked.
func undoable(page string) int {
	n := 0
	for _, m := range regexp.MustCompile(`<button class="comp-mark-undo[^>]*>Undo</button>`).FindAllString(page, -1) {
		if !strings.Contains(m, " hidden") {
			n++
		}
	}
	return n
}

// dayArea is an area on the organiser's On the day page.
type dayArea struct {
	Status  string // "" with nothing started, "On time", "Running 15 min late"…
	Since   string // e.g. "measured from BUCS L3 started at 09:20"
	Late    bool   // its chip says it needs attention
	Early   bool
	WhatIf  string // the link to the delay page, "" for none
	Flights []dayFlight
}

// dayFlight is a flight's box on On the day.
type dayFlight struct {
	Key, Name, Planned string // Key is what its forms post
	State              string // its chip: "Not started", "Warming up", "Competing" or "Finished"
	Started, Finished  string // "" for not yet
	WarmUpOver         string // "" for not yet, or skipped
	Who                string
	Buttons            []string          // the start/finish/undo and tap buttons
	UpLabel            string            // "First up…", "On now", or the note that nobody is left
	Up, Routine        string            // who's on and their routine
	Last               bool              // the note to tap Finished
	Checkin            string            // its chips, e.g. "3 of 3 here", "2 of 3 here, 1 scratched"
	Panel              string            // its panel's chips, e.g. "0 of 3 here, 1 missing, 1 seat needs someone"
	Gymnasts           map[string]string // name: "here", "scratched" or ""
	Order              []string          // the gymnasts in running order
}

// signedOffBy says a page shows an entry signed off by the coach named: the
// chip, then "by" and their name in small text, a link where they have a page
// (ui.md, "The same words").
func signedOffBy(t *testing.T, page, coach string) bool {
	t.Helper()
	by := regexp.MustCompile(regexp.QuoteMeta(chip(t, views.Done, "Signed off")) + `\s*<span class="is-size-7">by (<a href="[^"]*">)?` + regexp.QuoteMeta(html.EscapeString(coach)) + `(</a>)?`)
	return by.MatchString(page)
}

// chip is a state chip as pages show it, to look for in one.
func chip(t *testing.T, s views.State, label string) string {
	t.Helper()
	var b strings.Builder
	if err := views.StateChip(s, label).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// panelsShowing counts the flights on the On the day page whose panel
// shows these chips, e.g. "0 of 3 here, 1 missing".
func panelsShowing(t *testing.T, page, chips string) int {
	t.Helper()
	n := 0
	for _, f := range dayFlights(t, page) {
		if f.Panel == chips {
			n++
		}
	}
	return n
}

// chipsOf are the labels of the chips under n, e.g. "2 of 3 here, 1 scratched".
func chipsOf(n *html.Node) string {
	var out []string
	for _, c := range byClass(n, "chip") {
		out = append(out, textOf(c))
	}
	return strings.Join(out, ", ")
}

// dayFlights are every flight on the On the day page, area by area in no
// set order.
func dayFlights(t *testing.T, page string) []dayFlight {
	t.Helper()
	var out []dayFlight
	for _, a := range dayPageAreas(t, page) {
		out = append(out, a.Flights...)
	}
	return out
}

// dayAll is an On the day page as the tests read it: the overview, with each
// area's own page (where its flights are in full) in place of its card. Any
// other page comes back as it is.
func dayAll(t *testing.T, h http.Handler, path string) string {
	t.Helper()
	page := do(t, h, http.MethodGet, path, nil).Body.String()
	if strings.Contains(path, "area=") {
		return page
	}
	// The areas are what's between their block's start and the end of the
	// block before the taps script, which follows it, as the page has them.
	inner := func(page, start string) (from, to int, ok bool) {
		from = strings.Index(page, start)
		end := strings.Index(page, `<script defer src="/static/js/taps.js`)
		if from < 0 || end < 0 {
			return 0, 0, false
		}
		from += len(start)
		to = strings.LastIndex(page[:end], "</div>")
		return from, to, to >= from
	}
	from, to, ok := inner(page, `<div class="columns is-multiline" id="day-areas" data-day-page>`)
	if !ok {
		return page
	}
	var areas strings.Builder
	for _, m := range regexp.MustCompile(`<div class="box comp-day-area comp-day-card" id="[^"]*"><h2 class="title is-5 mb-1"><a href="([^"]+)">`).FindAllStringSubmatch(page, -1) {
		link := unescape(m[1])
		full := do(t, h, http.MethodGet, link, nil).Body.String()
		f, e, ok := inner(full, `<div id="day-areas" data-day-page>`)
		if !ok {
			t.Fatalf("no area page at %s", link)
		}
		areas.WriteString(full[f:e])
	}
	return page[:from] + areas.String() + page[to:]
}

// dayPageAreas are the On the day page's areas, by name.
func dayPageAreas(t *testing.T, page string) map[string]dayArea {
	t.Helper()
	doc := parsePage(t, page)
	out := map[string]dayArea{}
	root := byID(doc, "day-areas")
	if root == nil {
		return out
	}
	for _, block := range byClass(root, "comp-day-area") {
		var a dayArea
		name := textOf(firstByClass(block, "title"))
		if status := firstByClass(block, "comp-area-status"); status != nil {
			chip := firstByClass(status, "chip")
			a.Status, a.Late = textOf(chip), hasClass(chip, "chip-state-attention")
			a.Early = strings.HasSuffix(a.Status, " early")
			if since := firstByClass(chip.Parent, "has-text-grey"); since != nil {
				a.Since = textOf(since)
			}
		}
		for _, link := range byTag(block, "a") {
			if textOf(link) == "What if: see the rest of the day" {
				a.WhatIf = unescape(attrOf(link, "href"))
			}
		}
		for _, box := range byClass(block, "comp-flight") {
			a.Flights = append(a.Flights, dayFlightOf(box))
		}
		out[name] = a
	}
	return out
}

func dayFlightOf(box *html.Node) dayFlight {
	f := dayFlight{Gymnasts: map[string]string{}}
	if up := firstByClass(box, "comp-up"); up != nil && slices.ContainsFunc(up.Attr, func(a html.Attribute) bool { return a.Key == "hidden" }) {
		// Who's up, hidden until the flight starts, isn't on the page.
		up.Parent.RemoveChild(up)
	}
	// The flight an area is on is in full, its name first; the others are
	// closed, their name in the summary.
	ps := byTag(box, "p")
	if summary := firstChildTag(box, "summary"); summary != nil {
		f.Name, f.State = textOf(firstChildTag(summary, "strong")), textOf(firstByClass(summary, "chip"))
		ps = append([]*html.Node{summary}, ps...)
	} else {
		f.Name, f.State = textOf(firstChildTag(ps[0], "strong")), textOf(firstByClass(ps[0], "chip"))
	}
	for _, in := range byTag(box, "input") {
		if attrOf(in, "name") == "flight" {
			f.Key = attrOf(in, "value")
			break
		}
	}
	f.Planned = strings.TrimPrefix(textOf(ps[1]), "Planned: ")
	// "Started <strong>09:02</strong> · warm-up over — · finished — · Organiser"
	label := ""
	for c := ps[2].FirstChild; c != nil; c = c.NextSibling {
		switch {
		case c.Type == html.TextNode && strings.Contains(c.Data, "Started"):
			label = "started"
		case c.Type == html.TextNode && strings.Contains(c.Data, "finished"):
			label = "finished" // after "warm-up over —", when it wasn't tapped
		case c.Type == html.TextNode && strings.Contains(c.Data, "warm-up over"):
			label = "warm-up"
		case c.Type == html.ElementNode && c.Data == "strong" && label == "started":
			f.Started = textOf(c)
		case c.Type == html.ElementNode && c.Data == "strong" && label == "warm-up":
			f.WarmUpOver = textOf(c)
		case c.Type == html.ElementNode && c.Data == "strong" && label == "finished":
			f.Finished = textOf(c)
		case c.Type == html.ElementNode && c.Data == "span":
			f.Who = strings.TrimPrefix(textOf(c), "· ")
		}
	}
	for _, b := range byTag(box, "button") {
		if attrOf(b, "name") == "what" {
			f.Buttons = append(f.Buttons, textOf(b))
		}
	}
	if up := firstByClass(box, "comp-up"); up != nil {
		ups := byTag(up, "p")
		f.UpLabel = textOf(ups[0])
		if len(ups) > 2 {
			// The name is the span after the running number.
			for _, s := range byTag(ups[1], "span") {
				if !hasClass(s, "comp-run-no") && !hasClass(s, "chip") {
					f.Up = textOf(s)
					break
				}
			}
			f.Routine = textOf(byTag(ups[2], "strong")[0])
		}
		f.Last = strings.Contains(textOf(up), "The flight's last routine")
	}
	for _, d := range byClass(box, "comp-checkin") {
		// A closed list's counts are in its summary; an open section's in its heading.
		head := firstChildTag(d, "summary")
		if head == nil {
			head = firstChildTag(d, "h4")
		}
		if strings.HasPrefix(attrOf(d, "data-key"), "panel:") {
			f.Panel = chipsOf(head)
		}
		if attr := attrOf(d, "data-key"); !strings.HasPrefix(attr, "checkin:") {
			continue
		}
		f.Checkin = chipsOf(head)
		for _, row := range byClass(d, "comp-checkin-row") {
			name := firstByClass(row, "comp-checkin-name")
			// Their name: the row's first span or link (to their page) after
			// the running number.
			who := ""
			for c := name.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && (c.Data == "span" || c.Data == "a") && !hasClass(c, "comp-run-no") {
					who = textOf(c)
					break
				}
			}
			state := ""
			if chip := firstByClass(row, "chip"); chip != nil && !hasClass(chip, "chip-state-not-yet") {
				state = strings.ToLower(textOf(chip))
			}
			f.Gymnasts[who] = state
			f.Order = append(f.Order, who)
		}
	}
	return f
}

func byID(n *html.Node, id string) *html.Node {
	for d := range n.Descendants() {
		if d.Type == html.ElementNode && attrOf(d, "id") == id {
			return d
		}
	}
	return nil
}

func firstChildTag(n *html.Node, tag string) *html.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == tag {
			return c
		}
	}
	return nil
}

// My competition.

// myPage is a person's My competition page.
type myPage struct {
	Name     string   // the heading: the person's name on the organiser's page of them
	Roles    []string // on the organiser's page: "Gymnast", "Coach"…
	Coaching []string // on the organiser's page: who they coach, "Mo · BUCS L3"
	Lateness []string // the lines saying an area is running late or early
	Desk     []string // messages from the organisers, newest first
	Events   []myEvent
	Waiting  bool // the timetable isn't published yet
}

// myEvent is one of their events.
type myEvent struct {
	Event, Status string
	Gymnasts      string // e.g. "Sam & Pat"
	Flight        string // e.g. "BUCS L3 · Panel 1 · Saturday", "" before publishing
	WarmUp        string
	Problems      []string
}

func myCompetitionOf(t *testing.T, page string) myPage {
	t.Helper()
	doc := parsePage(t, page)
	var out myPage
	if h1 := byTag(doc, "h1"); len(h1) > 0 {
		out.Name = textOf(h1[0])
	}
	if roles := firstByClass(doc, "comp-roles"); roles != nil {
		for _, chip := range byClass(roles, "chip") {
			out.Roles = append(out.Roles, textOf(chip))
		}
	}
	for _, h2 := range byTag(doc, "h2") {
		if textOf(h2) == "Coaching" {
			for _, li := range byTag(h2.Parent, "li") {
				out.Coaching = append(out.Coaching, textOf(li))
			}
		}
	}
	for _, n := range byClass(doc, "notification") {
		switch {
		case hasClass(n, "is-warning") && strings.Contains(textOf(n), " is running about "):
			out.Lateness = append(out.Lateness, textOf(n))
		case strings.HasPrefix(textOf(n), "The timetable isn't published yet"):
			out.Waiting = true
		}
	}
	if box := firstByClass(doc, "comp-desk-messages"); box != nil {
		for _, m := range byClass(box, "mb-2") {
			if m.Data == "div" {
				out.Desk = append(out.Desk, textOf(byTag(m, "p")[0]))
			}
		}
	}
	for _, box := range byClass(doc, "comp-my-event") {
		ps := byTag(box, "p")
		ev := myEvent{Event: textOf(byTag(ps[0], "strong")[0]), Gymnasts: textOf(ps[1]), Status: textOf(ps[2])}
		if fl := firstByClass(box, "comp-my-flight"); fl != nil {
			fps := byTag(fl, "p")
			ev.Flight = textOf(fps[0])
			ev.WarmUp = textOf(byTag(fps[1], "strong")[0])
		}
		for _, ul := range byTag(box, "ul") {
			for _, li := range byTag(ul, "li") {
				ev.Problems = append(ev.Problems, textOf(li))
			}
		}
		out.Events = append(out.Events, ev)
	}
	return out
}

// tableRows are the cells of each row in the page's table bodies.
func tableRows(t *testing.T, page string) [][]string {
	t.Helper()
	var out [][]string
	for _, body := range byTag(parsePage(t, page), "tbody") {
		for _, tr := range byTag(body, "tr") {
			var row []string
			for _, td := range byTag(tr, "td") {
				row = append(row, textOf(td))
			}
			out = append(out, row)
		}
	}
	return out
}

// historyHas says whether the history has a row by who, saying what.
func historyHas(t *testing.T, h http.Handler, admin, who, what string) bool {
	t.Helper()
	for _, row := range tableRows(t, do(t, h, http.MethodGet, admin+"/history", nil).Body.String()) {
		if len(row) == 3 && row[1] == who && strings.HasPrefix(row[2], what) {
			return true
		}
	}
	return false
}

// Fees.

// feeAccount is a club's or individual's row on the organiser's Fees page.
type feeAccount struct {
	Payer              string // what the Paid form posts
	Entries            string
	Due, Paid, Balance string // Balance is "Paid" once settled
	Payments           []string
	Invoice            string
}

// feeAccounts are the Fees page's rows, by club or individual.
func feeAccounts(t *testing.T, page string) map[string]feeAccount {
	t.Helper()
	out := map[string]feeAccount{}
	for _, body := range byTag(parsePage(t, page), "tbody") {
		for _, tr := range byTag(body, "tr") {
			tds := byTag(tr, "td")
			if len(tds) != 6 {
				continue
			}
			name := strings.TrimSpace(tds[0].FirstChild.Data)
			a := feeAccount{Entries: textOf(tds[1]), Due: textOf(tds[2]), Paid: textOf(tds[3]), Balance: textOf(tds[4])}
			for _, d := range byTag(tds[0], "div") {
				a.Payments = append(a.Payments, strings.TrimSuffix(textOf(d), " remove"))
			}
			for _, in := range byTag(tds[5], "input") {
				if attrOf(in, "name") == "payer" {
					a.Payer = attrOf(in, "value")
				}
			}
			if links := byTag(tds[5], "a"); len(links) > 0 {
				a.Invoice = unescape(attrOf(links[0], "href"))
			}
			out[name] = a
		}
	}
	return out
}

// invoice is an invoice's lines ("what: amount") and its last line, what's
// left to pay ("To pay €5" or "Paid in full €0").
type invoice struct {
	Lines []string
	ToPay string
}

func invoiceOf(t *testing.T, page string) invoice {
	t.Helper()
	var out invoice
	doc := parsePage(t, page)
	for _, body := range byTag(doc, "tbody") {
		for _, tr := range byTag(body, "tr") {
			if tds := byTag(tr, "td"); len(tds) == 2 {
				out.Lines = append(out.Lines, textOf(tds[0])+": "+textOf(tds[1]))
			}
		}
	}
	if foots := byTag(doc, "tfoot"); len(foots) > 0 {
		rows := byTag(foots[0], "tr")
		out.ToPay = textOf(rows[len(rows)-1])
	}
	return out
}

// deskPeople are the people the desk can message one by one, with what
// it says they are ("official", "gymnast"…), by name.
func deskPeople(t *testing.T, page string) map[string]string {
	t.Helper()
	out := map[string]string{}
	box := firstByClass(parsePage(t, page), "comp-desk-people")
	if box == nil {
		return out
	}
	for _, label := range byTag(box, "label") {
		name, detail := "", ""
		for c := label.FirstChild; c != nil; c = c.NextSibling {
			switch {
			case c.Type == html.TextNode && name == "":
				name = strings.TrimSpace(c.Data)
			case c.Type == html.ElementNode && c.Data == "span":
				detail = strings.TrimPrefix(textOf(c), "· ")
			}
		}
		out[name] = detail
	}
	return out
}

// rowOf is the cells of the first table row whose cells start with name,
// failing if there's none.
func rowOf(t *testing.T, page, name string) []string {
	t.Helper()
	for _, row := range tableRows(t, page) {
		if slices.ContainsFunc(row, func(c string) bool { return c == name || strings.HasPrefix(c, name+" ") }) {
			return row
		}
	}
	t.Fatalf("no row for %s", name)
	return nil
}

// tapUp taps a running flight's Next gymnast or Back (what) as the marshal
// would: with the gymnast and routine the day page shows for that flight, so a repeat
// isn't taken for a second tap. It returns where the tap redirected.
func tapUp(t *testing.T, h http.Handler, admin, flight, what string) string {
	t.Helper()
	page := dayAll(t, h, admin+"/day?day=0")
	tap := url.Values{"flight": {flight}, "what": {what}, "day": {"0"}}
	for _, form := range regexp.MustCompile(`(?s)<form[^>]*/day/up"[^>]*>.*?</form>`).FindAllString(page, -1) {
		if strings.Contains(form, `name="flight" value="`+html.EscapeString(flight)+`"`) {
			for _, field := range []string{"entry", "round"} {
				if m := regexp.MustCompile(`name="` + field + `" value="([^"]*)"`).FindStringSubmatch(form); m != nil {
					tap.Set(field, html.UnescapeString(m[1]))
				}
			}
			break
		}
	}
	return redirected(t, h, admin+"/day/up", tap)
}
