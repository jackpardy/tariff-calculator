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
	render(w, r, views.DeletedCompetition(page))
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

// deletedBy says which link deleted a competition: never whose page it was
// opened from, only that it was from one.
func deletedBy(token string) string {
	if store.IsVia(token) {
		return "the organiser's link on someone's own page"
	}
	return "the organiser's link"
}

// markDeleted closes a competition its organiser deletes, to put back for
// store.DeletedDays, and opens the page saying so.
func (p *competitionPages) markDeleted(w http.ResponseWriter, r *http.Request, c store.Competition) {
	token := r.PathValue("token")
	switch err := p.st.MarkDeleted(r.Context(), c.ID, deletedBy(token)); {
	case errors.Is(err, store.ErrNotFound): // deleted already, by a second tap
		noteRefused(w)
	case err != nil:
		failed(w, r, err)
		return
	default:
		if c, err := p.st.CompetitionEvenDeleted(r.Context(), c.ID); err == nil {
			p.emailDeleted(c, false)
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
	back := adminPath(r.PathValue("token"))
	why := strings.TrimSpace(r.FormValue("why"))
	switch {
	case !c.Deleted():
		refuse(w, r, back, "It isn't deleted.")
		return
	case why == "" || len([]rune(why)) > maxWhyDelete:
		refuse(w, r, back, fmt.Sprintf("Say why it should be deleted now, in up to %d characters. Nothing was asked.", maxWhyDelete))
		return
	}
	switch err := p.st.AskDeleteNow(r.Context(), c.ID, why); {
	case errors.Is(err, store.ErrNotFound):
		refuse(w, r, back, "It's been asked already.")
		return
	case err != nil:
		failed(w, r, err)
		return
	}
	if c, err := p.st.CompetitionEvenDeleted(r.Context(), c.ID); err == nil {
		p.emailDeleted(c, true)
	}
	seeOther(w, r, back, "Asked. Nothing is deleted until whoever runs the app has checked.")
}

// putBackLine is what the organiser's dashboard says after the competition
// is put back, until they replace the admin link or as long as it would
// have been kept: "" for nothing to say.
func putBackLine(c store.Competition, now time.Time) string {
	if c.PutBackAt.IsZero() || !now.Before(c.PutBackAt.AddDate(0, 0, store.DeletedDays)) {
		return ""
	}
	return deletedDay(c.PutBackAt)
}

// --- The maintainer's ---

// emailDeleted emails FEEDBACK_EMAIL that a competition was deleted, or
// that its organiser asks for it to be deleted now, as emailMade does.
func (p *competitionPages) emailDeleted(c store.Competition, asked bool) {
	if p.feedbackTo == "" || p.notify == nil || p.notify.mail == nil || !p.deletedLimiter.allow(c.ID, p.now()) {
		return
	}
	subject, body := deletedEmail(c, asked, p.site(), p.notify.base)
	if err := p.notify.send.add(context.Background(), store.Round{}, []delivery{{about: "Emailing that a competition was deleted", who: "The maintainer",
		email: &email{to: p.feedbackTo, subject: subject, body: body}}}); err != nil {
		log.Printf("Emailing that a competition was deleted: %v", err)
	}
}

// deletedEmail is that email. Never a link: they're secret; nor the reason
// for deleting it now, which can hold anything.
func deletedEmail(c store.Competition, asked bool, site, base string) (subject, body string) {
	name := strings.Join(strings.Fields(c.Name), " ")
	var b strings.Builder
	subject = "Competition deleted: " + name
	if asked {
		subject = "Asked to delete now: " + name
		b.WriteString("The organiser's link was used to ask for a deleted competition " + site + " to be deleted now.\n\n")
	} else {
		b.WriteString("Someone deleted a competition " + site + ".\n\n")
	}
	b.WriteString("Competition: " + name + "\n")
	b.WriteString("Its day: " + madeDay(c.Date) + "\n")
	b.WriteString("Deleted: " + c.DeletedAt.In(local).Format("Mon 2 January 2006, 15:04") + ", with " + c.DeletedBy + "\n")
	b.WriteString("Deleted for good: " + c.GoneAt().In(local).Format("Mon 2 January 2006") + ", unless it's put back\n")
	b.WriteString("Site: " + strings.TrimPrefix(strings.TrimPrefix(base, "https://"), "http://") + "\n")
	if asked {
		b.WriteString("\nWhy is on your feedback page, under Deleted competitions, where you can delete it now or put it back. " + checkFirst + "\n")
	} else {
		b.WriteString("\nIt's listed on your feedback page, under Deleted competitions, where you can put it back.\n")
	}
	return subject, b.String()
}

// checkFirst is what the maintainer is told beside a request to delete now.
const checkFirst = "Check with the organiser first, using contact details you already have: whoever deleted it wrote this."

// deletedItems are the deleted competitions, as the maintainer's page lists
// them.
func (p *competitionPages) deletedItems(ctx context.Context) ([]views.DeletedItem, error) {
	all, err := p.st.DeletedCompetitions(ctx)
	if err != nil {
		return nil, err
	}
	var out []views.DeletedItem
	for _, c := range all {
		item := views.DeletedItem{ID: c.ID, Name: c.Name, Day: madeDay(c.Date), Entries: views.Count(c.Entries, "entry", "entries"),
			At: c.DeletedAt.In(local).Format("Mon 2 Jan, 15:04"), By: c.DeletedBy, Goes: c.GoneAt().In(local).Format("Mon 2 Jan")}
		if !c.DeleteAskedAt.IsZero() {
			item.Asked, item.Why, item.Check = c.DeleteAskedAt.In(local).Format("Mon 2 Jan, 15:04"), c.DeleteAskedWhy, checkFirst
		}
		out = append(out, item)
	}
	return out, nil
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
	message(w, r, http.StatusConflict, "Not deleted, or gone already", "It isn't among the deleted competitions now: it was put back, or deleted for good. Nothing was changed.")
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
	if c.DeleteAskedAt.IsZero() {
		message(w, r, http.StatusConflict, "Nobody has asked for that", "Its organiser hasn't asked for "+c.Name+" to be deleted now, so it's kept until "+deletedDay(c.GoneAt())+". Nothing was changed.")
		return
	}
	if !asked(r) {
		p.renderMaintainer(w, r, inPlace(r, views.Ask{
			Remove: true,
			Title:  "Delete " + c.Name + " now?",
			Text:   "It goes for good, with every entry: nobody can put it back. " + checkFirst,
			Button: "Delete it now", Back: maintainerPath(r.PathValue("token")),
		}))
		return
	}
	if err := p.st.DeleteAsked(r.Context(), c.ID); errors.Is(err, store.ErrNotFound) {
		message(w, r, http.StatusConflict, "Nothing was deleted", c.Name+" was put back, or deleted already.")
		return
	} else if err != nil {
		failed(w, r, err)
		return
	}
	log.Printf("Deleted competition %s for good, as asked", c.ID)
	seeOther(w, r, maintainerPath(r.PathValue("token")), c.Name+" is deleted for good.")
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
