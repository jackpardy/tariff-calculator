package web

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"tariffCalculator/competitions"
	"tariffCalculator/store"
)

// Notifications (ADR 0008): before a change that can notify, what's live is
// kept as the competition's baseline; when the grace period is up, the
// worker compares it with what's live then and tells each subscriber whose
// people changed, once per address, summarising every change.

// cameFree is why an entry came off a waiting list, as its page says.
const cameFree = "a place came free"

// notifyGrace is how long changes wait before they're told, so a mistake
// published and put right tells no one (ADR 0008 Decision 5).
const notifyGrace = 10 * time.Minute

// notifier tells subscribers about changes.
type notifier struct {
	st   *store.Store
	mail mailer // nil: email isn't offered
	now  func() time.Time
	base string       // the site's address, for links in what's sent
	send *sender      // sends emails and pushes in the background
	http *http.Client // for pushes; nil for the usual one
	// keys are the push keys, once read; the sender's workers share them.
	keysMu sync.Mutex
	keys   *vapid
	// confirms are the confirmation emails sent, by competition, to allow
	// maxConfirmsPerDay. Kept in memory: a restart forgets them.
	confirms *limiter
	// sandbox is the sandbox's (ADR 0016): nothing is emailed or pushed.
	sandbox bool
	// problems is told of what goes wrong in the background; nil for none.
	problems *problems
}

func newNotifier(st *store.Store) *notifier {
	base := os.Getenv("PUBLIC_URL")
	if base == "" {
		base = "https://tariff.pardy.ie"
	}
	n := &notifier{st: st, mail: mailerFromEnv(), now: time.Now, base: strings.TrimSuffix(base, "/"),
		confirms: newLimiter(maxConfirmsPerDay, 24*time.Hour)}
	n.send = newSender(n)
	return n
}

// notifyState is what's live, as far as anyone can be told about it.
type notifyState struct {
	Entries map[string]entryState `json:"entries"` // by entry id
	Duties  map[string][]string   `json:"duties"`  // each person's duties, by person key
	Names   map[string]string     `json:"names"`   // people's names, by person key
}

// entryState is what can be told about an entry.
type entryState struct {
	Gymnasts string   `json:"gymnasts"`
	Event    string   `json:"event"`
	Keys     []string `json:"keys"`             // its people
	Club     string   `json:"club,omitempty"`   // its club's id
	Flight   string   `json:"flight,omitempty"` // where it is on the timetable, once published
	Area     string   `json:"area,omitempty"`   //
	Time     string   `json:"time,omitempty"`   // when its flight's warm-up starts, e.g. "Saturday 09:40"
	// Competing is when its flight's competing starts, e.g. "09:52"; none in
	// a baseline kept before it was told.
	Competing string `json:"competing,omitempty"`
	Checked   bool   `json:"checked,omitempty"` //
	Note      string `json:"note,omitempty"`    // the organiser's note
	Removal   string `json:"removal,omitempty"` // store.Removed or store.Held
	Waiting   int    `json:"waiting,omitempty"` // its place on a waiting list
	// Withdrawn is a club's entry its member withdrew, or the club took out:
	// out of the competition, so off any waiting list without a place freed.
	Withdrawn bool   `json:"withdrawn,omitempty"`
	Late      string `json:"late,omitempty"` // its latest late change: id, status and reason
	// Again is why the organiser asked for another coach's sign-off, until
	// one gives it.
	Again string `json:"again,omitempty"`
}

// state is what's live for a competition now.
func (n *notifier) state(ctx context.Context, c store.Competition) (notifyState, error) {
	entries, err := n.st.Entries(ctx, c.ID)
	if err != nil {
		return notifyState{}, err
	}
	removed, err := n.st.RemovedEntries(ctx, c.ID)
	if err != nil {
		return notifyState{}, err
	}
	all := append(slices.Clone(entries), removed...)
	keys, names := peopleOf(all)
	// A failed read leaves the late information out, as it did per entry.
	late, _ := n.st.LatestLateRequests(ctx, c.ID)
	out := notifyState{Entries: map[string]entryState{}, Duties: map[string][]string{}, Names: names}
	for _, e := range all {
		es := entryState{
			Gymnasts: e.Entry.Gymnasts(), Event: e.Entry.Level, Keys: keys[e.ID], Club: e.ClubID,
			Checked: !e.CheckedAt.IsZero(), Note: e.Note, Removal: e.Removal, Waiting: e.Waiting, Withdrawn: e.Withdrawn, Again: e.SignoffAgain,
		}
		if t := c.Published; t != nil {
			if i, ok := t.Find(e.ID); ok {
				f := t.Flights[i]
				es.Flight, es.Area, es.Time = f.Name(), f.Area, dayClock(*t, f.Day, f.Start)
				es.Competing = competitions.Clock(f.CompetingStarts(t.Setup))
			}
		}
		if r, ok := late[e.ID]; ok && r.Status != store.LateWaiting {
			es.Late = r.ID + "|" + r.Status + "|" + r.Reason
		}
		out.Entries[e.ID] = es
	}
	if t := c.Published; t != nil {
		seen := map[string]bool{}
		for _, f := range t.Staffed() {
			for _, d := range f.Officials {
				if !seen[d.Person] {
					seen[d.Person] = true
					out.Duties[d.Person] = dutiesIn(*t, d.Person)
				}
			}
		}
	}
	return out, nil
}

// dayClock is a time on one of the timetable's days, e.g. "Saturday 09:40".
func dayClock(s competitions.Schedule, day, minute int) string {
	if day < len(s.Setup.Days) {
		return s.Setup.Days[day].Name + " " + competitions.Clock(minute)
	}
	return competitions.Clock(minute)
}

// withCompeting is a warm-up time with when competing starts, e.g. "Saturday
// 09:40, competing 09:52", or the warm-up alone when that isn't known.
func withCompeting(warmUp, competing string) string {
	if competing == "" {
		return warmUp
	}
	return warmUp + ", competing " + competing
}

// changing is called before a change that can notify: unless changes are
// already waiting, it keeps what's live as the baseline, due after the grace
// period (or at once on the competition's days, if the organiser chose).
func (n *notifier) changing(ctx context.Context, c store.Competition) {
	if n == nil || !c.NotifyDue.IsZero() {
		return
	}
	subs, err := n.st.CompetitionSubscriptions(ctx, c.ID)
	if err != nil || len(subs) == 0 {
		return // nobody to tell
	}
	st, err := n.state(ctx, c)
	if err != nil {
		log.Printf("Notifications: %s: %v", c.ID, err)
		return
	}
	baseline, err := json.Marshal(st)
	if err != nil {
		return
	}
	due := n.now().Add(notifyGrace)
	if c.NoWait && competitionDay(c, n.now()) {
		due = n.now()
	}
	if err := n.st.MarkChanged(ctx, c.ID, baseline, due); err != nil {
		log.Printf("Notifications: %s: %v", c.ID, err)
	}
}

// moving is called before an action that can move entries on or off a
// waiting list: a withdrawal, a club's removing or sending, an organiser's
// removing or restoring, a limit changed. It opens the notification window
// (changing), so the people who move are told once the grace period is up,
// and returns what to call after the action: for each entry it let in from a
// waiting list it adds a line to the history, for the entry's own page to
// say so for a week (how: "a place came free", or whatever let them in). A
// competition with no limits has no waiting lists, so nothing happens.
func (n *notifier) moving(ctx context.Context, c store.Competition, how string) func(context.Context) {
	if n == nil || !limited(c.Limits) {
		return func(context.Context) {}
	}
	n.changing(ctx, c)
	return n.watching(ctx, c, how)
}

// limited says whether any event has a limit.
func limited(limits map[string]int) bool {
	for _, n := range limits {
		if n > 0 {
			return true
		}
	}
	return false
}

// movingIn is moving for a competition known by its id, when the caller
// hasn't read it: it does nothing if it can't be read.
func (n *notifier) movingIn(ctx context.Context, competitionID, how string) func(context.Context) {
	if n == nil {
		return func(context.Context) {}
	}
	c, err := n.st.Competition(ctx, competitionID)
	if err != nil {
		return func(context.Context) {}
	}
	return n.moving(ctx, c, how)
}

// watching keeps who is on a waiting list now, and returns what to call
// once an action is done: it records each of them now in (not withdrawn,
// removed or held) in the competition's history.
func (n *notifier) watching(ctx context.Context, c store.Competition, how string) func(context.Context) {
	if n == nil {
		return func(context.Context) {}
	}
	entries, err := n.st.Entries(ctx, c.ID)
	if err != nil {
		log.Printf("Notifications: %s: %v", c.ID, err)
		return func(context.Context) {}
	}
	waiting := map[string]bool{}
	for _, e := range entries {
		if e.Waiting > 0 {
			waiting[e.ID] = true
		}
	}
	if len(waiting) == 0 {
		return func(context.Context) {}
	}
	return func(ctx context.Context) {
		ctx = context.WithoutCancel(ctx)
		now, err := n.st.Entries(ctx, c.ID)
		if err != nil {
			log.Printf("Notifications: %s: %v", c.ID, err)
			return
		}
		for _, e := range now {
			if waiting[e.ID] && e.Waiting == 0 && !e.Withdrawn {
				if err := n.st.Record(ctx, c.ID, store.WaitingListWho, cameInPrefix(e)+how); err != nil {
					log.Printf("Notifications: %s: %v", c.ID, err)
				}
			}
		}
	}
}

// cameInPrefix starts the history's line for an entry let in from a waiting
// list, e.g. "Ann Ryan · BUCS L3: in off the waiting list, ".
func cameInPrefix(e store.Entry) string {
	return e.Entry.Gymnasts() + " · " + e.Entry.Event() + ": in off the waiting list, "
}

// competitionDay says whether now is one of the competition's days, in
// Irish and UK time: its date, and the days after it its timetable has.
func competitionDay(c store.Competition, now time.Time) bool {
	first, err := c.Day()
	if err != nil {
		return false
	}
	days := 1
	if c.Timetable != nil && len(c.Timetable.Setup.Days) > days {
		days = len(c.Timetable.Setup.Days)
	}
	today := now.In(local).Format(competitions.DateLayout)
	for i := range days {
		if first.AddDate(0, 0, i).Format(competitions.DateLayout) == today {
			return true
		}
	}
	return false
}

// change is one thing to tell, about one person or entry.
type change struct {
	Topic string   // store.AboutTimetable, AboutDuties or AboutCards
	Keys  []string // the people it's about
	Club  string   // the club of the entry it's about, if any
	Who   string   // whose it is, e.g. "Ann Ryan"
	Line  string   // what changed, e.g. "BUCS L5 Women: now Saturday 10:20, Panel 2 (was Saturday 09:40, Panel 1)"
}

// changes are the differences between a baseline and what's live: where
// each entry is on the timetable, each person's duties and each card, but
// not running orders.
func changes(was, now notifyState) []change {
	var out []change
	ids := make([]string, 0, len(now.Entries))
	for id := range now.Entries {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		e, b := now.Entries[id], was.Entries[id]
		add := func(topic, line string) {
			out = append(out, change{Topic: topic, Keys: e.Keys, Club: e.Club, Who: e.Gymnasts, Line: line})
		}
		// A competing time that moved is a change too, unless the baseline
		// was kept before competing times were told.
		competing := e.Competing != b.Competing && e.Competing != "" && b.Competing != ""
		if e.Removal == "" && (e.Time != b.Time || e.Area != b.Area || competing) {
			switch {
			case e.Time == "":
				add(store.AboutTimetable, b.Event+": no longer on the timetable")
			case b.Time == "":
				add(store.AboutTimetable, fmt.Sprintf("%s: warm-up %s, %s", e.Flight, withCompeting(e.Time, e.Competing), e.Area))
			default:
				add(store.AboutTimetable, fmt.Sprintf("%s: now warm-up %s, %s (was %s, %s)", e.Flight, withCompeting(e.Time, e.Competing), e.Area, withCompeting(b.Time, b.Competing), b.Area))
			}
		}
		if _, existed := was.Entries[id]; !existed {
			continue // a new entry: nothing about its card to tell yet
		}
		if e.Late != b.Late && e.Late != "" {
			parts := strings.SplitN(e.Late, "|", 3)
			if parts[1] == store.LateAccepted {
				add(store.AboutCards, e.Event+": late change accepted")
			} else {
				add(store.AboutCards, e.Event+": late change not accepted: "+parts[2])
			}
		}
		if e.Again != b.Again && e.Again != "" {
			add(store.AboutCards, e.Event+": needs another coach's sign-off. "+e.Again)
		}
		switch {
		case b.Waiting > 0 && e.Waiting == 0 && e.Removal == "" && !e.Withdrawn:
			add(store.AboutCards, e.Event+": in, off the waiting list")
		case b.Waiting == 0 && e.Waiting > 0 && e.Removal == "":
			add(store.AboutCards, e.Event+": on the waiting list ("+waitingWord(e.Waiting)+")")
		case e.Removal == store.Withdrew || b.Removal == store.Withdrew:
			// A gymnast's own withdrawing, or putting it back: they know.
		case e.Removal != b.Removal && e.Removal == store.Removed:
			add(store.AboutCards, e.Event+": removed by the organiser")
		case e.Removal != b.Removal && e.Removal == store.Held:
			add(store.AboutCards, e.Event+": on hold, the organiser asks for changes")
		case e.Removal != b.Removal:
			add(store.AboutCards, e.Event+": back in the competition")
		case e.Checked && !b.Checked && e.Note != "":
			add(store.AboutCards, e.Event+": card checked, with a note: "+e.Note)
		case e.Checked && !b.Checked:
			add(store.AboutCards, e.Event+": card checked")
		case e.Note != b.Note && e.Note != "":
			add(store.AboutCards, e.Event+": the organiser's note: "+e.Note)
		}
	}
	people := map[string]bool{}
	for k := range now.Duties {
		people[k] = true
	}
	for k := range was.Duties {
		people[k] = true
	}
	keys := make([]string, 0, len(people))
	for k := range people {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		name := now.Names[k]
		if name == "" {
			name = was.Names[k]
		}
		if name == "" {
			continue // not one of the competition's gymnasts: nobody can have asked
		}
		for _, d := range now.Duties[k] {
			if !slices.Contains(was.Duties[k], d) {
				out = append(out, change{Topic: store.AboutDuties, Keys: []string{k}, Who: name, Line: "officiating: " + d})
			}
		}
		for _, d := range was.Duties[k] {
			if !slices.Contains(now.Duties[k], d) {
				out = append(out, change{Topic: store.AboutDuties, Keys: []string{k}, Who: name, Line: "no longer officiating: " + d})
			}
		}
	}
	return out
}

// audience is who a subscription is told about: its people, by key, and
// for a comp sec, its club.
type audience struct {
	keys map[string]bool
	club string
}

func (a audience) about(c change) bool {
	if a.club != "" && c.Club == a.club {
		return true
	}
	for _, k := range c.Keys {
		if a.keys[k] {
			return true
		}
	}
	return false
}

// audienceOf is whose changes a subscription hears about: a member and an
// individual their own, a comp sec the club's members', a coach the
// gymnasts they coach.
func (n *notifier) audienceOf(ctx context.Context, sub store.Subscription, now notifyState, members map[string][]store.Member) audience {
	a := audience{keys: map[string]bool{}}
	switch sub.Kind {
	case store.NotifyMember:
		a.keys[store.MemberKey(sub.OwnerID)] = true
	case store.NotifyIndividual:
		for _, k := range n.individualKeys(ctx, sub) {
			a.keys[k] = true
		}
	case store.NotifyClub:
		a.club = sub.OwnerID
		for _, m := range n.members(ctx, sub.OwnerID, members) {
			a.keys[store.MemberKey(m.ID)] = true
		}
	case store.NotifyCoach:
		for _, clubMembers := range members {
			for _, m := range clubMembers {
				if m.CoachID == sub.OwnerID {
					a.keys[store.MemberKey(m.ID)] = true
				}
			}
		}
	}
	return a
}

// individualKeys are an individual's person keys in the competition a
// subscription is for, from all their entries there.
func (n *notifier) individualKeys(ctx context.Context, sub store.Subscription) []string {
	keys, err := n.st.IndividualKeys(ctx, sub.CompetitionID, sub.OwnerID)
	if err != nil {
		log.Printf("Notifications: keys of %s: %v", sub.OwnerID, err)
	}
	return keys
}

// members are a club's members, read once per run.
func (n *notifier) members(ctx context.Context, clubID string, cache map[string][]store.Member) []store.Member {
	if ms, ok := cache[clubID]; ok {
		return ms
	}
	ms, err := n.st.Members(ctx, clubID)
	if err != nil {
		log.Printf("Notifications: members of %s: %v", clubID, err)
	}
	cache[clubID] = ms
	return ms
}

// run tells what's due every half minute, until ctx is cancelled.
func (n *notifier) run(ctx context.Context) {
	for {
		func() {
			defer recoverJob(n.problems, "the notifier")
			n.tell(ctx)
		}()
		if !sleepCtx(ctx, 30*time.Second) {
			return
		}
	}
}

// tell sends every competition's changes that are due. Each competition's
// are cleared only as its deliveries are kept, in one transaction: if
// working them out fails, they stay due and are tried at the next tick.
func (n *notifier) tell(ctx context.Context) {
	due, err := n.st.DueChanges(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return // stopping
		}
		log.Printf("Notifications: %v", err)
		n.problems.job("the notifier", err)
		return
	}
	for _, d := range due {
		ds, err := n.tellCompetition(ctx, d)
		if err != nil {
			if ctx.Err() != nil {
				return // stopping
			}
			log.Printf("Notifications: %s: %v", d.CompetitionID, err)
			n.problems.job("the notifier", err)
			continue
		}
		// Nothing is kept in the sandbox or about a rehearsal copy (keep).
		kept := n.keep(ds)
		if _, err := n.st.ToldChanges(ctx, d, kept); err != nil {
			if ctx.Err() != nil {
				return // stopping
			}
			log.Printf("Notifications: %s: %v", d.CompetitionID, err)
			n.problems.job("the notifier", err)
			continue
		}
		if len(kept) > 0 {
			n.send.kick()
		}
	}
}

// tellCompetition compares a competition's baseline with what's live and
// works out each address's changes.
func (n *notifier) tellCompetition(ctx context.Context, d store.Due) ([]delivery, error) {
	var was notifyState
	if err := json.Unmarshal(d.Baseline, &was); err != nil {
		log.Printf("Notifications: %s: %v", d.CompetitionID, err)
		return nil, nil // a baseline that can't be read: told as nothing, so not tried for ever
	}
	c, err := n.st.Competition(ctx, d.CompetitionID)
	if err != nil {
		return nil, err
	}
	now, err := n.state(ctx, c)
	if err != nil {
		return nil, err
	}
	all := changes(was, now)
	if len(all) == 0 {
		return nil, nil
	}
	subs, err := n.st.CompetitionSubscriptions(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	// Every club's members, for coaches.
	members := map[string][]store.Member{}
	for _, e := range now.Entries {
		if e.Club != "" {
			n.members(ctx, e.Club, members)
		}
	}
	type told struct {
		subs  []store.Subscription
		lines map[string][]string // by whose
		order []string
	}
	byAddress := map[string]*told{}
	var addresses []string
	for _, sub := range subs {
		a := n.audienceOf(ctx, sub, now, members)
		for _, ch := range all {
			if !sub.About(ch.Topic) || !a.about(ch) {
				continue
			}
			key := sub.Channel + " " + strings.ToLower(sub.Address)
			t := byAddress[key]
			if t == nil {
				t = &told{lines: map[string][]string{}}
				byAddress[key] = t
				addresses = append(addresses, key)
			}
			if !slices.ContainsFunc(t.subs, func(s store.Subscription) bool { return s.ID == sub.ID }) {
				t.subs = append(t.subs, sub)
			}
			if !slices.Contains(t.lines[ch.Who], ch.Line) {
				if len(t.lines[ch.Who]) == 0 {
					t.order = append(t.order, ch.Who)
				}
				t.lines[ch.Who] = append(t.lines[ch.Who], ch.Line)
			}
		}
	}
	var ds []delivery
	for _, key := range addresses {
		t := byAddress[key]
		var groups []changeGroup
		for _, who := range t.order {
			groups = append(groups, changeGroup{who, t.lines[who]})
		}
		switch t.subs[0].Channel {
		case store.ByEmail:
			if n.mail == nil {
				continue
			}
			subject, body, headers := n.changesEmail(c, groups, t.subs)
			ds = append(ds, delivery{competition: c.ID, about: "Notifications: emailing about " + c.ID, who: n.who(ctx, t.subs[0]),
				email: &email{t.subs[0].Address, subject, body, headers}})
		case store.ByPush:
			ds = append(ds, delivery{competition: c.ID, about: "Notifications: pushing about " + c.ID, who: n.who(ctx, t.subs[0]), sub: t.subs[0], drop: t.subs,
				push: pushMessage{Title: c.Name, Body: pushSummary(groups), URL: n.savedLinks()}})
		}
	}
	return ds, nil
}

// who is whose a subscription is, and how they're told, for the organiser
// (e.g. "Ann Ryan, by email"); never the address.
func (n *notifier) who(ctx context.Context, sub store.Subscription) string {
	how := "by push"
	if sub.Channel == store.ByEmail {
		how = "by email"
	}
	return n.st.SubscriberName(ctx, sub) + ", " + how
}

// changeGroup is the changes for one person.
type changeGroup struct {
	Who   string
	Lines []string
}

// pushSummary is a push notification's text: the change, if there's one,
// or how many and whose.
func pushSummary(groups []changeGroup) string {
	count := 0
	var who []string
	for _, g := range groups {
		count += len(g.Lines)
		who = append(who, g.Who)
	}
	if count == 1 {
		return groups[0].Who + " · " + groups[0].Lines[0]
	}
	if len(who) > 3 {
		who = append(who[:3], fmt.Sprintf("%d more", len(who)-3))
	}
	names := strings.Join(who, ", ")
	if i := strings.LastIndex(names, ", "); i >= 0 {
		names = names[:i] + " and " + names[i+2:]
	}
	return fmt.Sprintf("%d changes for %s. Tap to see them.", count, names)
}

// changesEmail is the email telling one address its changes.
func (n *notifier) changesEmail(c store.Competition, groups []changeGroup, subs []store.Subscription) (subject, body string, headers map[string]string) {
	count := 0
	for _, g := range groups {
		count += len(g.Lines)
	}
	subject = "Changes at " + c.Name
	if count == 1 {
		subject = "A change at " + c.Name
	}
	var b strings.Builder
	fmt.Fprintf(&b, "There are changes at %s you asked to hear about.\n\n", c.Name)
	for _, g := range groups {
		fmt.Fprintf(&b, "%s\n", g.Who)
		for _, l := range g.Lines {
			fmt.Fprintf(&b, "- %s\n", l)
		}
		b.WriteString("\n")
	}
	b.WriteString(n.seeYourPage("To see it all"))
	// Any one off link stops every email to the address for the competition.
	fmt.Fprintf(&b, "\nTo stop these emails:\n%s\n", n.offLink(subs[0].Token))
	return subject, b.String(), map[string]string{
		"List-Unsubscribe":      "<" + n.offLink(subs[0].Token) + ">",
		"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
	}
}

// savedLinks is where a notification sends someone to find their page: the
// Competitions page, which lists the links saved in that browser. The path
// of their own page holds their secret link, so it isn't kept to link to
// (ADR 0004).
func (n *notifier) savedLinks() string { return n.base + "/competitions" }

// seeYourPage says, in an email, how to get to the person's page, after
// what (e.g. "To see it all").
func (n *notifier) seeYourPage(what string) string {
	return what + ", open your page from the link you saved for it. On the phone or computer where you saved it, " +
		"this page lists your saved links:\n" + n.savedLinks() + "\n"
}

func (n *notifier) offLink(token string) string     { return n.base + "/notify/off/" + token }
func (n *notifier) confirmLink(token string) string { return n.base + "/notify/confirm/" + token }

// maxConfirmsPerDay is how many confirmation emails one competition can
// send in a day, so its form can't be used to send many.
const maxConfirmsPerDay = 50

// confirmEmail asks an address to confirm it before anything else is sent,
// keeping it to send in the background, within the cap. It goes to any
// address typed in, so it names no competition or club, whose names the
// organiser and comp sec choose: it can't carry someone's message.
func (n *notifier) confirmEmail(ctx context.Context, sub store.Subscription) error {
	if n.mail == nil {
		return fmt.Errorf("email is off")
	}
	body := fmt.Sprintf(`Someone, we hope you, asked for this email address to be told about changes at a competition on %s.

To start, confirm it (the page says which competition):
%s

If it wasn't you, ignore this email: nothing more will be sent.
`, n.site(), n.confirmLink(sub.Token))
	return n.send.add(ctx, store.Round{}, []delivery{{competition: sub.CompetitionID, about: "Notifications: emailing a confirmation for " + sub.CompetitionID,
		who: n.who(ctx, sub), email: &email{to: sub.Address, subject: "Confirm your email", body: body}}})
}

// site is the site's name, e.g. "tariff.pardy.ie".
func (n *notifier) site() string {
	if u, err := url.Parse(n.base); err == nil && u.Host != "" {
		return u.Host
	}
	return n.base
}
