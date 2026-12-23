package web

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"tariffCalculator/store"
	"tariffCalculator/views"
)

// A deleted competition (store/deleted.go, ADR 0004's note of 2026-12-22).
// The store finds it by none of its links, only as a DeletedError, which
// two places answer: the gate, for the admin links (deletedGate: one page,
// where the organiser's can put it back or ask for it to be deleted now),
// and failed, for everyone else's (deletedTold). So a page added later is
// closed without having to know.

// deletedRoutes are the only changes a deleted competition takes, from the
// organiser's link alone.
var deletedRoutes = map[string]bool{"POST " + adminPrefix + "/put-back": true, "POST " + adminPrefix + "/ask-delete-now": true}

const (
	// maxWhyDelete is how long a reason for deleting now can be.
	maxWhyDelete = 500
	// maxDeletedEmails is how many emails an hour the maintainer gets about
	// one competition being deleted and asked about: deleting it and putting
	// it back again and again can't fill their inbox.
	maxDeletedEmails = 6
)

func (p *competitionPages) registerDeleted(handle func(string, http.HandlerFunc)) {
	handle("POST /competitions/admin/{token}/put-back", p.putBack)
	handle("POST /competitions/admin/{token}/ask-delete-now", p.askDeleteNow)
}

// deletedDay is a day in the sentences about a deleted competition: "3
// March".
func deletedDay(t time.Time) string { return t.In(local).Format("2 January") }

// DeletedNote marks a deleted competition for the maintainer's find:
// "deleted 3 Mar, goes 17 Mar".
func DeletedNote(deleted, goes time.Time) string {
	return "deleted " + deleted.In(local).Format("2 Jan") + ", goes " + goes.In(local).Format("2 Jan")
}

// deletedText is what everyone but its organiser is told about a deleted
// competition.
func deletedText(c store.Competition) string {
	return c.Name + " was deleted by its organiser on " + deletedDay(c.DeletedAt) + ". If that's a mistake, tell them: they can put it back until " + deletedDay(c.GoneAt()) + "."
}

// deletedGate answers every admin link of a deleted competition, whatever
// address under it is asked for: the venue screen's says it isn't showing,
// and the others open its page, or are refused.
func (p *competitionPages) deletedGate(w http.ResponseWriter, r *http.Request, pattern string, h http.HandlerFunc, c store.Competition, link store.Link) {
	r = r.WithContext(context.WithValue(noFeedback(r).Context(), adminKey{}, adminAt{c: c, link: link}))
	switch {
	case link.Kind == store.LinkScreen && r.Method == http.MethodGet:
		// Not 410: the screen swaps in a page that loaded (screen.js), and
		// goes on asking, so it's back by itself if the competition is.
		render(w, r, views.ScreenGone(p.now().UnixMilli(), p.now().In(local).Format("15:04"), local.String()))
	case link.Kind == store.LinkScreen:
		message(w, r, http.StatusGone, "This competition isn't showing", "Nothing was changed.")
	case deletedRoutes[pattern] && allowed(link.Kind, pattern):
		p.recorded(w, r, pattern, h, c, link)
	case r.Method != http.MethodGet:
		message(w, r, http.StatusGone, c.Name+" is deleted", "Its organiser deleted it on "+deletedDay(c.DeletedAt)+", so nothing was changed. Put back, it's as it was.")
	default:
		p.deletedPage(w, r, c, link)
	}
}

// deletedPage is the one page a deleted competition's admin links open.
func (p *competitionPages) deletedPage(w http.ResponseWriter, r *http.Request, c store.Competition, link store.Link) {
	page := views.DeletedPage{
		Base: adminPath(r.PathValue("token")), Name: c.Name, Notice: r.URL.Query().Get("notice"),
		Organiser: link.Kind == store.LinkOrganiser, Who: link.Name, By: c.DeletedBy,
		At: c.DeletedAt.In(local).Format("Monday 2 January at 15:04"), Until: c.GoneAt().In(local).Format("Monday 2 January 2006"),
		MaxWhy: maxWhyDelete,
	}
	if !c.DeleteAskedAt.IsZero() {
		page.Asked = c.DeleteAskedAt.In(local).Format("Monday 2 January at 15:04")
	}
	w.WriteHeader(http.StatusGone)
	render(w, r, views.Deleted(page))
}

// deletedTold answers any other link's page about a deleted competition: it
// was, and who can put it back. The link isn't forgotten, as one that leads
// nowhere is (views.DeadLink), as it works again if it's put back. A
// calendar gets a calendar saying so, which a phone subscribed to it shows.
func deletedTold(w http.ResponseWriter, r *http.Request, c store.Competition) {
	if strings.HasSuffix(r.URL.Path, ".ics") {
		var events []calendarEvent
		if day, err := c.Day(); err == nil {
			events = append(events, calendarEvent{uid: "deleted-" + c.ID + "@tariff.pardy.ie", summary: "Deleted: " + c.Name, description: deletedText(c), start: day, end: day.AddDate(0, 0, 1), allDay: true})
		}
		writeCalendar(w, c.Name, events, c.DeletedAt)
		return
	}
	text := deletedText(c)
	if r.Method != http.MethodGet {
		text += " Nothing was changed."
	}
	message(w, noFeedback(r), http.StatusGone, c.Name+" was deleted", text)
}

// noFeedback takes the Feedback button off a page: sent from a link of
// a deleted competition, it would be refused with the rest.
func noFeedback(r *http.Request) *http.Request {
	return r.WithContext(views.WithFeedback(r.Context(), nil))
}

// deletedLines are the lines keeping a club's deleted competitions on its
// lists, marked deleted; page is where each opens, nil for nowhere.
func (p *competitionPages) deletedLines(ctx context.Context, clubID string, page func(id string) string) ([]views.DeletedLine, error) {
	comps, err := p.st.ClubDeleted(ctx, clubID)
	if err != nil {
		return nil, err
	}
	var out []views.DeletedLine
	for _, c := range comps {
		href := ""
		if page != nil {
			href = page(c.ID)
		}
		out = append(out, p.deletedLine(c, href))
	}
	return out, nil
}

func (p *competitionPages) deletedLine(c store.Competition, href string) views.DeletedLine {
	return views.DeletedLine{Name: c.Name, Date: summary(c, p.now()).Date, Href: href, Until: deletedDay(c.GoneAt())}
}

// markDeleted closes a competition its organiser deletes, to put back for
// store.DeletedDays, and opens the page saying so.
func (p *competitionPages) markDeleted(w http.ResponseWriter, r *http.Request, c store.Competition) {
	token := r.PathValue("token")
	switch err := p.st.MarkDeleted(r.Context(), c.ID, linkUsed("the organiser's link", token)); {
	case errors.Is(err, store.ErrNotFound): // deleted already, by a second tap
		noteRefused(w)
	case err != nil:
		failed(w, r, err)
		return
	default:
		if c, err := p.st.CompetitionEvenDeleted(r.Context(), c.ID); err == nil {
			p.emailDeleted(deletedCompetitionThing(c, 0), false)
		}
	}
	seeOther(w, r, adminPath(token), "")
}

// putBack puts a deleted competition back as it was.
func (p *competitionPages) putBack(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	if err := p.putBackNow(r.Context(), c.ID); errors.Is(err, store.ErrNotFound) {
		refuse(w, r, adminPath(r.PathValue("token")), "It isn't deleted.")
		return
	} else if err != nil {
		failed(w, r, err)
		return
	}
	seeOther(w, r, adminPath(r.PathValue("token")), c.Name+" is back, as it was.")
}

// putBackNow puts a competition back, and has what was waiting to be sent
// about it sent.
func (p *competitionPages) putBackNow(ctx context.Context, id string) error {
	if err := p.st.PutBack(ctx, id); err != nil {
		return err
	}
	p.notify.send.kick()
	return nil
}

// askDeleteNow asks the maintainer to delete a deleted competition now
// (why, required): it deletes nothing.
func (p *competitionPages) askDeleteNow(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	p.askNow(w, r, adminPath(r.PathValue("token")), c.Deleted(), func(why string) error { return p.st.AskDeleteNow(r.Context(), c.ID, why) }, func() {
		if c, err := p.st.CompetitionEvenDeleted(r.Context(), c.ID); err == nil {
			p.emailDeleted(deletedCompetitionThing(c, 0), true)
		}
	})
}

// askNow takes the reason a deleted competition or club should be deleted
// now, keeps it with ask, and tells the maintainer with tell; back is its
// page.
func (p *competitionPages) askNow(w http.ResponseWriter, r *http.Request, back string, deleted bool, ask func(why string) error, tell func()) {
	why := strings.TrimSpace(r.FormValue("why"))
	switch {
	case !deleted:
		refuse(w, r, back, "It isn't deleted.")
		return
	case why == "" || len([]rune(why)) > maxWhyDelete:
		refuse(w, r, back, fmt.Sprintf("Say why it should be deleted now, in up to %d characters. Nothing was asked.", maxWhyDelete))
		return
	}
	switch err := ask(why); {
	case errors.Is(err, store.ErrNotFound):
		refuse(w, r, back, "It's been asked already.")
		return
	case err != nil:
		failed(w, r, err)
		return
	}
	tell()
	seeOther(w, r, back, "Asked. Nothing is deleted until whoever runs the app has checked.")
}

// putBackLine is what the organiser's dashboard, or the club admin's page,
// says after it's put back (at), until they replace the admin link or as long
// as it would have been kept: "" for nothing to say.
func putBackLine(at, now time.Time) string {
	if at.IsZero() || !now.Before(at.AddDate(0, 0, store.DeletedDays)) {
		return ""
	}
	return deletedDay(at)
}

// --- The maintainer's ---

// deletedThing is a deleted competition or club, as the maintainer hears of
// it: its path on their page, what it is (kind, and about: its day and
// entries, or its members), which link deleted it, when it goes for good, and
// when and why it was asked to be deleted now.
type deletedThing struct {
	id, kind, path, name, about, day, by, why string
	at, goes, askedAt                         time.Time
}

func deletedCompetitionThing(c store.Competition, entries int) deletedThing {
	day := madeDay(c.Date)
	return deletedThing{id: c.ID, kind: "competition", path: "/deleted/" + c.ID, name: c.Name, about: "On " + day + " · " + views.Count(entries, "entry", "entries"), day: day,
		by: c.DeletedBy, at: c.DeletedAt, goes: c.GoneAt(), askedAt: c.DeleteAskedAt, why: c.DeleteAskedWhy}
}

// who is whom the maintainer checks with, and whose link it was.
func (d deletedThing) who() (checkWith, link string) {
	if d.kind == "club" {
		return "the club", "The club admin's link"
	}
	return "the organiser", "The organiser's link"
}

// checkFirst is what the maintainer is told beside a request to delete now.
func (d deletedThing) checkFirst() string {
	with, _ := d.who()
	return "Check with " + with + " first, using contact details you already have: whoever deleted it wrote this."
}

// emailDeleted emails FEEDBACK_EMAIL that a competition or club was deleted,
// or asked to be deleted now, as emailMade does.
func (p *competitionPages) emailDeleted(d deletedThing, asked bool) {
	subject, body := deletedEmail(d, asked, p.site(), p.siteName())
	p.emailMaintainer(d.id, "Emailing that a "+d.kind+" was deleted", subject, body)
}

// emailMaintainer emails FEEDBACK_EMAIL, with no more than maxDeletedEmails
// an hour for one key: a competition or club, and what happened to it, so
// replacing a link over and over can't use up the email that it was deleted.
// about is what the log calls it.
func (p *competitionPages) emailMaintainer(key, about, subject, body string) {
	if p.feedbackTo == "" || p.notify == nil || p.notify.mail == nil || !p.deletedLimiter.allow(key, p.now()) {
		return
	}
	if err := p.notify.send.add(context.Background(), store.Round{}, []delivery{{about: about, who: "The maintainer",
		email: &email{to: p.feedbackTo, subject: subject, body: body}}}); err != nil {
		log.Printf("%s: %v", about, err)
	}
}

// siteName is the site's address in an email, without its scheme.
func (p *competitionPages) siteName() string {
	if p.notify == nil {
		return ""
	}
	return strings.TrimPrefix(strings.TrimPrefix(p.notify.base, "https://"), "http://")
}

// deletedEmail is that email. Never a link: they're secret; nor the reason
// for deleting it now, which can hold anything.
func deletedEmail(d deletedThing, asked bool, site, address string) (subject, body string) {
	name := oneLine(d.name)
	kind := strings.ToUpper(d.kind[:1]) + d.kind[1:]
	_, link := d.who()
	var b strings.Builder
	subject = kind + " deleted: " + name
	if asked {
		subject = "Asked to delete now: " + name
		b.WriteString(link + " was used to ask for a deleted " + d.kind + " " + site + " to be deleted now.\n\n")
	} else {
		b.WriteString("Someone deleted a " + d.kind + " " + site + ".\n\n")
	}
	b.WriteString(kind + ": " + name + "\n")
	if d.day != "" {
		b.WriteString("Its day: " + d.day + "\n")
	}
	b.WriteString("Deleted: " + d.at.In(local).Format("Mon 2 January 2006, 15:04") + ", with " + d.by + "\n")
	b.WriteString("Deleted for good: " + d.goes.In(local).Format("Mon 2 January 2006") + ", unless it's put back\n")
	b.WriteString("Site: " + address + "\n")
	if asked {
		b.WriteString("\nWhy is on your feedback page, under Deleted competitions and clubs, where you can delete it now or put it back. " + d.checkFirst() + "\n")
	} else {
		b.WriteString("\nIt's listed on your feedback page, under Deleted competitions and clubs, where you can put it back.\n")
	}
	return subject, b.String()
}

// deletedItems are the deleted competitions, then clubs, as the maintainer's
// page lists them; those asked to be deleted now first.
func (p *competitionPages) deletedItems(ctx context.Context) ([]views.DeletedItem, error) {
	comps, err := p.st.DeletedCompetitions(ctx)
	if err != nil {
		return nil, err
	}
	clubs, err := p.st.DeletedClubs(ctx)
	if err != nil {
		return nil, err
	}
	var all []deletedThing
	for _, c := range comps {
		all = append(all, deletedCompetitionThing(c.Competition, c.Entries))
	}
	for _, c := range clubs {
		all = append(all, deletedClubThing(c.Club, c.Members))
	}
	var asked, rest []views.DeletedItem
	for _, d := range all {
		item := views.DeletedItem{Path: d.path, Name: d.name, About: d.about,
			At: d.at.In(local).Format("Mon 2 Jan, 15:04"), By: d.by, Goes: d.goes.In(local).Format("Mon 2 Jan")}
		if d.askedAt.IsZero() {
			rest = append(rest, item)
			continue
		}
		item.Asked, item.Why, item.Check = d.askedAt.In(local).Format("Mon 2 Jan, 15:04"), d.why, d.checkFirst()
		asked = append(asked, item)
	}
	return append(asked, rest...), nil
}

// notDeletedNow says a competition or club (what: "competitions") a
// maintainer's route names isn't deleted, or has gone.
func notDeletedNow(w http.ResponseWriter, r *http.Request, what string) {
	message(w, r, http.StatusConflict, "Not deleted, or gone already", "It isn't among the deleted "+what+" now: it was put back, or deleted for good. Nothing was changed.")
}

// deletedOf is the deleted competition a maintainer's route names.
func (p *competitionPages) deletedOf(w http.ResponseWriter, r *http.Request) (store.Competition, bool) {
	c, err := p.st.CompetitionEvenDeleted(r.Context(), r.PathValue("id"))
	if err == nil && c.Deleted() {
		return c, true
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		failed(w, r, err)
		return c, false
	}
	notDeletedNow(w, r, "competitions")
	return c, false
}

// maintainerPutsBack puts a deleted competition back.
func (p *competitionPages) maintainerPutsBack(w http.ResponseWriter, r *http.Request) {
	c, ok := p.deletedOf(w, r)
	if !ok {
		return
	}
	if err := p.putBackNow(r.Context(), c.ID); err != nil {
		failed(w, r, err)
		return
	}
	if err := p.st.Record(r.Context(), c.ID, "Maintainer", describePutBack); err != nil {
		log.Printf("Recording that a competition was put back: %v", err)
	}
	seeOther(w, r, maintainerPath(r.PathValue("token")), c.Name+" is back, as it was.")
}

// maintainerDeletesNow deletes a deleted competition for good, asking
// first: only one whose organiser asked for it.
func (p *competitionPages) maintainerDeletesNow(w http.ResponseWriter, r *http.Request) {
	c, ok := p.deletedOf(w, r)
	if !ok {
		return
	}
	p.maintainerDeletes(w, r, deletedCompetitionThing(c, 0), "Its organiser", "It goes for good, with every entry: nobody can put it back. ",
		func() error { return p.st.DeleteAsked(r.Context(), c.ID) })
}

// maintainerDeletes deletes a deleted competition or club for good (del), if
// its admin (who) asked for that, asking the maintainer first, with what goes.
func (p *competitionPages) maintainerDeletes(w http.ResponseWriter, r *http.Request, d deletedThing, who, what string, del func() error) {
	if d.askedAt.IsZero() {
		message(w, r, http.StatusConflict, "Nobody has asked for that", who+" hasn't asked for "+d.name+" to be deleted now, so it's kept until "+deletedDay(d.goes)+". Nothing was changed.")
		return
	}
	if !asked(r) {
		p.renderMaintainer(w, r, inPlace(r, views.Ask{
			Remove: true,
			Title:  "Delete " + d.name + " now?",
			Text:   what + d.checkFirst(),
			Button: "Delete it now", Back: maintainerPath(r.PathValue("token")),
		}))
		return
	}
	if err := del(); errors.Is(err, store.ErrNotFound) {
		message(w, r, http.StatusConflict, "Nothing was deleted", d.name+" was put back, or deleted already.")
		return
	} else if err != nil {
		failed(w, r, err)
		return
	}
	log.Printf("Deleted %s %s for good, as asked", d.kind, d.id)
	seeOther(w, r, maintainerPath(r.PathValue("token")), d.name+" is deleted for good.")
}

// What the history says of deleting, whoever did it.
const (
	describeDeleted  = "Deleted the competition"
	describePutBack  = "Put the competition back"
	describeAskedNow = "Asked for it to be deleted now"
)

// goneOf is the deleted competition an error is about.
func goneOf(err error) (store.Competition, bool) {
	var gone *store.DeletedError
	if errors.As(err, &gone) {
		return gone.Competition, true
	}
	return store.Competition{}, false
}
