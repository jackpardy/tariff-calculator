package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"tariffCalculator/competitions"
	"tariffCalculator/store"
	"tariffCalculator/views"
)

// More admin links, each able to do less; the change history; and concerns
// flagged for the organiser (ADR 0009).

const adminPrefix = "/competitions/admin/{token}"

// adminKey is the context key of the competition and admin link a request came by.
type adminKey struct{}

type adminAt struct {
	c    store.Competition
	link store.Link
}

// linkOf is the admin link a request came by (the organiser's, outside the
// gate).
func linkOf(r *http.Request) store.Link {
	if at, ok := r.Context().Value(adminKey{}).(adminAt); ok {
		return at.link
	}
	return store.Link{Name: "Organiser", Kind: store.LinkOrganiser}
}

// allowed says whether a kind of admin link can use a route, by its
// pattern, e.g. "POST /competitions/admin/{token}/entries/{id}/check".
func allowed(kind, pattern string) bool {
	method, path, _ := strings.Cut(pattern, " ")
	path = strings.TrimPrefix(path, adminPrefix)
	get, post := method == http.MethodGet, method == http.MethodPost
	switch kind {
	case store.LinkOrganiser:
		return true
	case store.LinkEverything:
		return !post || !(path == "/links" || path == "/links/{id}/remove" || path == "/ties/remove" || path == "/replace-link" || path == lockedOutRoute || path == "/delete" || path == "/put-back" || path == "/ask-delete-now")
	case store.LinkScreen:
		return get && path == "/screen" // nothing else, not even flagging a concern
	case store.LinkMarshal:
		// On the day and what marking it needs, and feedback about the app:
		// not telling anyone anything, nor flagging a concern.
		return get && path == "/day" || post && (path == "/day/flight" || path == "/day/checkin" || path == "/day/clear" || path == "/day/officials" || path == "/day/up" || path == "/day/times" || path == "/feedback")
	}
	if post && (path == "/concerns" || path == "/feedback") {
		return true // anyone can flag a concern, or send feedback about the app
	}
	// The history isn't among them: it says what was paid, which these
	// links can't see (only the organiser's and everything links).
	viewing := get && (path == "" || path == "/entries/{id}" || path == "/cards" || path == "/entries.csv" || path == "/people" || path == "/people/{key}")
	switch kind {
	case store.LinkCards:
		return viewing || post && (path == "/entries/{id}/check" || path == "/entries/{id}/video")
	case store.LinkChair:
		return viewing || get && (path == "/timetable/print" || path == "/timetable/timeline.csv" || path == "/day" || path == "/screen" || path == "/desk") || post && (path == "/day/flight" || path == "/day/checkin" || path == "/day/clear" || path == "/day/officials" || path == "/day/notify" || path == "/day/up" || path == "/day/times" || path == "/desk" || path == "/desk/screen" || path == "/desk/screen/{id}/remove")
	case store.LinkTimetable:
		return viewing || get && (strings.HasPrefix(path, "/timetable") || path == "/officials" || path == "/officials/{id}/judging/{q}" || path == "/day" || path == "/screen" || path == "/desk") || post && (path == "/day/flight" || path == "/day/checkin" || path == "/day/clear" || path == "/day/officials" || path == "/day/notify" || path == "/day/up" || path == "/day/times" || path == "/desk" || path == "/desk/screen" || path == "/desk/screen/{id}/remove") ||
			post && (strings.HasPrefix(path, "/timetable/") || strings.HasPrefix(path, "/officials/") || path == "/notify-now")
	}
	return false
}

// can says whether the request's link can use a route of the admin pages,
// e.g. can(r, "POST", "/remove").
func can(r *http.Request, method, path string) bool {
	return allowed(linkOf(r).Kind, method+" "+adminPrefix+path)
}

// access is what a page's controls may offer, for the request's link.
func access(r *http.Request) views.Access {
	l := linkOf(r)
	return views.Access{
		Who: l.Name, Organiser: l.Kind == store.LinkOrganiser,
		Entries:   can(r, "GET", ""),
		Settings:  can(r, "POST", "/deadline"),
		Remove:    can(r, "POST", "/remove"),
		Check:     can(r, "POST", "/entries/{id}/check"),
		Timetable: can(r, "GET", "/timetable"),
		Sheets:    can(r, "GET", "/timetable/print"),
		Officials: can(r, "GET", "/officials"),
		Coaches:   can(r, "GET", "/coaches"),
		NotifyNow: can(r, "POST", "/notify-now"),
		Resolve:   can(r, "POST", "/concerns/{id}/resolve"),
		Day:       can(r, "GET", "/day"),
		Desk:      can(r, "GET", "/desk"),
		Screen:    can(r, "GET", "/screen"),
		People:    can(r, "GET", "/people"),
	}
}

// statusRecorder notes a response's status, and whether the handler only
// asked first (askFirst) or turned the change down (noteRefused): nothing
// changed, so nothing to record.
type statusRecorder struct {
	http.ResponseWriter
	status  int
	asked   bool
	refused bool
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// onlyPage is the one page the links of a kind are for, where any other
// address under them leads.
var onlyPage = map[string]string{store.LinkScreen: "/screen", store.LinkMarshal: "/day"}

// gate lets a request through to an admin route only by a link that can use
// it, and records each change it makes in the competition's history. A
// deleted competition's links go no further than deletedGate, and a replaced
// admin link than replacedLink.
func (p *competitionPages) gate(pattern string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, link, err := p.st.AdminLink(r.Context(), r.PathValue("token"))
		if gone, ok := goneOf(err); ok {
			p.deletedGate(w, r, pattern, h, gone, link)
			return
		}
		if err != nil {
			if !p.replacedLink(w, r, pattern, err) {
				failed(w, r, err)
			}
			return
		}
		if !allowed(link.Kind, pattern) {
			// A venue screen's link only shows the screen, and a marshals'
			// only On the day: opened as given (or at any page), it goes there.
			if page := onlyPage[link.Kind]; page != "" && r.Method == http.MethodGet {
				http.Redirect(w, r, adminPath(r.PathValue("token"))+page, http.StatusFound)
				return
			}
			message(w, r, http.StatusForbidden, "Not with this link", "This link can't do that. Ask the organiser.")
			return
		}
		// A kept set-up's link opens only its page, to copy or delete it.
		if c.SetupKept() && !keptRoutes[pattern] {
			if r.Method == http.MethodGet {
				http.Redirect(w, r, adminPath(r.PathValue("token")), http.StatusFound)
			} else {
				message(w, r, http.StatusConflict, "Only its set-up is kept", "The entries and everything about the people in this competition were deleted. Its set-up can be copied or deleted.")
			}
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), adminKey{}, adminAt{c: c, link: link}))
		if c.Rehearsal() {
			r = r.WithContext(views.WithRehearsal(r.Context(), rehearsalLine(c)))
		}
		feedbackAbout(r, c)
		if r.Method != http.MethodPost {
			h(w, r)
			return
		}
		if p.startPageKeeps(w, r, pattern, c.ID) {
			return
		}
		p.recorded(w, r, pattern, h, c, link)
	}
}

// recorded runs an admin route's change, and records it in the competition's
// history.
func (p *competitionPages) recorded(w http.ResponseWriter, r *http.Request, pattern string, h http.HandlerFunc, c store.Competition, link store.Link) {
	recordPost(w, r, h,
		func() string { return p.describe(r, c, pattern) },
		[]string{"nothing+was+changed", "n%27t+changed"},
		func(ctx context.Context, what string) { p.st.Record(ctx, c.ID, link.Name, what) },
	)
}

// recordPost runs a POST handler under a statusRecorder and appends a history
// entry via record when the handler succeeded without asking for confirmation
// or refusing the change.
func recordPost(w http.ResponseWriter, r *http.Request, h http.HandlerFunc, describe func() string, refusedPhrases []string, record func(context.Context, string)) {
	r.ParseForm() // for describing it after, whatever the handler reads
	what := describe()
	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	h(rec, r)
	// A handler that turns a change down says so (noteRefused). The
	// words of a notice are a last resort, for a refusal not marked.
	to := strings.ToLower(rec.Header().Get("Location"))
	refused := rec.refused || slices.ContainsFunc(refusedPhrases, func(s string) bool { return strings.Contains(to, s) })
	if rec.status < 400 && !refused && !rec.asked && what != "" {
		record(context.WithoutCancel(r.Context()), what)
	}
}

// describe says what a change does, for the history; "" for one not worth
// recording.
func (p *competitionPages) describe(r *http.Request, c store.Competition, pattern string) string {
	path := strings.TrimPrefix(strings.TrimPrefix(pattern, "POST "), adminPrefix)
	f := r.Form.Get
	entry := func() string {
		id := r.PathValue("id")
		e, err := p.st.CompetitionEntry(r.Context(), c.ID, id)
		if err != nil {
			return ""
		}
		return ": " + e.Entry.Gymnasts() + " · " + e.Entry.Event()
	}
	switch path {
	case "/entries/{id}/check":
		what := "Marked a card checked"
		if f("checked") != "1" {
			what = "Marked a card not checked"
		}
		if note := strings.TrimSpace(f("note")); note != "" {
			return what + entry() + ` (note: "` + note + `")`
		}
		return what + entry()
	case "/entries/{id}/video":
		return "Reviewed the videos" + entry()
	case "/entries/{id}/restore":
		return "Put an entry back in" + entry()
	case "/remove":
		ids := r.Form["entry"]
		what := "Removed " + views.Count(len(ids), "entry", "entries")
		if f("action") == "hold" {
			what = fmt.Sprintf("Put %s on hold", views.Count(len(ids), "entry", "entries"))
		}
		// Who, for a few.
		if len(ids) <= 3 {
			var names []string
			for _, id := range ids {
				if e, err := p.st.CompetitionEntry(r.Context(), c.ID, id); err == nil {
					names = append(names, e.Entry.Gymnasts()+" · "+e.Entry.Event())
				}
			}
			if len(names) > 0 {
				what += ": " + strings.Join(names, "; ")
			}
		}
		return what
	case "/later-deadlines":
		return "Changed when changes and sign-offs close"
	case "/deadline":
		if f("close") == "1" {
			return "Closed entries"
		}
		return "Changed when entries close"
	case "/live":
		switch f("opens") {
		case "now":
			return "Went live"
		case "at":
			return "Set when it goes live"
		}
		return "Made it private"
	case "/links":
		return "Made a link for " + linkName(f("name"), f("kind")) + " (" + linkKinds[f("kind")] + ")"
	case "/links/{id}/remove":
		return "Removed a link"
	case "/replace-link":
		return "Replaced the admin link"
	case "/delete":
		if c.Rehearsal() || c.SetupKept() {
			return "" // its history goes too
		}
		return describeDeleted
	case "/put-back":
		return describePutBack
	case lockedOutRoute:
		return "" // for a replaced link; this one works
	case "/ask-delete-now":
		return describeAskedNow
	case "/copy":
		if f("as") == "rehearsal" {
			return "Made a rehearsal copy"
		}
		return "Copied this competition's set-up to " + strings.Join(strings.Fields(f("name")), " ")
	case "/keep-longer":
		return "Kept the rehearsal copy 30 days longer"
	case "/concerns":
		if id := f("entry"); id != "" {
			if e, err := p.st.CompetitionEntry(r.Context(), c.ID, id); err == nil {
				return "Flagged a concern: " + e.Entry.Gymnasts() + " · " + e.Entry.Event()
			}
		}
		return "Flagged a concern"
	case "/concerns/{id}/resolve":
		if strings.TrimSpace(f("reply")) != "" {
			return "Replied to a message and resolved it"
		}
		return "Resolved a concern"
	case "/concerns/{id}/received":
		return "Said a message was received"
	case "/concerns/{id}/reply":
		return "Replied to a message"
	case "/feedback":
		return "Sent feedback about the app"
	case "/late/settings":
		return "Changed the late requests allowed"
	case "/late/{id}/accept", "/late/{id}/reject", "/late/{id}/reply":
		what := map[string]string{"/late/{id}/accept": "Accepted", "/late/{id}/reject": "Turned down", "/late/{id}/reply": "Replied to"}[path]
		req, err := p.st.LateRequest(r.Context(), c.ID, r.PathValue("id"))
		if err != nil {
			return what + " a late request"
		}
		kind := "a late change"
		if req.Kind == competitions.LateNew {
			kind = "a late entry"
		}
		return what + " " + kind + ": " + req.Entry.Gymnasts() + " · " + req.Entry.Event()
	case "/limits":
		return "Changed the limits"
	case "/entries/{id}/partner-dealt-with":
		return "Marked a pair's new-partner flag as dealt with" + entry()
	case "/entries/{id}/let-in":
		if f("on") == "0" {
			return "Put an entry back on the waiting list" + entry()
		}
		return "Let an entry in from the waiting list" + entry()
	case "/fees/settings":
		return "Changed the fees"
	case "/fees/payments":
		who := "someone"
		if a, ok, err := p.accountOf(r.Context(), c, f("payer")); err == nil && ok {
			who = a.name
		}
		amount := f("amount")
		if cents, err := competitions.ParsePayment(amount); err == nil {
			amount = c.Fees.Money(cents)
		}
		if f("refund") == "1" {
			return "Recorded a refund of " + amount + " to " + who
		}
		return "Recorded a payment of " + amount + " from " + who
	case "/fees/payments/{id}/remove":
		return "Removed a payment"
	case "/notify-now":
		return "Sent the changes waiting (Notify now)"
	case "/timetable/plan":
		return "Planned the timetable"
	case "/timetable/publish":
		switch f("action") {
		case "unpublish":
			return "Unpublished the timetable"
		case "discard":
			return "Discarded the draft timetable's changes"
		}
		return "Published the timetable"
	case "/timetable/flight":
		return "Changed a flight"
	case "/timetable/times":
		switch {
		case f("plan") == "1":
			return "Changed a flight's times and planned the timetable again"
		case f("action") == "averages":
			return "Put a flight's times back on the averages"
		}
		return "Changed a flight's times"
	case "/timetable/setup/timings":
		if f("plan") == "1" {
			return "Changed the timetable's timings and planned it again"
		}
		return "Changed the timetable's timings and rest"
	case "/timetable/entry":
		return "Moved a gymnast"
	case "/timetable/officials":
		return "Changed the officials' seats"
	case "/timetable/delay":
		return "Kept a delay in the draft timetable"
	case "/timetable/leave":
		return "Kept an official leaving in the draft timetable"
	case "/timetable/simulate", "/timetable/simulate/delete":
		return "" // simulations change nothing
	case "/day/flight":
		return p.describeFlightMark(r, c)
	case "/day/checkin":
		return p.describeCheckin(r, c)
	case "/day/clear":
		return p.describeClear(r, c)
	case "/day/officials":
		return p.describeOfficial(r, c)
	case "/day/notify":
		return p.describeNotify(r, c)
	case "/day/up":
		return "" // a tap for every routine would bury the rest
	case "/day/times":
		return p.describeCorrection(r, c)
	case "/desk":
		return p.describeDesk(r, c)
	case "/desk/screen":
		return describeNotice(r)
	case "/desk/screen/{id}/remove":
		return "Took an announcement off the venue screen"
	}
	switch {
	case strings.HasPrefix(path, "/timetable/setup/"):
		if part, ok := setupWords[strings.TrimPrefix(path, "/timetable/setup/")]; ok {
			return "Changed the timetable's " + part
		}
		return "Changed the timetable's setup"
	case strings.HasPrefix(path, "/officials"):
		return "Changed the officials"
	case strings.HasSuffix(path, "/signoff-again"):
		name := "a coach"
		if sent, err := p.st.CompetitionCoaches(r.Context(), c.ID); err == nil {
			if i := slices.IndexFunc(sent, func(s store.SentCoach) bool { return s.CoachID == r.PathValue("coach") }); i >= 0 {
				name = sent[i].Name
			}
		}
		return "Asked for the entries " + name + " signed off to be signed off again"
	case path == "/events/carry":
		return "" // carryLevels writes its own lines, with how many
	case strings.HasPrefix(path, "/coaches/") || strings.HasPrefix(path, "/entry-coaches/"):
		if what, ok := coachDecisions[f("action")]; ok {
			return what
		}
		return "Decided about a coach"
	}
	if what, ok := settingWords[path]; ok {
		return what
	}
	return "Changed the settings"
}

// settingWords say, for the history, what a settings form changes.
var settingWords = map[string]string{
	"/approve-coaches": "Changed whether coaches need approving",
	"/clubs-send":      "Changed whether club members can send their own entries",
	"/events":          "Changed the synchro, tumbling and DMT levels",
	"/individuals":     "Changed whether gymnasts can enter on their own",
	"/levels":          "Changed the trampoline levels",
	"/levels/move":     "Changed the order of the levels",
	"/messages":        "Changed whether people can send you messages",
	"/no-wait":         "Changed the wait before telling people of changes",
	"/signoff":         "Changed coaches' sign-off",
	"/split":           "Changed whether men and women are ranked separately",
	"/ties/remove":     "Stopped someone's own link opening the admin pages",
	"/video":           "Changed the video proof asked for",
}

// setupWords name the parts of the timetable's setup, for the history.
var setupWords = map[string]string{
	"areas": "days and areas", "days": "days and areas", "timings": "timings and rest",
	"blocks": "blocked time", "rules": "rules",
}

// coachDecisions say, for the history, what was decided about a coach.
var coachDecisions = map[string]string{
	"approve": "Approved a coach", "refuse": "Didn't approve a coach", "withdraw": "Withdrew a coach's approval",
}

// linkKinds name the kinds of extra link.
var linkKinds = map[string]string{
	store.LinkEverything: "everything but links and deleting",
	store.LinkCards:      "checking cards",
	store.LinkTimetable:  "timetable and officials",
	store.LinkChair:      "chairs of judges",
	store.LinkScreen:     "venue screen",
	store.LinkMarshal:    "marshals",
}

// linkName is what a new link is called: as typed, or for the marshals', which
// needs no other name, theirs if nothing was.
func linkName(typed, kind string) string {
	if name := strings.TrimSpace(typed); name != "" || kind != store.LinkMarshal {
		return name
	}
	return views.MarshalsLink
}

func (p *competitionPages) registerAccess(handle func(string, http.HandlerFunc)) {
	handle("POST /competitions/admin/{token}/links", p.addLink)
	handle("POST /competitions/admin/{token}/links/{id}/remove", p.removeLink)
	handle("POST /competitions/admin/{token}/ties/remove", p.removeTie)
	handle("GET /competitions/admin/{token}/history", p.history)
	handle("POST /competitions/admin/{token}/concerns", p.flagConcern)
	handle("POST /competitions/admin/{token}/concerns/{id}/resolve", p.resolveConcern)
}

// addLink makes an extra admin link (name, kind) and shows it, once.
func (p *competitionPages) addLink(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	name := linkName(r.FormValue("name"), r.FormValue("kind"))
	if name == "" || len([]rune(name)) > 60 || linkKinds[r.FormValue("kind")] == "" {
		noteRefused(w)
		backToSettings(w, r, "Give the link a name (who it's for) and say what it can do.")
		return
	}
	// A name names one link, so a reload of the page showing a new link
	// doesn't make another.
	links, err := p.st.Links(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	if slices.ContainsFunc(links, func(l store.Link) bool { return strings.EqualFold(l.Name, name) }) {
		noteRefused(w)
		backToSettings(w, r, fmt.Sprintf("There's already a link called %s; nothing was changed. Give this one another name, or remove that one first.", name))
		return
	}
	l, token, err := p.st.AddLink(r.Context(), c.ID, name, r.FormValue("kind"))
	if err != nil {
		if err == store.ErrLimit {
			noteRefused(w)
			backToSettings(w, r, fmt.Sprintf("A competition can have %d links: remove one first.", store.MaxLinks))
			return
		}
		failed(w, r, err)
		return
	}
	render(w, r, views.NewLink(views.NewLinkPage{
		Competition: summary(c, p.now()), Menu: p.menuFor(r, c, menuSettings),
		Name: l.Name, Kind: linkKinds[l.Kind], Link: origin(r) + adminPath(token),
	}))
}

// removeLink stops an extra link working.
func (p *competitionPages) removeLink(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	links, err := p.st.Links(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	i := slices.IndexFunc(links, func(l store.Link) bool { return l.ID == r.PathValue("id") })
	if i < 0 {
		noteRefused(w)
		backToSettings(w, r, "That link was removed already.")
		return
	}
	if p.askSettings(w, r, c, views.Ask{
		Remove: true, // takes something away: red
		Title:  "Remove the link for " + links[i].Name + "?",
		Text:   "It stops working at once, for everyone who has it. To let them in again, make a new link and send it to them.",
		Button: "Remove the link", Back: settingsPath(r.PathValue("token")) + "#links",
	}) {
		return
	}
	if err := p.st.RemoveLink(r.Context(), c.ID, r.PathValue("id")); err != nil {
		failed(w, r, err)
		return
	}
	backToSettings(w, r, "The link has stopped working.")
}

// removeTie stops someone's own link opening the competition's admin pages
// through the admin link or a helper's (ADR 0010).
func (p *competitionPages) removeTie(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	notice := "Removed: their own link no longer opens these pages."
	if err := p.st.RemoveCompetitionTie(r.Context(), c.ID, r.FormValue("id")); errors.Is(err, store.ErrNotFound) {
		noteRefused(w)
		notice = "That was removed already."
	} else if err != nil {
		failed(w, r, err)
		return
	}
	backToSettings(w, r, notice)
}

// backToDashboard goes back to the dashboard, saying what happened.
func backToDashboard(w http.ResponseWriter, r *http.Request, notice string) {
	seeOther(w, r, adminPath(r.PathValue("token")), notice)
}

// history shows the latest changes, and who made them.
func (p *competitionPages) history(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	changes, err := p.st.History(r.Context(), c.ID, 500)
	if err != nil {
		failed(w, r, err)
		return
	}
	page := views.HistoryPage{Competition: summary(c, p.now()), Menu: p.menuFor(r, c, menuHistory)}
	for _, ch := range changes {
		page.Changes = append(page.Changes, views.HistoryChange{At: ch.At.In(local).Format("Mon 2 Jan, 15:04"), Who: ch.Who, What: ch.What})
	}
	render(w, r, views.History(page))
}

// flagConcern records a concern (text, and entry for one about an entry).
func (p *competitionPages) flagConcern(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	text := limitNote(strings.TrimSpace(r.FormValue("text")))
	// Back to where it says so: by the form on an entry's page, or the
	// concerns on the dashboard.
	back := adminPath(r.PathValue("token")) + "#concerns"
	entryID := r.FormValue("entry")
	if entryID != "" {
		if _, err := p.st.CompetitionEntry(r.Context(), c.ID, entryID); err != nil {
			failed(w, r, err)
			return
		}
		back = adminPath(r.PathValue("token")) + "/entries/" + entryID + "#entry-notice"
	}
	if text == "" {
		refuse(w, r, back, "Say what the concern is; nothing was changed.")
		return
	}
	if _, err := p.st.FlagConcern(r.Context(), c.ID, entryID, linkOf(r).Name, text); err != nil {
		failed(w, r, err)
		return
	}
	seeOther(w, r, back, "Flagged for the organiser.")
}

// resolveConcern marks a concern dealt with: note, optional, is the
// organiser's own; reply, optional, goes to a message's sender first.
func (p *competitionPages) resolveConcern(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	reply := limitMessage(r.FormValue("reply"))
	if reply != "" {
		if k, err := p.st.Concern(r.Context(), c.ID, r.PathValue("id")); err != nil || !k.Open() {
			refuse(w, r, concernsBack(r), "That was resolved already; nothing was changed.")
			return
		}
		if _, ok := p.reply(w, r, c, reply); !ok {
			return
		}
	}
	err := p.st.ResolveConcern(r.Context(), c.ID, r.PathValue("id"), linkOf(r).Name, limitNote(strings.TrimSpace(r.FormValue("note"))))
	switch {
	case errors.Is(err, store.ErrNotFound):
		// Resolved already (from another page or link), or not there: say so,
		// so the history doesn't record it again.
		refuse(w, r, concernsBack(r), "That was resolved already; nothing was changed.")
		return
	case err != nil:
		failed(w, r, err)
		return
	}
	notice := "Marked resolved."
	if k, err := p.st.Concern(r.Context(), c.ID, r.PathValue("id")); err == nil && k.Message() {
		notice += " " + p.notify.tellSender(r.Context(), c, k, senderResolved, reply)
	}
	seeOther(w, r, concernsBack(r), notice)
}

// concernViews are a competition's concerns and messages, for the
// dashboard, with the entries they're about. Messages are left out for a
// link that may not resolve concerns.
func (p *competitionPages) concernViews(ctx context.Context, r *http.Request, c store.Competition, base string) ([]views.ConcernView, int, error) {
	concerns, err := p.st.Concerns(ctx, c.ID)
	if err != nil {
		return nil, 0, err
	}
	var out []views.ConcernView
	open := 0
	var labels map[string]string
	// Messages to the organiser share the table with helpers' flags but
	// are private: only a link that may resolve concerns sees them.
	messages := can(r, "POST", "/concerns/{id}/resolve")
	for _, k := range concerns {
		if k.Message() && !messages {
			continue
		}
		v := views.ConcernView{ID: k.ID, Who: senderName(store.Sender{Role: k.Role, Name: k.Who, Club: k.Club}), Text: k.Text, At: k.At.In(local).Format("Mon 2 Jan, 15:04"), Open: k.Open(),
			ResolvedBy: k.ResolvedBy, Resolution: k.Resolution, Message: k.Message(), Waiting: k.Waiting()}
		if k.Open() {
			open++
		}
		if !k.AckAt.IsZero() {
			v.Received = k.AckBy + ", " + k.AckAt.In(local).Format("Mon 2 Jan, 15:04")
		}
		for _, ev := range k.Events {
			v.About = append(v.About, views.AboutLink{Label: "all of " + k.Club + "'s " + ev})
		}
		ids := k.Entries
		if k.EntryID != "" {
			ids = append([]string{k.EntryID}, ids...)
		}
		if len(ids) > 0 && labels == nil {
			labels = map[string]string{}
			if entries, err := p.entriesOf(ctx, c.ID); err == nil {
				for _, e := range entries {
					labels[e.ID] = entryLabel(e)
				}
			}
		}
		v.Entries = ids
		for _, id := range ids {
			if l, ok := labels[id]; ok {
				v.About = append(v.About, views.AboutLink{Label: l, Link: base + "/entries/" + id})
			}
		}
		for _, post := range k.Thread {
			tp := views.ThreadPost{Who: post.Who, Text: post.Text, At: post.At.In(local).Format("Mon 2 Jan, 15:04"), Organiser: !post.BySender}
			switch {
			case post.BySender && k.Role == store.RoleClub:
				// Any of the club's links adds to it (ADR 0015): who of the club.
				tp.Who = senderName(store.Sender{Role: k.Role, Name: post.Who, Club: k.Club})
			case post.BySender:
				tp.Who = "" // the sender: "They added"
			}
			v.Thread = append(v.Thread, tp)
		}
		out = append(out, v)
	}
	return out, open, nil
}

// linkViews are the extra links, for the organiser.
func linkViews(links []store.Link) []views.LinkView {
	var out []views.LinkView
	for _, l := range links {
		out = append(out, views.LinkView{ID: l.ID, Name: l.Name, Kind: linkKinds[l.Kind], Made: l.CreatedAt.In(local).Format("2 January")})
	}
	return out
}
