package web

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"tariffCalculator/demo"
	"tariffCalculator/store"
	"tariffCalculator/views"
)

// Replacing an admin link, a competition's or a club's, ends the old one at
// once: whoever has the new link has the competition or club, and the old
// one's holders are locked out (store/replacedlinks.go, ADR 0004's note of
// 2026-12-23). So the old link says when it was replaced and lets its holder
// tell the maintainer, who hears of every replacement and can make a new link
// on the server (new-admin-link). It opens nothing and says nothing else.

// ByMaintainer is who replaced a link from the server.
const ByMaintainer = "by whoever runs the app"

// replacedBy is who replaced a link from its own pages: "with the organiser's
// link".
func replacedBy(link, token string) string { return "with " + linkUsed(link, token) }

const (
	lockedOutRoute = "/locked-out"
	// replacedDays is how long the maintainer's page lists a replaced link.
	replacedDays = 90
)

func (p *competitionPages) registerReplaced(handle func(string, http.HandlerFunc)) {
	// The gate answers these for a replaced link (replacedLink); any other
	// link has nothing to tell.
	works := func(w http.ResponseWriter, r *http.Request) {
		message(w, r, http.StatusConflict, "This link works", "It hasn't been replaced, so nobody was told.")
	}
	handle("POST "+adminPrefix+lockedOutRoute, works)
	handle("POST "+clubPrefix+lockedOutRoute, works)
}

// replacedLink answers a replaced admin link, whatever address under it is
// asked for. It says whether it did: not for a token that never was one, or
// whose competition or club has gone.
func (p *competitionPages) replacedLink(w http.ResponseWriter, r *http.Request, pattern string, err error) bool {
	if !errors.Is(err, store.ErrNotFound) {
		return false
	}
	l, err := p.st.ReplacedLink(r.Context(), r.PathValue("token"))
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			log.Printf("Looking up a replaced link: %v", err)
		}
		return false
	}
	base, kind := adminPath(r.PathValue("token")), "competition"
	if l.Kind == store.RoleClub {
		base, kind = clubPath(r.PathValue("token")), "club"
	}
	page := views.ReplacedPage{Base: base, Name: l.Name, Kind: kind, At: l.At.In(local).Format("Monday 2 January at 15:04"), By: l.By,
		MaxText: maxFeedbackText, MaxReply: maxFeedbackReply}
	status := http.StatusGone
	switch {
	case strings.HasSuffix(pattern, lockedOutRoute):
		page.Text, page.Reply = strings.TrimSpace(r.FormValue("text")), oneLine(r.FormValue("reply"))
		status, page.Problem = p.lockedOut(r, l, kind, page.Text, page.Reply)
		page.Told = page.Problem == ""
	case r.Method != http.MethodGet:
		page.Problem = "Nothing was changed: this link was replaced."
	}
	w.WriteHeader(status)
	render(w, noFeedback(r), views.ReplacedLink(page))
	return true
}

// lockedOut tells the maintainer that a replaced link's holder is locked
// out, as feedback: kept, listed and deleted as that is. It returns the
// page's status, and why nobody was told, "" if they were.
func (p *competitionPages) lockedOut(r *http.Request, l store.ReplacedLink, kind, text, reply string) (int, string) {
	switch {
	case text == "" || reply == "":
		return http.StatusUnprocessableEntity, "Say what happened, and how to reach you. Nobody was told yet."
	case utf8.RuneCountInString(text) > maxFeedbackText || utf8.RuneCountInString(reply) > maxFeedbackReply:
		return http.StatusUnprocessableEntity, fmt.Sprintf("That's too long to send: up to %d characters for what happened, and %d for how to reach you.", maxFeedbackText, maxFeedbackReply)
	case !p.feedbackLinkAddrLimiter.allow(clientIP(r), p.now()) || !p.feedbackLinkLimiter.allow(r.PathValue("token"), p.now()):
		return http.StatusTooManyRequests, "That's been sent a lot from here: please try again later."
	}
	f := store.SiteFeedback{Text: text, ReplyTo: reply, Competition: l.Name,
		Role: "Locked out: has the " + kind + "'s old admin link, replaced " + l.At.In(local).Format("Mon 2 Jan, 15:04")}
	if l.Kind == store.RoleOrganiser {
		f.CompetitionID = l.ID
	}
	f, err := p.st.AddSiteFeedback(r.Context(), f, store.Capture{})
	switch {
	case errors.Is(err, store.ErrLimit):
		return http.StatusTooManyRequests, "The app has had a lot of messages today: please try again tomorrow."
	case err != nil:
		log.Printf("Keeping that someone is locked out: %v", err)
		return http.StatusInternalServerError, "That didn't work. Please try again in a minute."
	}
	p.emailMaintainer(l.ID+" locked out", "Emailing that someone is locked out", "Locked out: "+oneLine(l.Name),
		"Someone with an old admin link says they're locked out "+p.site()+".\n\n"+replacedLines(l, kind)+"Site: "+p.siteName()+"\n\nWhat they said, and how to reach them, is on your feedback page. "+checkReplaced(kind, l.ID)+"\n")
	return http.StatusOK, ""
}

// replacedLines name a replaced link's competition or club, and when it was
// replaced, for an email.
func replacedLines(l store.ReplacedLink, kind string) string {
	return strings.ToUpper(kind[:1]) + kind[1:] + ": " + oneLine(l.Name) + "\nReplaced: " + l.At.In(local).Format("Mon 2 January 2006, 15:04") + ", " + l.By + "\n"
}

// checkReplaced is what the maintainer is told to do for someone locked out.
func checkReplaced(kind, id string) string {
	return "Check it's really theirs first, using contact details you already have: a link is also replaced to shut someone out. Then, on the server, new-admin-link " + kind + " " + id + " makes a new one."
}

// tellReplaced emails the maintainer that an admin link was replaced.
func (p *competitionPages) tellReplaced(kind, id, name, by string) {
	l := store.ReplacedLink{ID: id, Name: name, At: p.now(), By: by}
	p.emailMaintainer(id+" replaced", "Emailing that an admin link was replaced", "Admin link replaced: "+oneLine(name),
		"Someone replaced a "+kind+"'s admin link "+p.site()+". That's usually nothing to worry about.\n\n"+replacedLines(l, kind)+"Site: "+p.siteName()+"\n\nIf someone tells you they're locked out: "+checkReplaced(kind, id)+"\n")
}

// replacedItems are the admin links replaced lately, latest first, as the
// maintainer's page lists them.
func (p *competitionPages) replacedItems(ctx context.Context) ([]views.ReplacedItem, error) {
	list, err := p.st.ReplacedLinks(ctx, p.now().AddDate(0, 0, -replacedDays))
	if err != nil {
		return nil, err
	}
	var out []views.ReplacedItem
	for _, l := range list {
		kind := "competition"
		if l.Kind == store.RoleClub {
			kind = "club"
		}
		out = append(out, views.ReplacedItem{Name: l.Name, Kind: kind, At: l.At.In(local).Format("Mon 2 Jan, 15:04"), By: l.By, Command: "new-admin-link " + kind + " " + l.ID})
	}
	return out, nil
}

// --- The sandbox's start page ---

// linkEnders are the changes that end a link for good or replace it, by
// route, with the part of the address naming whose: "" for the competition's
// or club's own admin link.
var linkEnders = map[string]string{
	"POST " + adminPrefix + "/replace-link":             "",
	"POST " + adminPrefix + "/links/{id}/remove":        "id",
	"POST " + clubPrefix + "/replace-link":              "",
	"POST " + clubPrefix + "/links/{link}/remove":       "link",
	"POST " + clubPrefix + "/members/{member}/new-link": "member",
	"POST " + clubPrefix + "/members/{member}/remove":   "member",
	"POST " + clubPrefix + "/coaches/{coach}/new-link":  "coach",
	"POST " + clubPrefix + "/coaches/{coach}/remove":    "coach",
	"POST " + clubPrefix + "/roles/{role}/remove":       "role",
}

// startPageKeeps refuses, in the sandbox, a change that would end one of the
// links its start page gives everyone; own is the id of the competition or
// club whose pages it's from. It says whether it did.
func (p *competitionPages) startPageKeeps(w http.ResponseWriter, r *http.Request, pattern, own string) bool {
	part, ends := linkEnders[pattern]
	if p.sandbox == nil || !ends {
		return false
	}
	id := own
	if part != "" {
		id = r.PathValue(part)
	}
	if !p.onStartPage(r.Context())[id] {
		return false
	}
	message(w, r, http.StatusConflict, "Not in the sandbox", "The sandbox's start page gives this link to everyone trying the app, so it can't be replaced or removed here. Anything you make yourself can be. On the live site it would work.")
	return true
}

// onStartPage are the ids of what the start page's links open: competitions,
// clubs, members, coaches, and the links with a kind or a role (and its role).
func (p *competitionPages) onStartPage(ctx context.Context) map[string]bool {
	ids := map[string]bool{}
	cp, err := p.st.SharedCopy(ctx)
	if err != nil {
		return ids
	}
	l, err := sandboxLinks(cp)
	if err != nil {
		return ids
	}
	for _, path := range []string{l.Open.Organiser, l.Day.Organiser, l.CardChecker, l.Chair, l.Marshal, l.Screen} {
		c, link, err := p.st.AdminLink(ctx, strings.TrimPrefix(path, adminPath("")))
		if err != nil {
			continue
		}
		if link.Kind == store.LinkOrganiser {
			ids[c.ID] = true
		} else {
			ids[link.ID] = true
		}
	}
	clubs := []string{l.CompSec.Link}
	for _, r := range l.ClubRoles {
		clubs = append(clubs, r.Link)
	}
	for _, path := range clubs {
		c, link, err := p.st.ClubByLink(ctx, strings.TrimPrefix(path, clubPath("")))
		if err != nil {
			continue
		}
		if link.Admin() {
			ids[c.ID] = true
		} else {
			ids[link.ID], ids[link.RoleID] = true, true
		}
	}
	if m, err := p.st.MemberByLink(ctx, strings.TrimPrefix(l.Member.Link, memberPath(""))); err == nil {
		ids[m.ID] = true
	}
	if c, err := p.st.CoachByLink(ctx, strings.TrimPrefix(l.Coach.Link, coachPath(""))); err == nil {
		ids[c.ID] = true
	}
	return ids
}

// startPageDeletedFor is how long what the sandbox's start page opens stays
// deleted, by someone trying it, before it's put back for the next person.
const startPageDeletedFor = 24 * time.Hour

// startPageBack puts back what the start page opens that someone deleted
// startPageDeletedFor ago, so its links don't lead to something deleted, or
// in the end nowhere, and has a competition's admin link there open it again
// if it was replaced (before startPageKeeps refused that).
func (p *competitionPages) startPageBack(ctx context.Context) error {
	cp, err := p.st.SharedCopy(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	l, err := sandboxLinks(cp)
	if err != nil {
		return err
	}
	long := func(at time.Time) bool { return p.now().Sub(at) >= startPageDeletedFor }
	var errs []error
	for _, own := range []demo.Competition{l.Open, l.Day} {
		token := strings.TrimPrefix(own.Organiser, adminPath(""))
		_, err := p.st.CompetitionByAdmin(ctx, token)
		if gone, ok := goneOf(err); ok && long(gone.DeletedAt) {
			errs = append(errs, p.putBackNow(ctx, gone.ID))
		} else if errors.Is(err, store.ErrNotFound) {
			errs = append(errs, p.st.CompetitionAdminBack(ctx, own.ID, token, "by the sandbox, whose start page gives everyone the first one"))
		}
	}
	_, err = p.st.ClubByAdmin(ctx, strings.TrimPrefix(l.CompSec.Link, clubPath("")))
	if gone, ok := goneClubOf(err); ok && long(gone.DeletedAt) {
		errs = append(errs, p.st.PutClubBack(ctx, gone.ID))
	}
	return errors.Join(errs...)
}
