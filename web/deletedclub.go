package web

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"

	"tariffCalculator/store"
	"tariffCalculator/views"
)

// A deleted club (store/clubdeleted.go, ADR 0004's note of 2026-12-23), as
// deletedpages.go does a competition: the store finds it by none of its
// links, only as a DeletedClubError, which the club gate answers for the
// club's own links (deletedClubGate: one page, where the club admin's can put
// it back or ask for it to be deleted now), and failed for its members',
// coaches' and join links (deletedClubText). What it sent stays in each
// competition until it goes for good (deleteClubForGood).

// deletedClubRoutes are the only changes a deleted club takes, from the club
// admin's link alone.
var deletedClubRoutes = map[string]bool{"POST " + clubPrefix + "/put-back": true, "POST " + clubPrefix + "/ask-delete-now": true}

func (p *competitionPages) registerDeletedClub(handle func(string, http.HandlerFunc)) {
	handle("POST /clubs/admin/{token}/put-back", p.putClubBack)
	handle("POST /clubs/admin/{token}/ask-delete-now", p.askDeleteClubNow)
}

// goneClubOf is the deleted club an error is about.
func goneClubOf(err error) (store.Club, bool) {
	var gone *store.DeletedClubError
	if errors.As(err, &gone) {
		return gone.Club, true
	}
	return store.Club{}, false
}

// deletedClubText is what everyone but its club admin is told about a
// deleted club.
func deletedClubText(c store.Club) string {
	return c.Name + " was deleted by its club admin on " + deletedDay(c.DeletedAt) + ". If that's a mistake, tell them: they can put it back until " + deletedDay(c.GoneAt()) + "."
}

// deletedClubTold answers a member's, coach's or join link's page of a
// deleted club. The link isn't forgotten, as it works again if the club is
// put back.
func deletedClubTold(w http.ResponseWriter, r *http.Request, c store.Club) {
	text := deletedClubText(c)
	if r.Method != http.MethodGet {
		text += " Nothing was changed."
	}
	message(w, noFeedback(r), http.StatusGone, c.Name+" was deleted", text)
}

// deletedClubGate answers every club link of a deleted club, whatever
// address under it is asked for.
func (p *competitionPages) deletedClubGate(w http.ResponseWriter, r *http.Request, pattern string, h http.HandlerFunc, c store.Club, link store.ClubLink) {
	r = r.WithContext(context.WithValue(noFeedback(r).Context(), clubKey{}, clubAt{club: c, link: link}))
	switch {
	case deletedClubRoutes[pattern] && link.Admin():
		p.recordedClub(w, r, pattern, h, c, link)
	case r.Method != http.MethodGet:
		message(w, r, http.StatusGone, c.Name+" is deleted", "Its club admin deleted it on "+deletedDay(c.DeletedAt)+", so nothing was changed. Put back, it's as it was.")
	default:
		page := views.DeletedPage{
			Club: true, Base: clubPath(r.PathValue("token")), Name: c.Name, Notice: r.URL.Query().Get("notice"),
			Organiser: link.Admin(), Who: link.Who(), By: c.DeletedBy,
			At: c.DeletedAt.In(local).Format("Monday 2 January at 15:04"), Until: c.GoneAt().In(local).Format("Monday 2 January 2006"),
			MaxWhy: maxWhyDelete,
		}
		if !c.DeleteAskedAt.IsZero() {
			page.Asked = c.DeleteAskedAt.In(local).Format("Monday 2 January at 15:04")
		}
		w.WriteHeader(http.StatusGone)
		render(w, r, views.Deleted(page))
	}
}

// deleteClub closes a club its club admin deletes, to put back for
// store.DeletedDays, and opens the page saying so.
func (p *competitionPages) deleteClub(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	token := r.PathValue("token")
	if !deleteTyped(r) {
		refuse(w, r, clubSettingsPath(token), "Type delete in the box to delete the club; nothing was deleted.")
		return
	}
	switch err := p.st.MarkClubDeleted(r.Context(), club.ID, linkUsed("the club admin's link", token)); {
	case errors.Is(err, store.ErrNotFound): // deleted already, by a second tap
		noteRefused(w)
	case err != nil:
		failed(w, r, err)
		return
	default:
		if c, err := p.st.ClubByID(r.Context(), club.ID); err == nil {
			p.emailDeleted(deletedClubThing(c, 0), false)
			p.tellCompetitions(r.Context(), c, clubSaid(c), "Deleted the club: what it sent stays in until "+deletedDay(c.GoneAt())+", then is marked removed by the club, unless the club is put back")
		}
	}
	seeOther(w, r, clubPath(token), "")
}

// clubSaid is a club's admin in a competition's history: "UCD (Club admin)".
func clubSaid(c store.Club) string { return c.Name + " (" + store.ClubAdmin.Who() + ")" }

// tellCompetitions records what became of a club in the history of each
// competition that has something it sent.
func (p *competitionPages) tellCompetitions(ctx context.Context, c store.Club, who, what string) {
	ids, err := p.st.ClubSentTo(ctx, c.ID)
	if err != nil {
		log.Printf("Telling %s's competitions: %v", c.ID, err)
		return
	}
	for _, id := range ids {
		if err := p.st.Record(ctx, id, who, what); err != nil {
			log.Printf("Telling %s's competitions: %v", c.ID, err)
		}
	}
}

// putClubBack puts a deleted club back as it was.
func (p *competitionPages) putClubBack(w http.ResponseWriter, r *http.Request) {
	c, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	back := clubPath(r.PathValue("token"))
	if err := p.st.PutClubBack(r.Context(), c.ID); errors.Is(err, store.ErrNotFound) {
		refuse(w, r, back, "It isn't deleted.")
		return
	} else if err != nil {
		failed(w, r, err)
		return
	}
	p.tellCompetitions(r.Context(), c, clubSaid(c), describeClubPutBack)
	seeOther(w, r, back, c.Name+" is back, as it was.")
}

// askDeleteClubNow asks the maintainer to delete a deleted club now (why,
// required): it deletes nothing.
func (p *competitionPages) askDeleteClubNow(w http.ResponseWriter, r *http.Request) {
	c, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	p.askNow(w, r, clubPath(r.PathValue("token")), c.Deleted(), func(why string) error { return p.st.AskDeleteClubNow(r.Context(), c.ID, why) }, func() {
		if c, err := p.st.ClubByID(r.Context(), c.ID); err == nil {
			p.emailDeleted(deletedClubThing(c, 0), true)
		}
	})
}

// deletedClubLines are the organiser's lines about clubs deleted while they
// have entries in the competition.
func deletedClubLines(clubs []store.Club, entries []store.Entry) []string {
	var out []string
	for _, c := range clubs {
		if c.Deleted() && slices.ContainsFunc(entries, func(e store.Entry) bool { return e.ClubID == c.ID && !e.Withdrawn }) {
			out = append(out, fmt.Sprintf("%s, by its club admin on %s. It can be put back until %s, then its entries are marked removed by the club.", c.Name, deletedDay(c.DeletedAt), deletedDay(c.GoneAt())))
		}
	}
	return out
}

// deleteClubForGood deletes a deleted club for good: what it sent is marked
// removed, so every competition it entered has places free. A competition
// that's over has nobody to tell.
func (p *competitionPages) deleteClubForGood(ctx context.Context, clubID string) error {
	var came []func(context.Context)
	if comps, err := p.st.ClubCompetitions(ctx, clubID); err == nil {
		for _, c := range comps {
			if !daysOver(c, p.now()) {
				came = append(came, p.notify.moving(ctx, c, cameFree))
			}
		}
	}
	if err := p.st.DeleteClub(ctx, clubID); err != nil {
		return err
	}
	for _, done := range came {
		done(ctx)
	}
	return nil
}

// deleteClubsDue deletes for good the deleted clubs that can no longer be put
// back, and returns how many. One that can't be is tried again next time.
func (p *competitionPages) deleteClubsDue(ctx context.Context) (n int, err error) {
	clubs, err := p.st.DeletedClubs(ctx)
	if err != nil {
		return 0, err
	}
	for _, c := range clubs {
		if p.now().Before(c.GoneAt()) {
			continue
		}
		if e := p.deleteClubForGood(ctx, c.ID); e != nil && !errors.Is(e, store.ErrNotFound) {
			err = errors.Join(err, e)
			continue
		}
		n++
	}
	return n, err
}

// --- The maintainer's ---

// deletedClubThing is a deleted club as the maintainer hears of it, with how
// many members it has (not in an email).
func deletedClubThing(c store.Club, members int) deletedThing {
	return deletedThing{id: c.ID, kind: "club", path: "/deleted-clubs/" + c.ID, name: c.Name, about: views.Count(members, "member", "members"), by: c.DeletedBy,
		at: c.DeletedAt, goes: c.GoneAt(), askedAt: c.DeleteAskedAt, why: c.DeleteAskedWhy}
}

// deletedClubOf is the deleted club a maintainer's route names.
func (p *competitionPages) deletedClubOf(w http.ResponseWriter, r *http.Request) (store.Club, bool) {
	c, err := p.st.ClubByID(r.Context(), r.PathValue("id"))
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		failed(w, r, err)
		return c, false
	}
	if err != nil || !c.Deleted() {
		notDeletedNow(w, r, "clubs")
		return c, false
	}
	return c, true
}

// maintainerPutsClubBack puts a deleted club back.
func (p *competitionPages) maintainerPutsClubBack(w http.ResponseWriter, r *http.Request) {
	c, ok := p.deletedClubOf(w, r)
	if !ok {
		return
	}
	if err := p.st.PutClubBack(r.Context(), c.ID); err != nil {
		failed(w, r, err)
		return
	}
	if err := p.st.RecordClub(r.Context(), c.ID, "Maintainer", describeClubPutBack); err != nil {
		log.Printf("Recording that a club was put back: %v", err)
	}
	p.tellCompetitions(r.Context(), c, "Maintainer", "Put "+c.Name+" back, which its club admin had deleted")
	seeOther(w, r, maintainerPath(r.PathValue("token")), c.Name+" is back, as it was.")
}

// maintainerDeletesClubNow deletes a deleted club for good, asking first:
// only one whose club admin asked for it.
func (p *competitionPages) maintainerDeletesClubNow(w http.ResponseWriter, r *http.Request) {
	c, ok := p.deletedClubOf(w, r)
	if !ok {
		return
	}
	p.maintainerDeletes(w, r, deletedClubThing(c, 0), "Its club admin", "It goes for good, with its members, their entries and routines: nobody can put it back. What it sent is marked removed by the club in each competition. ",
		func() error { return p.deleteClubForGood(r.Context(), c.ID) })
}

// What a club's history says of deleting, whoever did it.
const (
	describeClubDeleted  = "Deleted the club"
	describeClubPutBack  = "Put the club back"
	describeClubAskedNow = "Asked for the club to be deleted now"
)

// linkUsed names the link a change was made with: never whose page it was
// opened from, only that it was from one.
func linkUsed(link, token string) string {
	if store.IsVia(token) {
		return link + " on someone's own page"
	}
	return link
}

// oneLine is a name on one line, for an email.
func oneLine(name string) string { return strings.Join(strings.Fields(name), " ") }
