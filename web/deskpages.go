package web

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"tariffCalculator/competitions"
	"tariffCalculator/store"
	"tariffCalculator/views"
)

// Messages from the organisers' desk (roadmap 2026-10-09): the organiser
// sends a message, or asks people to come to the desk, to everyone, a club, a
// flight, the officials or a group picked by hand. It is pushed and emailed in
// the background to whoever has asked to hear, and shown on each recipient's
// own page. One to everyone asks first, and can go up on the venue screen.

func (p *competitionPages) registerDesk(handle func(string, http.HandlerFunc)) {
	handle("GET /competitions/admin/{token}/desk", p.desk)
	handle("POST /competitions/admin/{token}/desk", p.sendDesk)
}

// maxDeskText is the longest message, in characters.
const maxDeskText = 500

// maxDeskShown is how many messages a person's page shows.
const maxDeskShown = 10

// deskPerson is someone a message can be sent to.
type deskPerson struct {
	key, name, club, detail string // club is the first they have, if any
}

// deskPeopleOf are every gymnast and official of a competition, by name.
func deskPeopleOf(f rotaFacts) []deskPerson {
	byKey := map[string]*deskPerson{}
	var out []*deskPerson
	add := func(key, name, club, role string) {
		if name == "" {
			return
		}
		d := byKey[key]
		if d == nil {
			d = &deskPerson{key: key, name: name}
			byKey[key] = d
			out = append(out, d)
		}
		if d.club == "" {
			d.club = club
		}
		for _, part := range []string{club, role} {
			if part != "" && !strings.Contains(d.detail, part) {
				if d.detail != "" {
					d.detail += " · "
				}
				d.detail += part
			}
		}
	}
	clubs := map[string]string{} // person → their club
	for _, e := range f.entries {
		if !e.Individual {
			for _, k := range f.people[e.ID] {
				clubs[k] = e.ClubName
			}
		}
	}
	for key, name := range f.names {
		if kind, _ := store.KeyKind(key); kind != store.KindCoach { // not coaches
			add(key, name, clubs[key], "gymnast")
		}
	}
	for _, o := range f.officials {
		add(o.Key, o.Name, o.Club, "official")
	}
	slices.SortStableFunc(out, func(a, b *deskPerson) int {
		if x := strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name)); x != 0 {
			return x
		}
		return strings.Compare(a.key, b.key)
	})
	people := make([]deskPerson, len(out))
	for i, d := range out {
		people[i] = *d
	}
	return people
}

// deskDraft is a message ready to send, or the problem with the form.
type deskDraft struct {
	msg     store.DeskMessage
	problem string
	// For one to everyone: who that is, in words; whether it goes up on the
	// venue screen too; and, for a problem with that, keeping what was typed.
	everyone     string
	screen, keep bool
}

// screenText is a message as the venue screen shows it: on one line.
func screenText(m store.DeskMessage) string { return strings.Join(strings.Fields(m.Full()), " ") }

// everyoneOf is everyone a message to each club, to all officials and to each
// gymnast on their own would reach: the clubs, and the people reached by their
// keys, each once. who is that in words ("25 clubs and 6 gymnasts on their
// own"), "" for no one.
func (p *competitionPages) everyoneOf(ctx context.Context, c store.Competition) (clubs, people []string, who string, err error) {
	entered, err := p.st.CompetitionClubs(ctx, c.ID)
	if err != nil {
		return nil, nil, "", err
	}
	for _, cl := range entered {
		clubs = append(clubs, cl.ID)
	}
	f, err := p.liveRota(ctx, c)
	if err != nil {
		return nil, nil, "", err
	}
	seen, own := map[string]bool{}, map[string]bool{}
	add := func(k string) {
		if k != "" && !seen[k] {
			seen[k] = true
			people = append(people, k)
		}
	}
	for _, e := range f.entries {
		for _, k := range e.People() {
			add(k)
			// A pair's partner from a club is counted with the club.
			if kind, _ := store.KeyKind(k); e.Individual && kind != store.KindMember {
				own[k] = true
			}
		}
	}
	for _, o := range f.officials {
		add(o.Key)
	}
	var parts []string
	if len(clubs) > 0 {
		parts = append(parts, views.Count(len(clubs), "club", "clubs"))
	}
	if len(own) > 0 {
		parts = append(parts, views.Count(len(own), "gymnast on their own", "gymnasts on their own"))
	}
	if len(parts) == 0 && len(f.officials) > 0 {
		parts = append(parts, views.Count(len(f.officials), "official", "officials"))
	}
	return clubs, people, strings.Join(parts, " and "), nil
}

// deskFormOf reads the desk form: who it is for, and what to say. A problem
// is something the organiser can put right; err is the store failing.
func (p *competitionPages) deskFormOf(r *http.Request, c store.Competition) (d deskDraft, err error) {
	ctx := r.Context()
	r.ParseForm()
	text := strings.TrimSpace(r.Form.Get("text"))
	d.msg = store.DeskMessage{Text: text, Come: r.Form.Get("come") == "1", Who: linkOf(r).Name}
	switch {
	case text == "" && !d.msg.Come:
		d.problem = "Write a message, or ask them to come to the desk."
		return d, nil
	case len([]rune(text)) > maxDeskText:
		d.problem = fmt.Sprintf("A message can be up to %d characters.", maxDeskText)
		return d, nil
	}
	s := c.Published
	switch to := r.Form.Get("to"); to {
	case "everyone":
		d.msg.Audience = "Everyone"
		if d.msg.Clubs, d.msg.People, d.everyone, err = p.everyoneOf(ctx, c); err != nil {
			return d, err
		}
		// Only here: a message to some people may be about one of them.
		d.screen = r.Form.Get("screen") == "1"
		switch n := len([]rune(screenText(d.msg))); {
		case d.everyone == "":
			d.problem = "No one has entered or offered to officiate yet."
		case d.screen && n > maxNotice:
			d.problem = fmt.Sprintf("The venue screen takes up to %d characters and this is %d: shorten it, or untick Show it on the venue screen too.", maxNotice, n)
			d.keep = true
		}
	case "club":
		clubs, err := p.st.CompetitionClubs(ctx, c.ID)
		if err != nil {
			return d, err
		}
		i := slices.IndexFunc(clubs, func(cl store.Club) bool { return cl.ID == r.Form.Get("club") })
		if i < 0 {
			d.problem = "Pick a club."
			return d, nil
		}
		d.msg.Audience, d.msg.Clubs = clubs[i].Name, []string{clubs[i].ID}
	case "flight":
		if s == nil {
			d.problem = "Publish the timetable to message a flight."
			return d, nil
		}
		all, err := p.entriesOf(ctx, c.ID)
		if err != nil {
			return d, err
		}
		keys := personKeys(all)
		// Its gymnasts, its officials (its panel's seats), or both; gymnasts
		// if the form says neither (as before officials could be chosen).
		gymnasts, officials := r.Form.Get("flightGymnasts") == "1", r.Form.Get("flightOfficials") == "1"
		if _, asked := r.Form["flightChoice"]; !asked && !gymnasts && !officials {
			gymnasts = true
		}
		add := func(k string) {
			if !slices.Contains(d.msg.People, k) {
				d.msg.People = append(d.msg.People, k)
			}
		}
		for _, f := range s.Flights {
			if competitions.FlightKey(f) != r.Form.Get("flight") {
				continue
			}
			if gymnasts {
				for _, id := range f.Entries {
					for _, k := range keys[id] {
						add(k)
					}
				}
			}
			if officials {
				for _, o := range f.Officials {
					add(o.Person)
				}
			}
			d.msg.Audience = f.Name()
			switch {
			case gymnasts && officials:
				d.msg.Audience += " (gymnasts and officials)"
			case officials:
				d.msg.Audience += " (officials)"
			}
		}
		switch {
		case !gymnasts && !officials:
			d.problem = "Tick gymnasts, officials or both for the flight."
		case d.msg.Audience == "":
			d.problem = "Pick a flight."
		case len(d.msg.People) == 0:
			d.problem = "No one is in that flight."
		}
	case "officials":
		f, err := p.liveRota(ctx, c)
		if err != nil {
			return d, err
		}
		for _, o := range f.officials {
			d.msg.People = append(d.msg.People, o.Key)
		}
		d.msg.Audience = "All officials"
		if len(d.msg.People) == 0 {
			d.problem = "No officials have offered yet."
		}
	case "panel":
		day, area, _ := strings.Cut(r.Form.Get("panel"), "|")
		i, convErr := strconv.Atoi(day)
		if s == nil || convErr != nil || i < 0 || i >= len(s.Setup.Days) {
			d.problem = "Pick a panel."
			return d, nil
		}
		for _, f := range s.Flights {
			if f.Day != i || f.Area != area {
				continue
			}
			for _, o := range f.Officials {
				if o.Person != "" && !slices.Contains(d.msg.People, o.Person) {
					d.msg.People = append(d.msg.People, o.Person)
				}
			}
		}
		d.msg.Audience = fmt.Sprintf("%s's officials, %s", area, s.Setup.Days[i].Name)
		if len(d.msg.People) == 0 {
			d.problem = "No officials have a seat on that panel yet."
		}
	case "people":
		f, err := p.liveRota(ctx, c)
		if err != nil {
			return d, err
		}
		known := deskPeopleOf(f)
		var first string
		for _, k := range r.Form["person"] {
			i := slices.IndexFunc(known, func(x deskPerson) bool { return x.key == k })
			if i < 0 || slices.Contains(d.msg.People, k) {
				continue
			}
			if first == "" {
				first = known[i].name
			}
			d.msg.People = append(d.msg.People, k)
		}
		switch n := len(d.msg.People); n {
		case 0:
			d.problem = "Pick at least one person."
		case 1:
			d.msg.Audience = first
		default:
			d.msg.Audience = fmt.Sprintf("%d people", n)
		}
	default:
		d.problem = "Say who it is for."
	}
	return d, nil
}

// describeDesk says what sending a message does, for the history; "" if it
// won't be sent.
func (p *competitionPages) describeDesk(r *http.Request, c store.Competition) string {
	d, err := p.deskFormOf(r, c)
	if err != nil || d.problem != "" {
		return ""
	}
	what := "Sent a message to " + d.msg.Audience
	if d.msg.Come {
		what = "Called " + d.msg.Audience + " to the desk"
	}
	if d.screen {
		what += ", and put it up on the venue screen"
	}
	return what
}

// desk is the organisers' desk: the form to send a message, and the
// messages sent.
func (p *competitionPages) desk(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	p.renderDesk(w, r, c, views.DeskPage{Notice: r.URL.Query().Get("notice")})
}

// renderDesk draws the desk, on top of what page already says: a notice, a
// question asked first, and what was typed.
func (p *competitionPages) renderDesk(w http.ResponseWriter, r *http.Request, c store.Competition, page views.DeskPage) {
	ctx := r.Context()
	f, err := p.liveRota(ctx, c)
	if err != nil {
		failed(w, r, err)
		return
	}
	people := deskPeopleOf(f)
	clubs, err := p.st.CompetitionClubs(ctx, c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	sent, err := p.st.DeskMessages(ctx, c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	notices, err := p.st.ScreenNotices(ctx, c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	page.Base, page.Competition, page.Menu = adminPath(r.PathValue("token")), summary(c, p.now()), p.menuFor(r, c, menuDesk)
	page.Screen, page.ScreenFor, page.ScreenMax = screenNotices(notices), noticeFor, maxNotice
	if _, _, page.Everyone, err = p.everyoneOf(ctx, c); err != nil {
		failed(w, r, err)
		return
	}
	for _, cl := range clubs {
		page.Clubs = append(page.Clubs, views.DeskOption{Value: cl.ID, Label: cl.Name})
	}
	if s := c.Published; s != nil {
		page.Published = true
		// The flight to start with: the first, by day and time, not finished.
		times, err := p.st.FlightTimes(r.Context(), c.ID)
		if err != nil {
			failed(w, r, err)
			return
		}
		first := ""
		order := slices.Clone(s.Flights)
		slices.SortStableFunc(order, func(x, y competitions.ScheduledFlight) int { return cmp.Or(x.Day-y.Day, x.Start-y.Start) })
		for _, f := range order {
			if times[competitions.FlightKey(f)].Finished.IsZero() {
				first = competitions.FlightKey(f)
				break
			}
		}
		for i, d := range s.Setup.Days {
			for _, a := range s.Setup.Areas {
				var group views.DeskGroup
				seats := false
				for _, f := range s.Flights {
					if f.Day != i || f.Area != a.Name {
						continue
					}
					group.Options = append(group.Options, views.DeskOption{Value: competitions.FlightKey(f), Label: competitions.Clock(f.Start) + " · " + f.Name(), Selected: competitions.FlightKey(f) == first})
					seats = seats || slices.ContainsFunc(f.Officials, func(o competitions.Duty) bool { return o.Person != "" })
				}
				if len(group.Options) == 0 {
					continue
				}
				group.Label = d.Name + " · " + a.Name
				page.Flights = append(page.Flights, group)
				if seats {
					page.Panels = append(page.Panels, views.DeskOption{Value: strconv.Itoa(i) + "|" + a.Name, Label: a.Name + "'s officials, " + d.Name})
				}
			}
		}
	}
	var peopleClubs []string
	for _, d := range people {
		peopleClubs = append(peopleClubs, d.club)
		page.People = append(page.People, views.DeskPersonOption{Key: d.key, Name: d.name, Detail: d.detail,
			List: views.ListRow{Name: d.name, Values: map[string][]string{"club": {clubValue(d.club)}}}})
	}
	page.PeopleTools = views.ListTools{ID: "desk-people", Noun: "people", Total: len(people), Filters: []views.ListFilter{clubFilter(peopleClubs)}}
	for _, m := range sent {
		s := views.DeskSent{
			At: m.At.In(local).Format("Mon 2 Jan, 15:04"), Who: m.Who, To: m.Audience, Text: m.Full(),
			Pushed: m.Pushed, Emailed: m.Emailed, Failed: m.Failed, ToGo: m.Sending,
		}
		page.Sent = append(page.Sent, s)
	}
	render(w, r, views.Desk(page))
}

// sendDesk sends a message (to: everyone, club, flight, officials, panel or
// people, with club, flight, panel or person; text; come) and tells those
// who've asked to hear. One to everyone asks first, and with screen=1 also
// goes up on the venue screen for as long as an announcement does to start
// with.
func (p *competitionPages) sendDesk(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	back := adminPath(r.PathValue("token")) + "/desk"
	d, err := p.deskFormOf(r, c)
	if err != nil {
		failed(w, r, err)
		return
	}
	draft := views.DeskDraft{Everyone: true, Text: d.msg.Text, Come: d.msg.Come, Screen: d.screen}
	if d.problem != "" {
		noteRefused(w)
		if d.keep { // the page as it was, so a long message isn't lost
			p.renderDesk(w, r, c, views.DeskPage{Notice: d.problem + " Nothing was sent.", Draft: draft})
			return
		}
		seeOther(w, r, back, d.problem+" Nothing was sent.")
		return
	}
	// How long it shows on the screen: the first offered for announcements.
	onScreen := noticeFor[0]
	if d.everyone != "" && !asked(r) {
		text := "It goes to " + d.everyone + "."
		if d.screen {
			text += " It also shows on the venue screen " + onScreen.Label + "."
		}
		noteAsked(w)
		p.renderDesk(w, r, c, views.DeskPage{Draft: draft, Ask: inPlace(r, views.Ask{Title: "Send to everyone?", Text: text, Button: "Send to everyone", Back: back})})
		return
	}
	m, err := p.st.SendDeskMessage(r.Context(), c.ID, d.msg)
	if err == store.ErrLimit {
		noteRefused(w)
		seeOther(w, r, back, fmt.Sprintf("A competition can keep %d messages. Nothing was sent.", store.MaxDeskMessages))
		return
	}
	if err != nil {
		failed(w, r, err)
		return
	}
	shown := ""
	if d.screen {
		minutes, _ := strconv.Atoi(onScreen.Value)
		if err := p.st.ShowOnScreen(r.Context(), c.ID, screenText(m), p.now().Add(time.Duration(minutes)*time.Minute), linkOf(r).Name); err != nil {
			failed(w, r, err)
			return
		}
		shown = " It's on the venue screen within 30 seconds."
	}
	pushes, emails, err := p.notify.tellDesk(r.Context(), c, m)
	seeOther(w, r, back, "Sent to "+m.Audience+". "+p.sendingNotice(pushes, emails, err)+" Everyone sees it on their own page."+shown)
}

// deskNotes are the messages that reach someone, newest first, at most
// maxDeskShown: those sent to any of these people, to any of these clubs (all
// their members), or to the comp sec and coaches of any of these staff clubs. On a
// page about other people (names, by key), one sent only to some of them says
// to whom: "Please come to the desk" isn't for the whole club.
func (p *competitionPages) deskNotes(ctx context.Context, competitionID string, people, clubs, staff []string, names map[string]string) []views.DeskNote {
	sent, err := p.st.DeskMessages(ctx, competitionID)
	if err != nil {
		log.Printf("Desk: %s: %v", competitionID, err)
		return nil
	}
	var out []views.DeskNote
	for _, m := range sent {
		if len(out) == maxDeskShown {
			break
		}
		if m.Reaches(people, clubs, staff) {
			note := views.DeskNote{Text: m.Full(), At: deskWhen(m.At, p.now())}
			if !m.Reaches(nil, clubs, staff) {
				note.For = deskFor(m, people, names)
			}
			out = append(out, note)
		}
	}
	return out
}

// deskFor names which of the people a page is about a message was sent to,
// the first few; "" when the page is one of theirs, or is another's page
// about them (someone in it with no name in names).
func deskFor(m store.DeskMessage, people []string, names map[string]string) string {
	var to []string
	for _, k := range people {
		if !slices.Contains(m.People, k) {
			continue
		}
		if names[k] == "" {
			return ""
		}
		to = append(to, names[k])
	}
	return someOf(to)
}

// deskWhen is when a message was sent, and for one sent in the last day how
// long ago, e.g. "Sat 27 Feb, 10:42 · 12 min ago": with no read status, how
// recent a message is matters most on the day.
func deskWhen(at, now time.Time) string {
	s := at.In(local).Format("Mon 2 Jan, 15:04")
	switch ago := now.Sub(at); {
	case ago < 0 || ago >= 24*time.Hour:
		return s
	case ago < time.Minute:
		return s + " · just now"
	case ago < time.Hour:
		return fmt.Sprintf("%s · %d min ago", s, int(ago.Minutes()))
	case ago < 2*time.Hour:
		return s + " · 1 hour ago"
	default:
		return fmt.Sprintf("%s · %d hours ago", s, int(ago.Hours()))
	}
}

// clubIDs is a club's id as a list, empty for none.
func clubIDs(id string) []string {
	if id == "" {
		return nil
	}
	return []string{id}
}

// memberKeys are the person keys of some members.
// memberNames are members' names, by person key.
func memberNames(members []store.Member) map[string]string {
	out := make(map[string]string, len(members))
	for _, m := range members {
		out[store.MemberKey(m.ID)] = m.Name
	}
	return out
}

func memberKeys(members []store.Member) []string {
	out := make([]string, len(members))
	for i, m := range members {
		out[i] = store.MemberKey(m.ID)
	}
	return out
}
