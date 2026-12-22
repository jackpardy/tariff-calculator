package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"tariffCalculator/competitions"
	"tariffCalculator/store"
	"tariffCalculator/views"
)

// The club pages (ADR 0004 step 4): a comp sec creates a club, members join
// it and keep their entries, and the comp sec enters the club in competitions
// and sends its members' entries.

const (
	// maxClubsPerHour is how many clubs one address can create in an hour.
	maxClubsPerHour = 5
	// maxJoinsPerHour is how many times one address can join clubs in an hour.
	maxJoinsPerHour = 30
	// maxEmailsPerHour is how many confirmation emails one address can have
	// sent in an hour (ADR 0008 Decision 2).
	maxEmailsPerHour = 10
)

func (p *competitionPages) registerClubs(mux *http.ServeMux) {
	handle := func(pattern string, h http.HandlerFunc) {
		if _, ok := clubRoute(pattern); ok {
			h = p.clubGate(pattern, h)
		}
		p.notePage(pattern)
		mux.Handle(pattern, p.secret(h))
	}
	handle("GET /competitions", p.hub)
	handle("GET /clubs/new", p.newClub)
	handle("POST /clubs", p.createClub)
	handle("GET /clubs/admin/{token}", p.club)
	handle("GET /clubs/admin/{token}/members", p.clubMembersPage)
	handle("GET /clubs/admin/{token}/coaches", p.clubCoachesPage)
	handle("GET /clubs/admin/{token}/settings", p.clubSettingsPage)
	handle("GET /clubs/admin/{token}/competitions/{id}", p.clubCompetitionEntries)
	handle("GET /clubs/admin/{token}/competitions/{id}/coaches", p.clubCompetitionCoaches)
	handle("GET /clubs/admin/{token}/competitions/{id}/offers", p.clubCompetitionOffers)
	handle("GET /clubs/admin/{token}/competitions/{id}/add-offer", p.addMemberOffer)
	handle("GET /clubs/admin/{token}/competitions/{id}/fees", p.clubCompetitionFees)
	handle("POST /clubs/admin/{token}/competitions/{id}/send", p.send)
	handle("POST /clubs/admin/{token}/competitions/{id}/coaches", p.sendCoaches)
	handle("GET /clubs/admin/{token}/members/{member}/competitions/{id}", p.editMemberEntry)
	handle("GET /clubs/admin/{token}/competitions/{id}/enter-member", p.enterMember)
	handle("POST /clubs/admin/{token}/members/{member}/competitions/{id}", p.saveMemberEntryForMember)
	handle("POST /clubs/admin/{token}/members/{member}/competitions/{id}/withdraw", p.withdrawForMember)
	handle("POST /clubs/admin/{token}/competitions/{id}/take-out", p.takeOut)
	handle("POST /clubs/admin/{token}/members/{member}/new-link", p.newMemberLink)
	handle("POST /clubs/admin/{token}/members/{member}/remove", p.removeMember)
	handle("POST /clubs/admin/{token}/replace-link", p.replaceClubLink)
	handle("POST /clubs/admin/{token}/delete", p.deleteClub)
	handle("GET /clubs/join/{token}", p.joinForm)
	handle("POST /clubs/join/{token}", p.join)
	handle("GET /clubs/member/{token}", p.memberHome)
	handle("GET /clubs/member/{token}/details", p.memberDetails)
	handle("GET /clubs/member/{token}/competitions/{id}", p.memberCompetitionPage)
	handle("POST /clubs/member/{token}/competitions/{id}", p.saveOwnMemberEntry)
	handle("POST /clubs/member/{token}/competitions/{id}/withdraw", p.withdrawMemberEntry)
	handle("POST /clubs/member/{token}/coach", p.chooseOwnCoach)
	handle("POST /clubs/admin/{token}/coaches", p.addCoach)
	handle("POST /clubs/admin/{token}/coaches/from-member", p.makeCoach)
	handle("POST /clubs/admin/{token}/ties/remove", p.removeClubTie)
	handle("POST /clubs/admin/{token}/coaches/{coach}/new-link", p.newCoachLink)
	handle("POST /clubs/admin/{token}/coaches/{coach}/remove", p.removeCoach)
	handle("POST /clubs/admin/{token}/coaches/{coach}/signs-off", p.coachSignsOff)
	handle("POST /clubs/admin/{token}/coaches/{coach}/qualifications", p.addQualification)
	handle("POST /clubs/admin/{token}/coaches/{coach}/qualifications/{q}/remove", p.removeQualification)
	handle("GET /clubs/admin/{token}/coaches/{coach}/qualifications/{q}/certificate", p.clubCertificate)
	handle("POST /clubs/admin/{token}/coaches-see-all", p.coachesSeeAll)
	handle("POST /clubs/admin/{token}/members/{member}/coach", p.assignCoach)
	handle("GET /clubs/coach/{token}", p.coachHome)
	handle("GET /clubs/coach/{token}/details", p.coachDetails)
	handle("GET /clubs/coach/{token}/members/{member}/competitions/{id}", p.coachEntry)
	handle("POST /clubs/coach/{token}/members/{member}/competitions/{id}", p.signOff)
	handle("GET /competitions/club/{token}", p.clubLink)
	handle("POST /competitions/club/{token}", p.enterClub)
	handle("GET /competitions/club/{token}/new", p.newClubFor)
	handle("POST /competitions/club/{token}/new", p.createClubFor)
	p.registerClubRoles(handle)
}

func (p *competitionPages) hub(w http.ResponseWriter, r *http.Request) {
	render(w, r, views.Hub())
}

func clubPath(token string) string   { return "/clubs/admin/" + token }
func memberPath(token string) string { return "/clubs/member/" + token }

// --- The comp sec ---

func (p *competitionPages) newClub(w http.ResponseWriter, r *http.Request) {
	render(w, r, views.NewClub(views.NewClubPage{Action: "/clubs"}))
}

func (p *competitionPages) createClub(w http.ResponseWriter, r *http.Request) {
	admin, ok := p.makeClub(w, r, views.NewClubPage{Action: "/clubs"})
	if ok {
		http.Redirect(w, r, clubPath(admin)+"?new=created", http.StatusSeeOther)
	}
}

// makeClub creates the club the posted form names, within the hourly limit,
// and returns its admin link's token; without a name, the form (page) comes
// back saying so.
func (p *competitionPages) makeClub(w http.ResponseWriter, r *http.Request, page views.NewClubPage) (string, bool) {
	page.Name = strings.TrimSpace(r.FormValue("name"))
	if err := competitions.CheckName("club", page.Name); err != nil {
		page.Problems = sentences(err)
		w.WriteHeader(http.StatusUnprocessableEntity)
		render(w, r, views.NewClub(page))
		return "", false
	}
	if !p.clubLimiter.allow(clientIP(r), p.now()) {
		message(w, r, http.StatusTooManyRequests, "Too many clubs", "This address has created several clubs in the last hour. Please try again later.")
		return "", false
	}
	_, admin, err := p.st.CreateClub(r.Context(), page.Name)
	if err != nil {
		failed(w, r, err)
		return "", false
	}
	return admin, true
}

// newClubFor is the new club form from a competition's club link.
func (p *competitionPages) newClubFor(w http.ResponseWriter, r *http.Request) {
	c, ok := p.clubLinkCompetition(w, r)
	if !ok {
		return
	}
	render(w, r, views.NewClub(views.NewClubPage{Action: r.URL.Path, For: c.Name, Closed: !p.now().Before(c.Deadline), Live: c.Live(p.now())}))
}

// createClubFor makes a club from a competition's club link and enters it
// there at once. The club is made even if the competition has since closed,
// stopped taking entries or been deleted: its page says it wasn't entered,
// and why (newClubFrom).
func (p *competitionPages) createClubFor(w http.ResponseWriter, r *http.Request) {
	c, err := p.st.CompetitionByClubLink(r.Context(), r.PathValue("token"))
	gone, deleted := goneOf(err)
	switch {
	case deleted:
		c = gone
	case err != nil:
		failed(w, r, err)
		return
	default:
		feedbackAbout(r, c)
	}
	now := p.now()
	// Paused since the form was shown: one not yet live takes clubs, as its
	// club link does.
	stopped := r.FormValue("live") == "1" && !c.Live(now)
	enter := !deleted && !stopped && now.Before(c.Deadline)
	admin, ok := p.makeClub(w, r, views.NewClubPage{Action: r.URL.Path, For: c.Name, Closed: !now.Before(c.Deadline), Live: c.Live(now)})
	if !ok {
		return
	}
	if enter {
		// The club is made: whatever happens here, they must get its link.
		club, err := p.st.ClubByAdmin(r.Context(), admin)
		if err == nil {
			err = p.st.AttachClub(r.Context(), club.ID, c.ID)
		}
		if err != nil {
			log.Printf("Competition storage: %s: %v", r.Pattern, err)
		}
	}
	http.Redirect(w, r, clubPath(admin)+"?new=created&from="+url.QueryEscape(c.ID), http.StatusSeeOther)
}

// newClubFrom is what became of entering a new club in the competition with
// id, which its page says under its admin link; nil for no such competition.
func (p *competitionPages) newClubFrom(ctx context.Context, club store.Club, token, id string) (*views.NewClubFor, error) {
	c, err := p.st.CompetitionEvenDeleted(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	from := &views.NewClubFor{Competition: c.Name}
	if c.Deleted() {
		from.Why = "its organiser has deleted it."
		return from, nil
	}
	entered, err := p.st.ClubEntered(ctx, club.ID, c.ID)
	switch {
	case err != nil:
		return nil, err
	case entered:
		from.Href = clubCompetitionPath(token, c.ID)
	case !p.now().Before(c.Deadline):
		from.Why = "entries have closed."
	default:
		from.Why = "it isn't taking entries at the moment. Open its club link again later to enter."
	}
	return from, nil
}

// clubAdmin is the club a club link opens (the club admin's or one with a
// role, as the gate found it), or a page saying it doesn't.
func (p *competitionPages) clubAdmin(w http.ResponseWriter, r *http.Request) (store.Club, bool) {
	if at, ok := r.Context().Value(clubKey{}).(clubAt); ok {
		return at.club, true
	}
	c, err := p.st.ClubByAdmin(r.Context(), r.PathValue("token"))
	if err != nil {
		failed(w, r, err)
		return c, false
	}
	return c, true
}

// club is the comp sec's page, the Competitions section: the competitions the
// club is entered in, each with its members' entries.
func (p *competitionPages) club(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	p.renderClub(w, r, club, clubCompetitions, nil)
}

// clubMembersPage is the comp sec's Members section: the join link, the
// members and the synchro entries made with them.
func (p *competitionPages) clubMembersPage(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	p.renderClub(w, r, club, clubMembers, nil)
}

// clubCoachesPage is the comp sec's Coaches section.
func (p *competitionPages) clubCoachesPage(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	p.renderClub(w, r, club, clubCoaches, nil)
}

// clubSettingsPage is the comp sec's Settings section.
func (p *competitionPages) clubSettingsPage(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	p.renderClub(w, r, club, clubSettings, nil)
}

// renderClub shows one section of the comp sec's pages, with a member's or
// coach's new link if one was just made.
func (p *competitionPages) renderClub(w http.ResponseWriter, r *http.Request, club store.Club, section string, newLink *views.MemberLink) {
	p.renderClubWith(w, r, club, section, newLink, nil)
}

// askClub shows a section of the comp sec's pages asking before a change
// that can't be put back (a link replaced, ADR 0004: the old one stops
// working; a member or coach removed), unless the form was posted again to
// make it anyway; it says whether it asked.
func (p *competitionPages) askClub(w http.ResponseWriter, r *http.Request, club store.Club, section string, ask views.Ask) bool {
	if asked(r) {
		return false
	}
	noteAsked(w)
	p.renderClubWith(w, r, club, section, nil, inPlace(r, ask))
	return true
}

// renderClubWith is renderClub, asking before a change (ask).
func (p *competitionPages) renderClubWith(w http.ResponseWriter, r *http.Request, club store.Club, section string, newLink *views.MemberLink, ask *views.Ask) {
	token := r.PathValue("token")
	base := clubPath(token)
	page := views.ClubPage{
		Base: base, Name: club.Name, New: r.URL.Query().Get("new"), NewLink: newLink, Ask: ask, Notice: r.URL.Query().Get("notice"), NoticeAt: r.URL.Query().Get("at"),
		JoinLink: origin(r) + "/clubs/join/" + club.JoinLink, CoachesSeeAll: club.CoachesSeeAll, Menu: clubMenu(r, section),
	}
	if page.New != "" && !store.IsVia(token) {
		page.AdminLink = origin(r) + base
	}
	var err error
	if id := r.URL.Query().Get("from"); id != "" && page.New == "created" {
		if page.From, err = p.newClubFrom(r.Context(), club, token, id); err != nil {
			failed(w, r, err)
			return
		}
	}
	switch section {
	case clubCompetitions:
		err = p.clubCompetitionsPart(r, club, &page)
	case clubMembers:
		err = p.clubMembersPart(r, club, &page)
	case clubCoaches:
		err = p.clubCoachesPart(r, club, &page)
	case clubSettings:
		err = p.clubSettingsPart(r, club, &page)
	}
	if err != nil {
		failed(w, r, err)
		return
	}
	switch section {
	case clubMembers:
		render(w, r, views.ClubMembers(page))
	case clubCoaches:
		render(w, r, views.ClubCoaches(page))
	case clubSettings:
		render(w, r, views.ClubSettings(page))
	default:
		render(w, r, views.ClubAdmin(page))
	}
}

// clubCompetitionsPart fills in the Competitions section: the competitions
// the club is entered in, with its members' entries.
func (p *competitionPages) clubCompetitionsPart(r *http.Request, club store.Club, page *views.ClubPage) error {
	ctx := r.Context()
	coaches, err := p.st.Coaches(ctx, club.ID)
	if err != nil {
		return err
	}
	quals, err := p.st.Qualifications(ctx, club.ID)
	if err != nil {
		return err
	}
	members, err := p.st.Members(ctx, club.ID)
	if err != nil {
		return err
	}
	if page.Competitions, err = p.clubCompetitions(r, club, page.Base, members, coaches, quals, ""); err != nil {
		return err
	}
	page.Deleted, err = p.deletedLines(ctx, club.ID, func(id string) string { return page.Base + "/competitions/" + id })
	return err
}

// clubCompetitionEntries is the comp sec's page for one competition: its
// entries, and sending them.
func (p *competitionPages) clubCompetitionEntries(w http.ResponseWriter, r *http.Request) {
	p.renderClubCompetition(w, r, clubCompEntries)
}

// clubCompetitionCoaches is a competition's coaches to send for approval,
// where it approves coaches.
func (p *competitionPages) clubCompetitionCoaches(w http.ResponseWriter, r *http.Request) {
	p.renderClubCompetition(w, r, clubCompCoaches)
}

// clubCompetitionOffers is what the club's members offer to judge and help
// with at a competition.
func (p *competitionPages) clubCompetitionOffers(w http.ResponseWriter, r *http.Request) {
	p.renderClubCompetition(w, r, clubCompOffers)
}

// clubCompetitionFees is what the club owes a competition, where it charges.
func (p *competitionPages) clubCompetitionFees(w http.ResponseWriter, r *http.Request) {
	p.renderClubCompetition(w, r, clubCompFees)
}

// renderClubCompetition shows one tab of the comp sec's pages for a
// competition: 404 for one the club isn't in, and for Coaches or Fees where
// the competition doesn't approve coaches or charge.
func (p *competitionPages) renderClubCompetition(w http.ResponseWriter, r *http.Request, tab string) {
	p.renderClubCompetitionWith(w, r, tab, nil)
}

// renderClubCompetitionWith is renderClubCompetition, asking before a
// change (ask).
func (p *competitionPages) renderClubCompetitionWith(w http.ResponseWriter, r *http.Request, tab string, ask *views.Ask) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	c, ok := p.enteredCompetition(w, r, club.ID)
	if !ok {
		return
	}
	if tab == clubCompCoaches && !(c.ApproveCoaches && c.Signoff) || tab == clubCompFees && !c.Fees.On() {
		failed(w, r, store.ErrNotFound)
		return
	}
	token := r.PathValue("token")
	page := views.ClubPage{Base: clubPath(token), Name: club.Name, Notice: r.URL.Query().Get("notice"), Menu: clubCompetitionMenu(r, c, tab), Ask: ask}
	ctx := r.Context()
	coaches, err := p.st.Coaches(ctx, club.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	quals, err := p.st.Qualifications(ctx, club.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	members, err := p.st.Members(ctx, club.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	comps, err := p.clubCompetitions(r, club, page.Base, members, coaches, quals, c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	if len(comps) == 0 {
		failed(w, r, store.ErrNotFound)
		return
	}
	comp := comps[0]
	switch tab {
	case clubCompCoaches:
		render(w, r, views.ClubCompetitionCoaches(page, comp))
	case clubCompOffers:
		render(w, r, views.ClubCompetitionOffers(page, comp))
	case clubCompFees:
		invoice, ok, err := p.invoicePage(ctx, c, clubPayer(club.ID), clubCompetitionPath(token, c.ID)+"/fees")
		if err != nil {
			failed(w, r, err)
			return
		}
		if !ok {
			invoice = nil
		}
		render(w, r, views.ClubCompetitionFees(page, comp, invoice))
	default:
		render(w, r, views.ClubCompetitionEntries(page, comp))
	}
}

// clubMembersPart fills in the Members section.
func (p *competitionPages) clubMembersPart(r *http.Request, club store.Club, page *views.ClubPage) error {
	ctx := r.Context()
	members, err := p.st.Members(ctx, club.ID)
	if err != nil {
		return err
	}
	coaches, err := p.st.Coaches(ctx, club.ID)
	if err != nil {
		return err
	}
	comps, err := p.st.ClubCompetitions(ctx, club.ID)
	if err != nil {
		return err
	}
	entered := map[string]int{}
	for _, c := range comps {
		mine, err := p.st.ClubEntries(ctx, club.ID, c.ID)
		if err != nil {
			return err
		}
		for _, e := range mine {
			entered[e.MemberID]++
		}
	}
	routines, err := p.st.RoutineCounts(ctx, club.ID)
	if err != nil {
		return err
	}
	can, _, err := p.st.MarkCounts(ctx, club.ID)
	if err != nil {
		return err
	}
	levels, err := p.st.ClubLevels(ctx, club.ID)
	if err != nil {
		return err
	}
	standing, err := p.levelStandings(r, club.ID, levels)
	if err != nil {
		return err
	}
	for _, m := range members {
		_, marked := can[m.ID]
		page.Members = append(page.Members, views.ClubMember{ID: m.ID, Name: m.Name, Entries: entered[m.ID], CoachID: m.CoachID, AlsoCoach: m.AlsoCoach != "", Routines: routines[m.ID],
			Can: can[m.ID], Marks: marked,
			List: views.ListRow{Name: m.Name, Values: map[string][]string{
				"coach": {memberCoachValue(m.CoachID)}, "entries": {hasValue(entered[m.ID] > 0)}, "coachtoo": {hasValue(m.AlsoCoach != "")},
				"level": standing[m.ID],
			}}})
	}
	for _, c := range coaches {
		page.CoachOptions = append(page.CoachOptions, views.CoachOption{ID: c.ID, Name: c.Name})
	}
	page.MembersTools = views.ListTools{ID: "members", Noun: "members", Total: len(members), Filters: []views.ListFilter{
		memberCoachFilter(page.CoachOptions), hasFilter("entries", "Entries", "Any entries", "Has entries", "No entries"),
		hasFilter("coachtoo", "Coach too", "Coach or not", "Coach too", "Not a coach"),
	}}
	if len(levels) > 0 {
		page.MembersTools.Filters = append(page.MembersTools.Filters, levelFilter(levels))
	}
	pairs, err := p.st.ClubPairEntries(ctx, club.ID)
	if err != nil {
		return err
	}
	ours := map[string]bool{}
	for _, m := range members {
		ours[m.ID] = true
	}
	page.Pairs, err = p.seenFor(r).pairViews(pairs, func(pe store.PairEntry) bool { return ours[pe.EntrantMemberID] })
	return err
}

// clubCoachesPart fills in the Coaches section.
func (p *competitionPages) clubCoachesPart(r *http.Request, club store.Club, page *views.ClubPage) error {
	ctx := r.Context()
	coaches, err := p.st.Coaches(ctx, club.ID)
	if err != nil {
		return err
	}
	quals, err := p.st.Qualifications(ctx, club.ID)
	if err != nil {
		return err
	}
	members, err := p.st.Members(ctx, club.ID)
	if err != nil {
		return err
	}
	for _, q := range competitions.Qualifications {
		page.QualificationOptions = append(page.QualificationOptions, views.CoachOption{ID: q.Key, Name: q.Name()})
	}
	coached := map[string]int{}
	for _, m := range members {
		coached[m.CoachID]++
	}
	for _, c := range coaches {
		cv := views.ClubCoach{ID: c.ID, Name: c.Name, Members: coached[c.ID], SignsOff: c.SignsOff, Member: c.Member}
		for _, q := range quals[c.ID] {
			cv.Qualifications = append(cv.Qualifications, views.QualificationView{ID: q.ID, Name: qualificationName(q.Qualification),
				Certificate: page.Base + "/coaches/" + c.ID + "/qualifications/" + q.ID + "/certificate"})
		}
		cv.List = views.ListRow{Name: c.Name, Values: map[string][]string{"signs": {hasValue(c.SignsOff)}, "quals": {hasValue(len(cv.Qualifications) > 0)}}}
		page.Coaches = append(page.Coaches, cv)
	}
	page.CoachesTools = views.ListTools{ID: "coaches", Noun: "coaches", Total: len(coaches), Filters: []views.ListFilter{
		hasFilter("signs", "Signs off", "Signs off or not", "Signs off routines", "Doesn't sign off"),
		hasFilter("quals", "Qualifications", "Any qualifications", "Has qualifications", "No qualifications"),
	}}
	for _, m := range members {
		if m.AlsoCoach == "" {
			page.MemberOptions = append(page.MemberOptions, views.CoachOption{ID: m.ID, Name: m.Name})
		}
	}
	return nil
}

// clubSettingsPart fills in the Settings section: the roles, links and
// history (ADR 0015), and who opens the club admin's pages from their own
// link.
func (p *competitionPages) clubSettingsPart(r *http.Request, club store.Club, page *views.ClubPage) error {
	page.KeptUntil = store.KeptUntil(club.LastUsed).In(local).Format("2 January 2006")
	page.SkillsOpen = club.SkillsOpen
	page.MemberSends = p.memberSendsView(r.Context(), club)
	if err := p.clubRolesPart(r, club, page); err != nil {
		return err
	}
	ties, err := p.st.ClubTies(r.Context(), club.ID)
	for _, t := range ties {
		page.Ties = append(page.Ties, views.TieView{ID: t.ID, Name: t.Name, Since: t.At.In(local).Format("2 January 2006")})
	}
	return err
}

// coachAnchor is a coach's row's id on the club's Coaches page.
func coachAnchor(id string) string { return "coach-" + id }

// clubCompetitions are the competitions the club is entered in, each with its
// members' entries and what the comp sec can send: every one's, for the
// club's home page, which shows how many entries each has, how many to send
// and with problems, and its messages; or one's (only), with all its page
// shows.
// clubCompetitionCtx holds the club-scoped inputs shared across competitions
// rendered by clubCompetitions.
type clubCompetitionCtx struct {
	club                   store.Club
	base                   string
	members                []store.Member
	coaches                []store.Coach
	quals                  map[string][]store.CoachQualification
	pairs                  []store.PairEntry
	ours                   map[string]bool
	byID                   map[string]store.Member
	seen                   *competitionsSeen
	sent                   map[string]store.SentCoach // coaches sent to it, where it approves them
	home                   bool                       // the counts alone (views.ClubAdmin): faster with many entries
	enter, fees, organiser bool                       // link role permissions (ADR 0015)
}

func (p *competitionPages) clubCompetitions(r *http.Request, club store.Club, base string, members []store.Member, coaches []store.Coach,
	quals map[string][]store.CoachQualification, only string) ([]views.ClubCompetition, error) {
	ctx := r.Context()
	comps, err := p.st.ClubCompetitions(ctx, club.ID)
	if err != nil {
		return nil, err
	}
	pairs, err := p.st.ClubPairEntries(ctx, club.ID)
	if err != nil {
		return nil, err
	}
	ours := map[string]bool{}
	byID := map[string]store.Member{}
	for _, m := range members {
		ours[m.ID], byID[m.ID] = true, m
	}
	ccCtx := clubCompetitionCtx{
		club: club, base: base, members: members, coaches: coaches, quals: quals,
		pairs: pairs, ours: ours, byID: byID, seen: p.seenFor(r), home: only == "",
		// What the link's role offers (ADR 0015): a role without a permission
		// sees the entries, not the ways to change them.
		enter: clubCan(r, store.ClubEnter), fees: clubCan(r, store.ClubFees), organiser: clubCan(r, store.ClubOrganiser),
	}
	var out []views.ClubCompetition
	for _, c := range comps {
		if only != "" && c.ID != only {
			continue
		}
		cc, err := p.clubCompetitionView(r, ccCtx, c)
		if err != nil {
			return nil, err
		}
		out = append(out, cc)
	}
	return out, nil
}

// clubCompetitionView builds one competition's summary and entry rows for the
// club home or competition detail page.
func (p *competitionPages) clubCompetitionView(r *http.Request, ccCtx clubCompetitionCtx, c store.Competition) (views.ClubCompetition, error) {
	ctx := r.Context()
	club, base, members, coaches := ccCtx.club, ccCtx.base, ccCtx.members, ccCtx.coaches
	mine, err := p.st.ClubEntries(ctx, club.ID, c.ID)
	if err != nil {
		return views.ClubCompetition{}, err
	}
	sent, err := p.entriesOf(ctx, c.ID)
	if err != nil {
		return views.ClubCompetition{}, err
	}
	if !ccCtx.home {
		if ccCtx.sent, err = p.coachesSent(ctx, c, club.ID); err != nil {
			return views.ClubCompetition{}, err
		}
	}
	now := p.now()
	cc := views.ClubCompetition{ID: c.ID, Competition: summary(c, now), ApproveCoaches: c.ApproveCoaches && c.Signoff,
		EnterMember: base + "/competitions/" + c.ID + "/enter-member",
		MyLinks: p.competitionLinks(ctx, c, linksFor{base: base + "/competitions/" + c.ID,
			people: memberKeys(members), names: memberNames(members), clubs: clubIDs(club.ID), staff: clubIDs(club.ID)})}
	if !ccCtx.organiser {
		cc.Notify = ""
	}
	if !ccCtx.home {
		if ccCtx.organiser {
			cc.Tell = p.tellForm(ctx, c, base+"/competitions/"+c.ID, clubTeller(club.ID, club.Name, clubLinkOf(r).Who()))
		}
		if ccCtx.fees {
			cc.Fees = p.feesSummary(ctx, c, clubPayer(club.ID), base+"/competitions/"+c.ID+"/invoice")
		}
		if cc.Pairs, err = ccCtx.seen.pairViews(ccCtx.pairs, func(pe store.PairEntry) bool { return pe.CompetitionID != c.ID || ccCtx.ours[pe.EntrantMemberID] }); err != nil {
			return views.ClubCompetition{}, err
		}
	}
	cc.NoSigner = c.Signoff && !slices.ContainsFunc(coaches, func(co store.Coach) bool { return co.SignsOff })
	if cc.LateToSend, err = p.st.ClubLateToSend(ctx, club.ID, c.ID); err != nil {
		return views.ClubCompetition{}, err
	}
	if c.ClubsSend && club.MemberSends != (store.MemberSends{}) {
		cc.ClubsSend = clubsSendLine(c)
	}
	// To enter a member: who, and in what, while entries are open (or, closed, to ask to enter them late).
	if (cc.Competition.Open || lateNewOpen(c, now)) && ccCtx.enter {
		for _, m := range members {
			cc.Members = append(cc.Members, views.FlightOption{Value: m.ID, Label: m.Name})
		}
		for _, d := range c.Disciplines() {
			cc.Disciplines = append(cc.Disciplines, views.FlightOption{Value: d, Label: competitions.DisciplineName(d)})
		}
	}
	waitingPlace := map[string]int{} // member and discipline → place on a waiting list
	copyOf := map[string]string{}    // member and discipline → the competition's copy
	copyEvent := map[string]string{} // and the event it's at
	for _, e := range sent {
		if e.ClubID == club.ID {
			waitingPlace[e.MemberID+"/"+e.Entry.Discipline] = e.Waiting
			copyOf[e.MemberID+"/"+e.Entry.Discipline] = e.ID
			copyEvent[e.MemberID+"/"+e.Entry.Discipline] = e.Entry.Event()
		}
	}
	removals, err := p.st.ClubRemovals(ctx, club.ID, c.ID)
	if err != nil {
		return views.ClubCompetition{}, err
	}
	all := enteredAll(sent)
	var late map[string]store.LateRequest // each entry's latest late change
	if !ccCtx.home {
		if late, err = p.st.LatestLateRequests(ctx, c.ID); err != nil {
			return views.ClubCompetition{}, err
		}
	}
	has := map[string]bool{} // by member and discipline: a member may have withdrawn one of several
	for _, e := range mine {
		has[e.MemberID+"/"+e.Discipline] = true
		row, needsSend := p.clubEntryRow(ctx, ccCtx, c, cc, now, e, sent, all, removals, waitingPlace, copyOf, copyEvent, late)
		if needsSend {
			cc.ToSend++
		}
		cc.Rows = append(cc.Rows, row)
	}
	// Entries the club sent for members who've since withdrawn or left.
	for _, e := range sent {
		if e.ClubID == club.ID && !has[e.MemberID+"/"+e.Entry.Discipline] {
			row := views.ClubEntryRow{Member: e.Entry.Gymnasts(), Level: e.Entry.Event(), Status: "Withdrawn (still sent)", State: views.Stopped}
			row.List = views.ListRow{Name: row.Member, Values: map[string][]string{"problems": {hasValue(false)}, "sent": {"sent"}}}
			cc.Rows = append(cc.Rows, row)
		}
	}
	cc.Tools = views.ListTools{ID: "entries-" + c.ID, Noun: "entries", Total: len(cc.Rows), Filters: []views.ListFilter{
		hasFilter("problems", "Problems", "Problems or not", "Has problems", "No problems"),
		{Key: "sent", Label: "Sending", Any: "Sent or not", Options: []views.ListOption{{Value: "tosend", Label: "To send"}, {Value: "sent", Label: "Sent"}}},
	}}
	if cc.ApproveCoaches && !ccCtx.home {
		if cc.Coaches, err = p.clubSendCoaches(r, club, c.ID, coaches, ccCtx.quals, members, mine); err != nil {
			return views.ClubCompetition{}, err
		}
	}
	// Offers waiting to be sent count on the home page too.
	if cc.Offers, cc.NoOffer, cc.OffersToSend, err = p.clubOffers(r, base, club, c, members); err != nil {
		return views.ClubCompetition{}, err
	}
	// Taking a member out of it: who has something here, while changes
	// are open (as withdrawing).
	if ccCtx.enter && !ccCtx.home {
		inEntries, inOffers, err := p.st.InCompetition(ctx, club.ID, c.ID)
		if err != nil {
			return views.ClubCompetition{}, err
		}
		for _, m := range members {
			if !inEntries[m.ID] && !inOffers[m.ID] {
				continue
			}
			if !c.ChangesOpen(now) {
				cc.TakeOutClosed = "Changes to entries have closed, so the club can't take anyone out of this competition now: tell the organiser, or remove the member from the club."
				break
			}
			cc.TakeOut = append(cc.TakeOut, views.FlightOption{Value: m.ID, Label: m.Name})
		}
		cc.TakeOutAction = clubCompetitionPath(r.PathValue("token"), c.ID) + "/take-out"
	}
	return cc, nil
}

// coachesSent are a club's coaches sent to a competition that approves them,
// by coach; none where it doesn't.
func (p *competitionPages) coachesSent(ctx context.Context, c store.Competition, clubID string) (map[string]store.SentCoach, error) {
	if !c.Signoff || !c.ApproveCoaches {
		return nil, nil
	}
	return p.st.ClubSentCoaches(ctx, clubID, c.ID)
}

// clubEntryRow builds one member's entry row for a club competition table and
// reports whether the entry still needs to be sent to the competition.
func (p *competitionPages) clubEntryRow(ctx context.Context, ccCtx clubCompetitionCtx, c store.Competition, cc views.ClubCompetition, now time.Time,
	e store.MemberEntry, sent []store.Entry, all []competitions.Entered, removals map[string]store.Entry,
	waitingPlace map[string]int, copyOf, copyEvent map[string]string, late map[string]store.LateRequest) (views.ClubEntryRow, bool) {
	// What can't go any more (changes or new entries have closed) isn't
	// the entry: the competition's copy is.
	e, lost := heldAs(c, e, sent, now, e.MemberName)
	goes := cc.Competition.ChangesOpen // what sending can take
	row := views.ClubEntryRow{Member: e.MemberName, Level: e.Entry.Event(), Status: "Sent", Note: e.Note, Signoff: memberSignoff(c.Competition, e)}
	// Who signs it off, only where no one can: it's the same on every row otherwise.
	if !cc.NoSigner {
		whoSignsOff(&row.Signoff, ccCtx.byID[e.MemberID], ccCtx.coaches, ccCtx.club.CoachesSeeAll, ccCtx.base+"/coaches",
			barredFrom(c, ccCtx.sent, ccCtx.byID[e.MemberID], e.Discipline))
		if row.Signoff.Coaches == "" {
			row.Signoff.Waiting = ""
		}
	}
	if e.Entry.Partner != nil {
		row.Partner, row.Unconfirmed = e.Entry.Partner.Name, !e.PartnerConfirmed
	}
	// The coach's chip opens their row on the club's Coaches page.
	if i := slices.IndexFunc(ccCtx.coaches, func(co store.Coach) bool { return co.Name == e.SignedBy }); e.SignedBy != "" && i >= 0 {
		row.Signoff.Link = ccCtx.base + "/coaches#" + coachAnchor(ccCtx.coaches[i].ID)
	}
	key := e.MemberID + "/" + e.Discipline
	rem, removed := removals[key]
	place := waitingPlace[key]
	state := lost.state(memberState(e, rem, removed, place))
	row.State = stateOfStanding(state)
	row.Unsent, row.PartnerGone = lost.Line, partnerGoneForThem(e.PartnerGone)
	needsSend := false
	switch state {
	case entryRemoved, entryHeld:
		row.Status = removalStatus(rem, e.ChangedSinceSent())
		if rem.Resent {
			row.State = views.InProgress // sent again, waiting for the organiser
		}
		if rem.ForClub() && rem.RemovalNote != "" {
			row.Note = strings.TrimSpace(row.Note + " " + rem.RemovalNote)
		}
		if rem.Removal == store.Held && e.ChangedSinceSent() && !rem.Resent && goes {
			needsSend = true
		}
	case entryNotSent:
		row.Status = "Not sent"
		needsSend = goes
	case entryUnsent:
		row.Status = "Not sent, not in the competition"
	case entryWaiting:
		row.Status = "Waiting list, " + waitingWord(place)
	case entryChanged:
		row.Status = "Changed since sent"
		needsSend = goes
	case entryChecked:
		row.Status = "Checked"
	}
	row.Problems = len(memberProblems(c.Competition, e, sent, all))
	if checked, err := c.Check(e.Entry); err == nil {
		if competitions.VideoMissing(e.Entry, c.VideoNeeds(checked)) {
			row.Video = "missing"
		}
	}
	if row.Video == "" && e.VideoReview == store.VideoMore && !e.ChangedSinceSent() {
		row.Video, row.Note = "need more", strings.TrimSpace(row.Note+" "+e.VideoNote)
	}
	if cc.Competition.ChangesOpen && ccCtx.enter && !lost.Never {
		row.Edit = ccCtx.base + "/members/" + e.MemberID + "/competitions/" + c.ID + "?discipline=" + e.Discipline
	}
	lateURL := ccCtx.base + "/members/" + e.MemberID + "/competitions/" + c.ID + "/late?discipline=" + url.QueryEscape(e.Discipline)
	if id := copyOf[key]; id != "" && !ccCtx.home {
		if lr, ok := late[id]; ok {
			row.Late = p.lateStatus(ctx, c, lr)
		}
		if (lateOpen(c, now) || row.Late.Text != "") && ccCtx.enter {
			row.LateAsk = lateURL
		}
	}
	// Asked to enter late: where it stands, and the way to its replies.
	if state == entryAsked && !ccCtx.home {
		if lr, ok := late[rem.ID]; ok {
			row.Late = p.lateStatus(ctx, c, lr)
		}
		row.Status = "Asked to enter late"
		if ccCtx.enter {
			row.LateAsk = lateURL
		}
	}
	if lost.Never && ccCtx.enter && !ccCtx.home && lateNewOpen(c, now) {
		row.AskLate = strings.TrimSuffix(lateURL, "?discipline="+url.QueryEscape(e.Discipline))
		row.Discipline = e.Discipline
	}
	// Its flight, while it's still at the level sent: changed to another,
	// the old flight isn't theirs to go to.
	if at := placement(c, copyOf[key]); at != nil && copyEvent[key] == e.Entry.Event() {
		// The level is in its own column: the line needn't repeat it.
		row.Flight = strings.TrimPrefix(fmt.Sprintf("%s · %s · warm-up %s · competing %s", at.Part, at.Panel, at.Time, at.Competing), " · ")
	}
	row.List = views.ListRow{Name: row.Member, Values: map[string][]string{"problems": {hasValue(row.Problems > 0)}, "sent": {sentValue(needsSend)}}}
	return row, needsSend
}

// sentValue is an entry row's value for the Sending filter: "tosend" for one
// Send new and changed sends.
func sentValue(toSend bool) string {
	if toSend {
		return "tosend"
	}
	return "sent"
}

// send sends the club's entries for a competition: which=changed sends those
// never sent or changed since, which=all sends everyone's again.
func (p *competitionPages) send(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	compID := r.PathValue("id")
	var members []string
	var changed map[store.SentEntry]bool // the entries new or changed, as the button counted them; nil for all
	if r.FormValue("which") != "all" {
		mine, err := p.st.ClubEntries(r.Context(), club.ID, compID)
		if err != nil {
			failed(w, r, err)
			return
		}
		members, changed = []string{}, map[store.SentEntry]bool{}
		for _, e := range mine {
			if !e.Sent() || e.ChangedSinceSent() {
				changed[store.SentEntry{MemberID: e.MemberID, Discipline: e.Discipline}] = true
				if !slices.Contains(members, e.MemberID) {
					members = append(members, e.MemberID)
				}
			}
		}
	}
	c, err := p.st.Competition(r.Context(), compID)
	if err != nil {
		failed(w, r, err)
		return
	}
	// Members' late requests go to the organiser with it (while changes are
	// closed, they're all it sends).
	late, err := p.st.SendLateRequests(r.Context(), club.ID, compID)
	if err != nil {
		failed(w, r, err)
		return
	}
	lateSent := ""
	if late > 0 {
		lateSent = " " + views.Count(late, "late request", "late requests") + " went to the organiser."
	}
	if !c.ChangesOpen(p.now()) {
		if late == 0 {
			refuse(w, r, clubCompetitionPath(r.PathValue("token"), compID), "Nothing to send; nothing was changed.")
			return
		}
		seeOther(w, r, clubCompetitionPath(r.PathValue("token"), compID), "Sent."+lateSent)
		return
	}
	// Offers go with the entries: counted before, as they stand now.
	offers, err := p.offersToSend(r.Context(), club.ID, compID)
	if err != nil {
		failed(w, r, err)
		return
	}
	came := p.notify.movingIn(r.Context(), compID, cameFree)
	result, err := p.st.Send(r.Context(), club.ID, compID, members)
	if err != nil {
		failed(w, r, err)
		return
	}
	came(r.Context())
	// Their other entries go again with them, as they are: the notice counts
	// the new and changed, as the button did, of what Send did.
	counted := func(of []store.SentEntry) int {
		if changed == nil {
			return len(of)
		}
		return len(slices.DeleteFunc(slices.Clone(of), func(e store.SentEntry) bool { return !changed[e] }))
	}
	n := counted(result.Sent)
	var sentWhat []string
	if n > 0 || offers == 0 {
		sentWhat = append(sentWhat, views.Count(n, "entry", "entries"))
	}
	if offers > 0 {
		sentWhat = append(sentWhat, views.Count(offers, "offer to judge or help", "offers to judge or help"))
	}
	if changed != nil && n == 0 && offers == 0 && late == 0 {
		noteRefused(w) // nothing went, so nothing to record
	}
	notice := fmt.Sprintf("Sent %s to %s.", strings.Join(sentWhat, " and "), c.Name)
	// What it left out, and why.
	if left := counted(result.Closed); left > 0 {
		notice += fmt.Sprintf(" %d %s sent: entries have closed for new entries.", left, map[bool]string{true: "wasn't", false: "weren't"}[left == 1])
	}
	if left := counted(result.Removed); left > 0 {
		notice += fmt.Sprintf(" %d %s removed by the organiser, so %s sent.", left, map[bool]string{true: "was", false: "were"}[left == 1], map[bool]string{true: "it wasn't", false: "they weren't"}[left == 1])
	}
	seeOther(w, r, clubCompetitionPath(r.PathValue("token"), compID), notice+lateSent)
}

// memberOfClub is the member and competition a comp sec's member entry URL
// names, checking the member is the club's and the club is entered.
func (p *competitionPages) memberOfClub(w http.ResponseWriter, r *http.Request, club store.Club) (store.Member, store.Competition, bool) {
	m, err := p.st.Member(r.Context(), club.ID, r.PathValue("member"))
	if err != nil {
		failed(w, r, err)
		return m, store.Competition{}, false
	}
	c, ok := p.enteredCompetition(w, r, club.ID)
	return m, c, ok
}

// enteredCompetition is the competition in the URL, if the club is entered in it.
func (p *competitionPages) enteredCompetition(w http.ResponseWriter, r *http.Request, clubID string) (store.Competition, bool) {
	id := r.PathValue("id")
	if in, err := p.st.ClubEntered(r.Context(), clubID, id); err != nil || !in {
		failed(w, r, cmpErr(err, store.ErrNotFound))
		return store.Competition{}, false
	}
	c, err := p.st.Competition(r.Context(), id)
	if err != nil {
		failed(w, r, err)
		return c, false
	}
	feedbackAbout(r, c)
	return c, true
}

// cmpErr is err, or fallback when there's none.
func cmpErr(err, fallback error) error {
	if err != nil {
		return err
	}
	return fallback
}

// memberEntry is a member's entry for a competition, if they have one.
// memberEntry is a member's entry for a competition, in the discipline the
// request names (discipline), if they have one.
func (p *competitionPages) memberEntry(r *http.Request, memberID, competitionID string) (*store.MemberEntry, error) {
	entries, err := p.st.MemberEntries(r.Context(), memberID)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.CompetitionID == competitionID && e.Discipline == r.FormValue("discipline") {
			return &e, nil
		}
	}
	return nil, nil
}

func (p *competitionPages) editMemberEntry(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	m, c, ok := p.memberOfClub(w, r, club)
	if !ok {
		return
	}
	existing, err := p.memberEntry(r, m.ID, c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	if newClosed(c, existing, p.now()) {
		failed(w, r, store.ErrClosed)
		return
	}
	start := competitions.Entry{Gymnast: m.Name, Discipline: r.FormValue("discipline")}
	if existing != nil {
		start = existing.Entry
	}
	p.renderMemberEdit(w, r, club, m, c, existing, start, nil)
}

func (p *competitionPages) renderMemberEdit(w http.ResponseWriter, r *http.Request, club store.Club, m store.Member, c store.Competition, existing *store.MemberEntry, form competitions.Entry, problems []string) {
	page := views.ClubEntryEdit{
		Back: clubCompetitionPath(r.PathValue("token"), c.ID), Club: club.Name, Member: m.Name, Competition: summary(c, p.now()),
		Menu: clubCompetitionMenu(r, c, clubCompEntries), Form: entryForm(c.Competition, form, r.URL.Path, "Save"),
	}
	page.Form.Member, page.Form.Problems, page.Form.Whose = true, problems, m.Name+"'s"
	page.Notice = r.URL.Query().Get("notice")
	if page.Form.Synchro {
		members, err := p.st.Members(r.Context(), club.ID)
		if err != nil {
			failed(w, r, err)
			return
		}
		for _, other := range members {
			if other.ID != m.ID {
				page.Form.Partners = append(page.Form.Partners, other.Name)
			}
		}
		page.Form.Club = club.Name
	}
	kept, err := p.keptForEntry(r, m.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	page.Form.Kept, page.Form.KeptOn = kept, "their page"
	if existing != nil {
		shown, err := card(c.Competition, existing.Entry, club.Name)
		if err != nil {
			failed(w, r, err)
			return
		}
		signoff := memberSignoff(c.Competition, *existing)
		if signoff.Required {
			coaches, err := p.st.Coaches(r.Context(), club.ID)
			if err != nil {
				failed(w, r, err)
				return
			}
			sent, err := p.coachesSent(r.Context(), c, club.ID)
			if err != nil {
				failed(w, r, err)
				return
			}
			whoSignsOff(&signoff, m, coaches, club.CoachesSeeAll, clubCoachesPath(r.PathValue("token")), barredFrom(c, sent, m, existing.Discipline))
		}
		shown.Signoff = signoff
		page.Card = &shown
		if c.ChangesOpen(p.now()) {
			page.Withdraw = r.URL.Path + "/withdraw"
		}
		if existing.Entry.Partner != nil {
			page.Partner = &views.PartnerView{Name: existing.Entry.Partner.Name, Link: origin(r) + partnerPath(existing.PartnerLink), Confirmed: existing.PartnerConfirmed}
		}
	}
	if len(problems) > 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
	}
	render(w, r, views.ClubEntryEditPage(page))
}

// withdrawForMember is the comp sec withdrawing a member's entry, as the
// member can.
func (p *competitionPages) withdrawForMember(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	m, c, ok := p.memberOfClub(w, r, club)
	if !ok {
		return
	}
	back := clubCompetitionPath(r.PathValue("token"), c.ID)
	if r.FormValue("confirm") != "1" {
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}
	came := p.notify.moving(r.Context(), c, cameFree)
	if err := p.st.WithdrawMemberEntry(r.Context(), m.ID, c.ID, r.FormValue("discipline")); err != nil {
		failed(w, r, err)
		return
	}
	came(r.Context())
	seeOther(w, r, back, "Withdrew "+m.Name+"'s entry. If it was sent, it stays with the competition until you send again.")
}

func (p *competitionPages) saveMemberEntryForMember(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	m, c, ok := p.memberOfClub(w, r, club)
	if !ok {
		return
	}
	existing, err := p.memberEntry(r, m.ID, c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	if newClosed(c, existing, p.now()) {
		failed(w, r, store.ErrClosed)
		return
	}
	e, problems := postedEntry(r, c.Competition, m.Name)
	if len(problems) > 0 {
		noteRefused(w)
		p.renderMemberEdit(w, r, club, m, c, existing, e, problems)
		return
	}
	if err := p.st.SaveMemberEntry(r.Context(), m.ID, c.ID, e); err != nil {
		failed(w, r, err)
		return
	}
	notice := fmt.Sprintf("Saved %s's entry for %s. Send it when you're ready.", m.Name, c.Name)
	seeOther(w, r, clubCompetitionPath(r.PathValue("token"), c.ID), notice)
}

func (p *competitionPages) newMemberLink(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	m, err := p.st.Member(r.Context(), club.ID, r.PathValue("member"))
	if err != nil {
		failed(w, r, err)
		return
	}
	if p.askClub(w, r, club, clubMembers, views.Ask{
		Title:  "Make a new link for " + m.Name + "?",
		Text:   "Their old link stops working at once, wherever it's saved: in their browser, on their phone's home screen or in their bookmarks. Their entries, routines and skills stay. You see the new link once, here, to send them.",
		Button: "Make a new link", Back: clubMembersPath(r.PathValue("token")) + "#" + views.MemberAnchor(m.ID),
	}) {
		return
	}
	token, err := p.st.ReplaceMemberLink(r.Context(), club.ID, m.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	// Shown on this response only: it isn't kept, so it can't go in a redirect's URL.
	p.renderClub(w, r, club, clubMembers, &views.MemberLink{Name: m.Name, Link: origin(r) + memberPath(token)})
}

func (p *competitionPages) removeMember(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	m, err := p.st.Member(r.Context(), club.ID, r.PathValue("member"))
	if err != nil {
		failed(w, r, err)
		return
	}
	text := "Their entries go with them, and their link stops working. Entries the club has sent already stay with each competition's organiser, marked removed by the club, and aren't in it any more. Their offers to judge or help are taken back too."
	if lines, err := p.removalCosts(r, m.ID, ""); err != nil {
		failed(w, r, err)
		return
	} else if len(lines) > 0 {
		text += " " + strings.Join(lines, " ")
	}
	if p.askClub(w, r, club, clubMembers, views.Ask{
		Remove: true, // takes something away: red
		Title:  "Remove " + m.Name + "?",
		Text:   text,
		Button: "Remove " + m.Name, Back: clubMembersPath(r.PathValue("token")) + "#" + views.MemberAnchor(m.ID),
	}) {
		return
	}
	// Every competition holding a copy of their entries has a place free.
	var came []func(context.Context)
	if sent, err := p.st.MemberSent(r.Context(), m.ID); err == nil {
		seen := map[string]bool{}
		for _, e := range sent {
			if !seen[e.CompetitionID] {
				seen[e.CompetitionID] = true
				came = append(came, p.notify.movingIn(r.Context(), e.CompetitionID, cameFree))
			}
		}
	}
	if err := p.st.RemoveMember(r.Context(), club.ID, m.ID, clubLinkOf(r).Who()); err != nil {
		failed(w, r, err)
		return
	}
	for _, done := range came {
		done(r.Context())
	}
	seeOther(w, r, clubMembersPath(r.PathValue("token")), "Removed "+m.Name+".")
}

func (p *competitionPages) replaceClubLink(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	if p.askClub(w, r, club, clubSettings, views.Ask{
		Title:  "Replace the club admin link?",
		Text:   "The old one stops working at once, for everyone who has it, wherever it's saved: in browsers, on home screens, in bookmarks or in a chat. The new one is saved in this browser; send it to anyone else who should have it. Links with a role keep working.",
		Button: "Replace the club admin link", Back: clubSettingsPath(r.PathValue("token")),
	}) {
		return
	}
	admin, err := p.st.ReplaceClubAdmin(r.Context(), club.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	http.Redirect(w, r, clubPath(admin)+"?new=replaced", http.StatusSeeOther)
}

func (p *competitionPages) deleteClub(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	if !deleteTyped(r) {
		http.Redirect(w, r, clubSettingsPath(r.PathValue("token"))+"?notice="+url.QueryEscape("Type delete in the box to delete the club; nothing was deleted."), http.StatusSeeOther)
		return
	}
	// Every competition the club entered has places free.
	var came []func(context.Context)
	if comps, err := p.st.ClubCompetitions(r.Context(), club.ID); err == nil {
		for _, c := range comps {
			came = append(came, p.notify.moving(r.Context(), c, cameFree))
		}
	}
	if err := p.st.DeleteClub(r.Context(), club.ID, clubLinkOf(r).Who()); err != nil {
		failed(w, r, err)
		return
	}
	for _, done := range came {
		done(r.Context())
	}
	message(w, r, http.StatusOK, "Club deleted", club.Name+", its members and their entries have been deleted. Entries and coaches already sent stay with each competition's organiser, marked removed by the club.")
}

// takeOut takes one of the club's members out of a competition (member),
// staying in the club: what=entries, offer (to judge or help) or both;
// asking first, with what it costs after entries close.
func (p *competitionPages) takeOut(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	c, ok := p.enteredCompetition(w, r, club.ID)
	if !ok {
		return
	}
	back := clubCompetitionPath(r.PathValue("token"), c.ID)
	m, err := p.st.Member(r.Context(), club.ID, r.FormValue("member"))
	if err != nil {
		failed(w, r, err)
		return
	}
	what := r.FormValue("what")
	entries, offer := what == "entries" || what == "both", what == "offer" || what == "both"
	inEntries, inOffers, err := p.st.InCompetition(r.Context(), club.ID, c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	switch {
	case !entries && !offer:
		refuse(w, r, back, "Choose what to take "+m.Name+" out of. Nothing was changed.")
		return
	case !c.ChangesOpen(p.now()):
		refuse(w, r, back, "Changes to entries for "+c.Name+" have closed, so "+m.Name+" can't be taken out now: tell the organiser, or remove them from the club. Nothing was changed.")
		return
	case (entries && !offer && !inEntries[m.ID]) || (offer && !entries && !inOffers[m.ID]) || (!inEntries[m.ID] && !inOffers[m.ID]):
		refuse(w, r, back, m.Name+" has nothing of that here to take out. Nothing was changed.")
		return
	}
	if !asked(r) {
		var parts []string
		if entries {
			parts = append(parts, "Their entries at "+c.Name+" come out: those the club sent stay with the organiser, marked removed by the club, and any not sent go.")
			if lines, err := p.removalCosts(r, m.ID, c.ID); err != nil {
				failed(w, r, err)
				return
			} else {
				parts = append(parts, lines...)
			}
		}
		if offer {
			parts = append(parts, "Their offer to judge or help comes out: the organiser sees it taken back by the club, and they're taken off any seats on the timetable.")
		}
		parts = append(parts, m.Name+" stays in the club, and can be entered again, or offer again, while changes are open.")
		button := map[string]string{"entries": "Take out their entries", "offer": "Take out their offer", "both": "Take out both"}[what]
		noteAsked(w)
		p.renderClubCompetitionWith(w, r, clubCompEntries, inPlace(r, views.Ask{
			Remove: true,
			Title:  "Take " + m.Name + " out of " + c.Name + "?",
			Text:   strings.Join(parts, " "),
			Button: button, Back: back,
		}))
		return
	}
	came := p.notify.moving(r.Context(), c, cameFree)
	if err := p.st.TakeOut(r.Context(), club.ID, m.ID, c.ID, entries, offer, clubLinkOf(r).Who()); err != nil {
		failed(w, r, err)
		return
	}
	came(r.Context())
	notice := map[string]string{"entries": "Took " + m.Name + "'s entries out of " + c.Name + ".", "offer": "Took " + m.Name + "'s offer to judge or help out of " + c.Name + ".",
		"both": "Took " + m.Name + "'s entries and offer to judge or help out of " + c.Name + "."}[what]
	seeOther(w, r, back, notice)
}

// removalCosts are the lines saying what removing a member, or taking them
// out of one competition (only, its id), costs the club, a competition at a
// time: their entries the club sent to one whose entries have closed, where
// its organiser charges for that.
func (p *competitionPages) removalCosts(r *http.Request, memberID, only string) ([]string, error) {
	sent, err := p.st.MemberSent(r.Context(), memberID)
	if err != nil {
		return nil, err
	}
	var order []string
	byComp := map[string][]store.Entry{}
	for _, e := range sent {
		if only != "" && e.CompetitionID != only {
			continue
		}
		if _, ok := byComp[e.CompetitionID]; !ok {
			order = append(order, e.CompetitionID)
		}
		byComp[e.CompetitionID] = append(byComp[e.CompetitionID], e)
	}
	now := p.now()
	var out []string
	for _, id := range order {
		c, err := p.st.Competition(r.Context(), id)
		if errors.Is(err, store.ErrDeleted) {
			continue // deleted by its organiser: nobody is charged for it
		}
		if err != nil {
			return nil, err
		}
		if !c.Live(now) || c.Open(now) {
			continue // not closed: removing them costs nothing
		}
		total, each := 0, -1
		for _, e := range byComp[id] {
			cost := c.Fees.RemovedCost(e.Entry.Discipline)
			total += cost
			if each == -1 || each == cost {
				each = cost
			} else {
				each = -2 // they differ
			}
		}
		if total == 0 {
			continue
		}
		n := len(byComp[id])
		entries := "Their entry"
		if n > 1 {
			entries = fmt.Sprintf("Their %d entries", n)
		}
		switch {
		case n == 1:
			out = append(out, fmt.Sprintf("%s at %s was sent and entries have closed: the organiser charges %s for it.", entries, c.Name, c.Fees.Money(total)))
		case each >= 0:
			out = append(out, fmt.Sprintf("%s at %s were sent and entries have closed: the organiser charges %s for each.", entries, c.Name, c.Fees.Money(each)))
		default:
			out = append(out, fmt.Sprintf("%s at %s were sent and entries have closed: the organiser charges %s for them.", entries, c.Name, c.Fees.Money(total)))
		}
	}
	return out, nil
}

// --- Entering a club in a competition ---

func (p *competitionPages) clubLinkCompetition(w http.ResponseWriter, r *http.Request) (store.Competition, bool) {
	c, err := p.st.CompetitionByClubLink(r.Context(), r.PathValue("token"))
	if err != nil {
		failed(w, r, err)
		return c, false
	}
	feedbackAbout(r, c)
	return c, true
}

func (p *competitionPages) clubLink(w http.ResponseWriter, r *http.Request) {
	c, ok := p.clubLinkCompetition(w, r)
	if !ok {
		return
	}
	render(w, r, views.ClubLink(p.clubLinkPage(r, c)))
}

// clubLinkPage is the club link's page for c.
func (p *competitionPages) clubLinkPage(r *http.Request, c store.Competition) views.ClubLinkPage {
	return views.ClubLinkPage{Competition: summary(c, p.now()), Action: r.URL.Path, NewClub: r.URL.Path + "/new", Closed: !p.now().Before(c.Deadline), Late: lateNewOpen(c, p.now())}
}

// enterClub enters the club whose link is posted (clubAdmin: the link, or
// just its token) in the competition: the club admin's, or one whose role
// can enter and change entries (ADR 0015). Once entries have closed a club
// is entered only where its members can still ask to enter late; one entered
// already goes to its page as before.
func (p *competitionPages) enterClub(w http.ResponseWriter, r *http.Request) {
	c, ok := p.clubLinkCompetition(w, r)
	if !ok {
		return
	}
	token := strings.TrimSpace(r.FormValue("clubAdmin"))
	if i := strings.LastIndex(token, "/clubs/admin/"); i >= 0 {
		token = token[i+len("/clubs/admin/"):]
	}
	token, _, _ = strings.Cut(token, "?")
	club, link, err := p.st.ClubByLink(r.Context(), token)
	problem := ""
	switch {
	case err != nil:
		problem = "That isn't a club's admin link. Copy it from your club's page, or create the club first."
	case !link.Can(store.ClubEnter):
		problem = "That link's role can't enter the club in competitions. Use the club admin link, or ask your club admin."
	}
	page := p.clubLinkPage(r, c)
	if problem == "" && page.Closed {
		entered, err := p.st.ClubEntered(r.Context(), club.ID, c.ID)
		switch {
		case err != nil:
			failed(w, r, err)
			return
		case entered:
			seeOther(w, r, clubCompetitionPath(token, c.ID), club.Name+" is entered in "+c.Name+" already.")
			return
		case !page.Late:
			problem = "Entries for " + c.Name + " have closed, so " + club.Name + " can't be entered. Ask the organiser if you still want to."
		}
	}
	if problem != "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		page.Problems = []string{problem}
		render(w, r, views.ClubLink(page))
		return
	}
	if err := p.st.AttachClub(r.Context(), club.ID, c.ID); err != nil {
		failed(w, r, err)
		return
	}
	next := "Members can now add their entries."
	switch {
	case page.Closed:
		next = "Entries have closed, so members can only ask the organiser to enter late."
	case page.Competition.Opens != "":
		next = "Members can add their entries once it opens, on " + page.Competition.Opens + "."
	case !page.Competition.Live:
		next = "Members can add their entries once the organiser opens it."
	}
	seeOther(w, r, clubCompetitionPath(token, c.ID), club.Name+" is entered in "+c.Name+". "+next)
}

// --- Members ---

func (p *competitionPages) joinClub(w http.ResponseWriter, r *http.Request) (store.Club, bool) {
	c, err := p.st.ClubByJoinLink(r.Context(), r.PathValue("token"))
	if err != nil {
		failed(w, r, err)
		return c, false
	}
	return c, true
}

func (p *competitionPages) joinForm(w http.ResponseWriter, r *http.Request) {
	club, ok := p.joinClub(w, r)
	if !ok {
		return
	}
	render(w, r, views.ClubJoin(views.JoinPage{Club: club.Name, ClubTag: clubTag(club.ID)}))
}

// clubTag and memberTag say which club or member a saved link is for, so the
// join page can tell this browser already has a page at the club, and a
// replaced link from another person's of the same name. They're one-way:
// the id itself isn't given out.
func clubTag(id string) string   { return tag("club", id) }
func memberTag(id string) string { return tag("member", id) }

func tag(kind, id string) string {
	sum := sha256.Sum256([]byte(kind + ":" + id))
	return hex.EncodeToString(sum[:8])
}

func (p *competitionPages) join(w http.ResponseWriter, r *http.Request) {
	club, ok := p.joinClub(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if err := competitions.CheckName("member", name); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		render(w, r, views.ClubJoin(views.JoinPage{Club: club.Name, ClubTag: clubTag(club.ID), Name: name, Problems: sentences(err)}))
		return
	}
	if !p.joinLimiter.allow(clientIP(r), p.now()) {
		message(w, r, http.StatusTooManyRequests, "Too many joins", "This address has joined clubs many times in the last hour. Please try again later.")
		return
	}
	// A name the club has might be the same person back again (the join link
	// is still in the chat): ask first, saying nothing more about them.
	if !asked(r) {
		members, err := p.st.Members(r.Context(), club.ID)
		if err != nil {
			failed(w, r, err)
			return
		}
		if i := slices.IndexFunc(members, func(m store.Member) bool { return competitions.SameName(m.Name, name) }); i >= 0 {
			noteAsked(w)
			page := views.JoinPage{Club: club.Name, ClubTag: clubTag(club.ID), Name: name}
			page.Ask = inPlace(r, views.Ask{
				Title:  "The club already has someone called " + members[i].Name,
				Text:   "It may be you: open your own page, or ask the competition secretary for a new link. Or it may be a different person with the same name: join anyway.",
				Button: "Join anyway", Back: r.URL.Path,
			})
			render(w, r, views.ClubJoin(page))
			return
		}
	}
	_, token, err := p.st.Join(r.Context(), club.ID, name)
	if err != nil {
		if errors.Is(err, store.ErrLimit) {
			message(w, r, http.StatusConflict, "Club full", club.Name+" has as many members as it can take.")
			return
		}
		failed(w, r, err)
		return
	}
	http.Redirect(w, r, memberPath(token)+"?new=joined", http.StatusSeeOther)
}

// member is the member a personal link belongs to, and their club.
func (p *competitionPages) member(w http.ResponseWriter, r *http.Request) (store.Member, bool) {
	m, err := p.st.MemberByLink(r.Context(), r.PathValue("token"))
	if err != nil {
		failed(w, r, err)
		return m, false
	}
	return m, true
}

// memberHome is a member's default page: the competitions their club is in.
func (p *competitionPages) memberHome(w http.ResponseWriter, r *http.Request) {
	m, ok := p.member(w, r)
	if !ok {
		return
	}
	page, entries, ok := p.memberPage(w, r, m, memberCompetitions)
	if !ok {
		return
	}
	comps, err := p.st.ClubCompetitions(r.Context(), m.ClubID)
	if err != nil {
		failed(w, r, err)
		return
	}
	if page.Deleted, err = p.deletedLines(r.Context(), m.ClubID, func(id string) string { return memberPath(r.PathValue("token")) + "/competitions/" + id }); err != nil {
		failed(w, r, err)
		return
	}
	seen := p.seenFor(r)
	for _, c := range comps {
		mc, err := p.memberCompetitionView(r, m, page.Club, c, entries, seen, "", nil, nil, nil)
		if err != nil {
			failed(w, r, err)
			return
		}
		page.Competitions = append(page.Competitions, mc)
	}
	pairs, err := p.st.MemberPairEntries(r.Context(), m.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	if page.Pairs, err = seen.pairViews(pairs, nil); err != nil {
		failed(w, r, err)
		return
	}
	render(w, r, views.MemberHome(page))
}

// memberDetails is a member's details: their personal link and their coach.
func (p *competitionPages) memberDetails(w http.ResponseWriter, r *http.Request) {
	m, ok := p.member(w, r)
	if !ok {
		return
	}
	page, _, ok := p.memberPage(w, r, m, memberDetails)
	if !ok {
		return
	}
	coaches, err := p.st.Coaches(r.Context(), m.ClubID)
	if err != nil {
		failed(w, r, err)
		return
	}
	for _, c := range coaches {
		page.Coaches = append(page.Coaches, views.CoachOption{ID: c.ID, Name: c.Name})
	}
	if page.Other, err = p.otherLinks(r, memberPath(r.PathValue("token"))); err != nil {
		failed(w, r, err)
		return
	}
	render(w, r, views.MemberDetails(page))
}

// memberCompetitionPage is a member's page for one competition: its facts,
// each discipline's entry and what they offer. The discipline in the request
// (discipline) is shown open, for the page a save or a withdrawal returns to.
func (p *competitionPages) memberCompetitionPage(w http.ResponseWriter, r *http.Request) {
	m, ok := p.member(w, r)
	if !ok {
		return
	}
	c, ok := p.memberCompetition(w, r, m)
	if !ok {
		return
	}
	p.renderMemberCompetition(w, r, m, c, "", nil, nil)
}

// memberPage is the part of a member's page that every tab has: who they are,
// the menu and what just happened. It also gives their entries.
func (p *competitionPages) memberPage(w http.ResponseWriter, r *http.Request, m store.Member, tab string) (views.MemberPage, []store.MemberEntry, bool) {
	club, err := p.memberClub(r, m)
	if err != nil {
		failed(w, r, err)
		return views.MemberPage{}, nil, false
	}
	entries, err := p.st.MemberEntries(r.Context(), m.ID)
	if err != nil {
		failed(w, r, err)
		return views.MemberPage{}, nil, false
	}
	token := r.PathValue("token")
	path := memberPath(token)
	page := views.MemberPage{
		Club: club, ClubTag: clubTag(m.ClubID), Who: memberTag(m.ID), Member: m.Name, Link: origin(r) + path, New: r.URL.Query().Get("new") == "joined", Notice: r.URL.Query().Get("notice"),
		CoachID: m.CoachID, CoachAction: path + "/coach", Home: path, Menu: memberMenu(token, tab),
	}
	if store.IsVia(token) {
		page.Link = "" // opened through another of their links, which is the one to keep
	}
	return page, entries, true
}

// renderMemberCompetition shows a member their page for a competition. A form
// just posted with problems (for failedID: the competition's id and the
// discipline, as "<id>/<discipline>") is shown open, as posted.
func (p *competitionPages) renderMemberCompetition(w http.ResponseWriter, r *http.Request, m store.Member, c store.Competition, failedID string, posted *competitions.Entry, problems []string) {
	page, entries, ok := p.memberPage(w, r, m, memberCompetitions)
	if !ok {
		return
	}
	var open map[string]bool
	if q := r.URL.Query(); q.Has("discipline") {
		open = map[string]bool{q.Get("discipline"): true}
	}
	mc, err := p.memberCompetitionView(r, m, page.Club, c, entries, p.seenFor(r), failedID, posted, problems, open)
	if err != nil {
		failed(w, r, err)
		return
	}
	page.Competition = &mc
	if len(problems) > 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
	}
	render(w, r, views.MemberCompetitionPage(page))
}

// memberCompetitionView is a member's entries for one competition, and the
// forms to make or change them. The discipline of failedID (see
// renderMemberCompetition) is shown as posted with its problems, and open is
// the disciplines to show open too.
func (p *competitionPages) memberCompetitionView(r *http.Request, m store.Member, club string, c store.Competition, entries []store.MemberEntry,
	seen *competitionsSeen, failedID string, posted *competitions.Entry, problems []string, open map[string]bool) (views.MemberCompetition, error) {
	ctx := r.Context()
	path := memberPath(r.PathValue("token"))
	now := p.now()
	came := p.cameOffWaitingList(ctx, c, now)
	removals, err := p.st.MemberRemovals(ctx, m.ID)
	if err != nil {
		return views.MemberCompetition{}, err
	}
	kept, err := p.keptForEntry(r, m.ID)
	if err != nil {
		return views.MemberCompetition{}, err
	}
	own := memberCompetitionPath(r.PathValue("token"), c.ID)
	mc := views.MemberCompetition{ID: c.ID, Page: own, Competition: summary(c, now), Day: dayPath(path, c.ID),
		MyLinks: p.competitionLinks(ctx, c, linksFor{base: own, key: store.MemberKey(m.ID), member: true,
			people: []string{store.MemberKey(m.ID)}, clubs: clubIDs(m.ClubID), tell: memberTeller(m, club)})}
	var sent []store.Entry
	var latestLate map[string]store.LateRequest
	var coaches []store.Coach // who can sign off, read once an entry needs it
	var coachesSent map[string]store.SentCoach
	seeAll := false
	disciplines := c.Disciplines()
	entered := 0
	for _, d := range disciplines {
		ev := views.MemberEvent{
			Discipline: d, Name: competitions.DisciplineName(d), Status: "Not entered", Brief: "Not entered", BriefState: views.NotYet,
			Withdraw: path + "/competitions/" + c.ID + "/withdraw",
		}
		start := competitions.Entry{Gymnast: m.Name, Discipline: d}
		for _, e := range entries {
			if e.CompetitionID != c.ID || e.Discipline != d {
				continue
			}
			entered++
			start = e.Entry
			// What can't be sent any more (changes or new entries have closed)
			// isn't the entry: what the competition holds is.
			if e.Sent() || unsentClosed(c, e, now) {
				if sent == nil {
					if sent, err = p.entriesOf(ctx, c.ID); err != nil {
						return mc, err
					}
				}
			}
			e, lost := heldAs(c, e, sent, now, "You")
			ev.Level = e.Entry.Event()
			ev.Unsent, ev.NoChange, ev.PartnerGone = lost.Line, lost.Never, partnerGoneForThem(e.PartnerGone)
			copyID, place := "", 0
			for _, s := range sent {
				if s.MemberID == m.ID && s.Entry.Discipline == d {
					ev.Placement, copyID, ev.Waiting = placement(c, s.ID), s.ID, waitingText(s, came, now)
					place = s.Waiting
					if latestLate == nil {
						latestLate, _ = p.st.LatestLateRequests(ctx, c.ID)
						if latestLate == nil {
							latestLate = map[string]store.LateRequest{}
						}
					}
					if lr, ok := latestLate[s.ID]; ok {
						ev.Late = p.lateStatus(ctx, c, lr)
					}
					if lateOpen(c, now) || ev.Late.Text != "" {
						ev.LateAsk = path + "/competitions/" + c.ID + "/late?discipline=" + url.QueryEscape(d)
					}
				}
			}
			shown, err := card(c.Competition, e.Entry, club)
			if err != nil {
				return mc, err
			}
			signoff := memberSignoff(c.Competition, e)
			if signoff.Required && coaches == nil {
				if coaches, err = p.st.Coaches(ctx, m.ClubID); err != nil {
					return mc, err
				}
				if seeAll, err = p.st.CoachesSeeAll(ctx, m.ClubID); err != nil {
					return mc, err
				}
				if coachesSent, err = p.coachesSent(ctx, c, m.ClubID); err != nil {
					return mc, err
				}
			}
			whoSignsOff(&signoff, m, coaches, seeAll, "", barredFrom(c, coachesSent, m, d))
			withSignoff(&shown, signoff)
			if warn, err := seen.pairWarning(c.ID, copyID); err != nil {
				return mc, err
			} else if warn != "" {
				shown.Problems = append([]string{warn}, shown.Problems...)
			}
			ev.Card = &shown
			ev.Note, ev.VideoReview, ev.VideoNote = e.Note, e.VideoReview, e.VideoNote
			if e.Entry.Partner != nil {
				ev.Partner = &views.PartnerView{Name: e.Entry.Partner.Name, Link: origin(r) + partnerPath(e.PartnerLink), Confirmed: e.PartnerConfirmed}
			}
			rem, removed := removals[c.ID+"/"+d]
			if removed && rem.ForMember() && rem.RemovalNote != "" {
				ev.Note = strings.TrimSpace(ev.Note + " " + rem.RemovalNote)
			}
			state := lost.state(memberState(e, rem, removed, place))
			lateURL := path + "/competitions/" + c.ID + "/late"
			switch {
			case state == entryAsked:
				ev.Late = p.lateStatusOf(ctx, c, rem.ID)
				ev.LateAsk = lateURL + "?discipline=" + url.QueryEscape(d)
			case lost.Never && lateNewOpen(c, now):
				ev.AskLate = lateURL
			}
			ev.Status = memberStatus(state, rem, e.ChangedSinceSent())
			ev.Brief, ev.BriefState = brief(state, len(shown.Problems), place)
			mc.Problems += len(shown.Problems)
		}
		key := c.ID + "/" + d
		if key == failedID && posted != nil {
			start = *posted
		}
		ev.Form = entryForm(c.Competition, start, path+"/competitions/"+c.ID, "Save")
		ev.Form.Member, ev.Form.Key = true, "-"+c.ID+"-"+d
		if ev.Card == nil && lateNewOpen(c, now) {
			ev.AskLate = path + "/competitions/" + c.ID + "/late" // nothing saved: the form there
		}
		ev.Form.Kept, ev.Form.KeptOn = kept, "your page"
		if key == failedID {
			ev.Form.Problems = problems
		}
		// Open what needs doing: a form with problems, or the discipline just saved.
		ev.Open = key == failedID || open[d]
		mc.Events = append(mc.Events, ev)
	}
	mc.Status = views.Count(entered, "entry", "entries")
	if len(disciplines) == 1 {
		mc.Status = mc.Events[0].Status
	}
	offer, err := p.st.MemberOffer(ctx, m.ID, c.ID)
	if err != nil {
		return mc, err
	}
	form := offerForm(c.Competition, offer, path+"/competitions/"+c.ID+"/offer")
	if form.Sent, err = p.memberOfferSent(ctx, m, c, offer); err != nil {
		return mc, err
	}
	form.SentState = offerState(form.Sent)
	if form.Judging, err = p.memberJudging(ctx, c, m, path+"/judging", own, "Your"); err != nil {
		return mc, err
	}
	mc.Offer = &form
	// Those they've entered first, then the others they could.
	yet := func(ev views.MemberEvent) int {
		if ev.Card == nil {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(mc.Events, func(a, b views.MemberEvent) int { return yet(a) - yet(b) })
	if entered > 0 {
		return mc, nil
	}
	mc.ChangeUntil = changeUntil(c.ChangesClose())
	// My competition is for someone in it: entered, a pair's partner, on a
	// panel, or offering to judge or help.
	pairs, err := p.st.MemberPairEntries(ctx, m.ID)
	if err != nil {
		return mc, err
	}
	if form.Summary == "" && len(mc.Duties) == 0 && !slices.ContainsFunc(pairs, func(e store.PairEntry) bool { return e.CompetitionID == c.ID }) {
		mc.Day = ""
	}
	return mc, nil
}

// changeUntil is when entries can be changed until, as the card for someone
// yet to enter says it: the day, and the time if it isn't the end of it.
func changeUntil(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	t = t.In(local)
	if t.Hour() == 23 && t.Minute() == 59 {
		return t.Format("2 January")
	}
	return t.Format("2 January, 15:04")
}

// memberClub is the name of a member's club.
func (p *competitionPages) memberClub(r *http.Request, m store.Member) (string, error) {
	return p.st.ClubName(r.Context(), m.ClubID)
}

// memberCompetition is the competition in the URL, if the member's club is entered.
func (p *competitionPages) memberCompetition(w http.ResponseWriter, r *http.Request, m store.Member) (store.Competition, bool) {
	return p.enteredCompetition(w, r, m.ClubID)
}

func (p *competitionPages) saveOwnMemberEntry(w http.ResponseWriter, r *http.Request) {
	m, ok := p.member(w, r)
	if !ok {
		return
	}
	c, ok := p.memberCompetition(w, r, m)
	if !ok {
		return
	}
	existing, err := p.memberEntry(r, m.ID, c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	if newClosed(c, existing, p.now()) {
		failed(w, r, store.ErrClosed)
		return
	}
	e, problems := postedEntry(r, c.Competition, m.Name)
	if len(problems) > 0 {
		p.renderMemberCompetition(w, r, m, c, c.ID+"/"+e.Discipline, &e, problems)
		return
	}
	if err := p.st.SaveMemberEntry(r.Context(), m.ID, c.ID, e); err != nil {
		failed(w, r, err)
		return
	}
	notice := "Entry saved for " + c.Name + ". Your club's competition secretary sends it to the competition."
	// Where the club lets its members send their own (and the competition
	// takes them), it goes now: a new entry, or a change to one sent.
	if club, err := p.st.ClubByID(r.Context(), m.ClubID); err == nil {
		ms, sent := memberSends(club, c), existing != nil && existing.Sent()
		if (!sent && ms.Entries || sent && ms.Changes) && c.ChangesOpen(p.now()) {
			came := p.notify.moving(r.Context(), c, cameFree)
			result, err := p.st.SendOwn(r.Context(), club.ID, c.ID, m.ID, e.Discipline)
			if err != nil {
				failed(w, r, err)
				return
			}
			came(r.Context())
			if slices.Contains(result.Sent, store.SentEntry{MemberID: m.ID, Discipline: e.Discipline}) {
				notice = "Entry saved and sent to " + c.Name + "."
				what := "Sent their entry to " + c.Name + ": " + e.Gymnasts() + " · " + e.Event()
				if sent {
					what = "Sent a change to " + c.Name + ": " + e.Gymnasts() + " · " + e.Event()
				}
				if err := p.st.RecordClub(r.Context(), club.ID, m.Name, what+" (sent themselves)"); err != nil {
					log.Printf("Club history: %s: %v", club.ID, err)
				}
			}
		}
	}
	seeOther(w, r, memberCompetitionPath(r.PathValue("token"), c.ID)+"?discipline="+url.QueryEscape(e.Discipline), notice)
}

func (p *competitionPages) withdrawMemberEntry(w http.ResponseWriter, r *http.Request) {
	m, ok := p.member(w, r)
	if !ok {
		return
	}
	c, ok := p.memberCompetition(w, r, m)
	if !ok {
		return
	}
	back := memberCompetitionPath(r.PathValue("token"), c.ID)
	if r.FormValue("confirm") != "1" {
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}
	came := p.notify.moving(r.Context(), c, cameFree)
	if err := p.st.WithdrawMemberEntry(r.Context(), m.ID, c.ID, r.FormValue("discipline")); err != nil {
		failed(w, r, err)
		return
	}
	came(r.Context())
	notice := "Withdrawn from " + c.Name + ". If your club already sent it, it stays with the competition until the club sends again."
	seeOther(w, r, back+"?discipline="+url.QueryEscape(r.FormValue("discipline")), notice)
}

// clubSendCoaches are the club's coaches who sign off, to send to a
// competition that approves coaches: those sent are ticked, or before any
// are, the coaches of members entered.
func (p *competitionPages) clubSendCoaches(r *http.Request, club store.Club, competitionID string, coaches []store.Coach,
	quals map[string][]store.CoachQualification, members []store.Member, mine []store.MemberEntry) ([]views.ClubSendCoach, error) {
	sent, err := p.st.ClubSentCoaches(r.Context(), club.ID, competitionID)
	if err != nil {
		return nil, err
	}
	coachOf := map[string]string{}
	for _, m := range members {
		coachOf[m.ID] = m.CoachID
	}
	entered := map[string]bool{}
	for _, e := range mine {
		entered[coachOf[e.MemberID]] = true
	}
	var out []views.ClubSendCoach
	for _, c := range coaches {
		if !c.SignsOff {
			continue
		}
		k := views.ClubSendCoach{ID: c.ID, Name: c.Name, Ticked: entered[c.ID] && len(sent) == 0, NoQualifications: len(quals[c.ID]) == 0}
		if s, ok := sent[c.ID]; ok {
			k.Ticked, k.Status, k.Approved, k.Note, k.Changed = true, coachStatus(s.Status), s.Approved(), s.Note, s.Changed
			k.State = coachState(s.Status)
		}
		out = append(out, k)
	}
	return out, nil
}

// coachStatus says what an organiser has decided about a coach.
func coachStatus(status string) string {
	switch status {
	case store.CoachApproved:
		return "Approved"
	case store.CoachRefused:
		return "Not approved"
	case store.CoachWithdrawn:
		return "Approval withdrawn"
	}
	return "Waiting for approval"
}

// coachState is the state of what an organiser has decided about a coach:
// approved, refused or withdrawn, or waiting.
func coachState(status string) views.State {
	switch status {
	case store.CoachApproved:
		return views.Done
	case store.CoachRefused, store.CoachWithdrawn:
		return views.Stopped
	}
	return views.InProgress
}

// sendCoaches sends the coaches ticked (coach: their ids) to a competition.
func (p *competitionPages) sendCoaches(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		badRequest(w, err)
		return
	}
	sent, takenBack, err := p.st.SendCoaches(r.Context(), club.ID, r.PathValue("id"), r.Form["coach"])
	if err != nil {
		failed(w, r, err)
		return
	}
	// What was done, not what was posted: a coach ticked who doesn't sign off
	// isn't sent.
	var notice string
	switch {
	case sent > 0:
		notice = "Coaches sent: the organiser approves them before they can sign off."
	case takenBack > 0:
		notice = "Coaches taken back: the organiser no longer has them." // a change, so recorded
	default:
		noteRefused(w) // nothing sent, nothing taken back
		notice = "No coaches sent."
	}
	seeOther(w, r, clubCompetitionPath(r.PathValue("token"), r.PathValue("id"))+"/coaches", notice)
}

// removalStatus says what the organiser did with an entry: removed, or held
// for changes (changed since, to send again; or sent again, waiting).
func removalStatus(e store.Entry, changed bool) string {
	switch {
	case e.Removal == store.Removed:
		return "Removed by the organiser"
	case e.Resent:
		return "Changed and sent again: waiting for the organiser"
	case changed:
		return "On hold: changed, send it again"
	}
	return "On hold: the organiser asks for changes"
}

// enterMember is Enter a member on a competition's Entries: the member's
// entry for it (member, discipline), to make or change.
// addMemberOffer is the comp sec adding a helping offer for a member who
// hasn't made one: their offer page.
func (p *competitionPages) addMemberOffer(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	member := r.URL.Query().Get("member")
	members, err := p.st.Members(r.Context(), club.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	if !slices.ContainsFunc(members, func(m store.Member) bool { return m.ID == member }) {
		seeOther(w, r, clubCompetitionPath(r.PathValue("token"), r.PathValue("id"))+"/offers", "Choose a member.")
		return
	}
	http.Redirect(w, r, clubPath(r.PathValue("token"))+"/members/"+url.PathEscape(member)+"/competitions/"+url.PathEscape(r.PathValue("id"))+"/offer", http.StatusSeeOther)
}

func (p *competitionPages) enterMember(w http.ResponseWriter, r *http.Request) {
	club, ok := p.clubAdmin(w, r)
	if !ok {
		return
	}
	base := clubPath(r.PathValue("token"))
	member := r.URL.Query().Get("member")
	members, err := p.st.Members(r.Context(), club.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	if !slices.ContainsFunc(members, func(m store.Member) bool { return m.ID == member }) {
		seeOther(w, r, clubCompetitionPath(r.PathValue("token"), r.PathValue("id")), "Choose a member to enter.")
		return
	}
	to := base + "/members/" + url.PathEscape(member) + "/competitions/" + url.PathEscape(r.PathValue("id"))
	// New entries closed: one the competition doesn't hold is asked for late.
	if c, err := p.st.Competition(r.Context(), r.PathValue("id")); err == nil && lateNewOpen(c, p.now()) {
		existing, err := p.memberEntry(r, member, c.ID)
		if err == nil && (existing == nil || !existing.Sent()) {
			to += "/late"
		}
	}
	http.Redirect(w, r, to+"?discipline="+url.QueryEscape(r.URL.Query().Get("discipline")), http.StatusSeeOther)
}
