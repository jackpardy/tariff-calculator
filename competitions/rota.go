package competitions

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
)

// The officials rota (ADR 0005 Decisions 5, 8, 9 and 12, and ADR 0006): each
// event's panel filled once for all of its flights (its recorders and
// marshals flight by flight, if the organiser lets them change) from the
// people who can officiate, never someone competing or officiating elsewhere
// at the same time, keeping the organiser's rules about people. Then, as far
// as it can: own-club judging shared fairly between clubs, the work spread,
// panels kept together through an area's events, and rest before a person
// competes. A seat no one can take is left empty and reported.

// Roles on a panel.
const (
	RoleChair      = "chair"
	RoleDifficulty = "difficulty"
	RoleHD         = "hd"
	RoleSync       = "sync"
	RoleExecution  = "execution"
	RoleRecorder   = "recorder"
	RoleMarshal    = "marshal"
)

// Roles are every role, in the order a panel's seats are listed and filled:
// the chair and difficulty judges (whom fewest can be) first.
var Roles = []string{RoleChair, RoleDifficulty, RoleHD, RoleSync, RoleExecution, RoleRecorder, RoleMarshal}

var roleNames = map[string]string{
	RoleChair: "Chair of judges", RoleDifficulty: "Difficulty judge", RoleHD: "HD judge", RoleSync: "Synchronisation judge", RoleExecution: "Execution judge",
	RoleRecorder: "Recorder", RoleMarshal: "Marshal",
}

var roleVerbs = map[string]string{
	RoleChair: "chairs", RoleDifficulty: "judges difficulty at", RoleHD: "judges horizontal displacement at", RoleSync: "judges synchronisation at", RoleExecution: "judges execution at",
	RoleRecorder: "records at", RoleMarshal: "marshals at",
}

// RoleName is a role's name, e.g. "Chair of judges".
func RoleName(role string) string { return roleNames[role] }

// Seats are a panel's seats, by role, in the order of Roles.
func (p Panel) Seats() []string {
	total := max(p.Chair, 0) + max(p.Difficulty, 0) + max(p.HD, 0) + max(p.Sync, 0) + max(p.Execution, 0) + max(p.Recorder, 0) + max(p.Marshal, 0)
	if total == 0 {
		return nil
	}
	out := make([]string, 0, total)
	for _, r := range Roles {
		var n int
		switch r {
		case RoleChair:
			n = p.Chair
		case RoleDifficulty:
			n = p.Difficulty
		case RoleHD:
			n = p.HD
		case RoleSync:
			n = p.Sync
		case RoleExecution:
			n = p.Execution
		case RoleRecorder:
			n = p.Recorder
		case RoleMarshal:
			n = p.Marshal
		}
		for range n {
			out = append(out, r)
		}
	}
	return out
}

// Duty is one seat on a flight's panel and who has it; Person is "" for a
// seat no one could take. Name is who has it as they were named when given
// it, to name them once they've gone from the officials (withdrawn, say).
type Duty struct {
	Role   string `json:"role"`
	Person string `json:"person,omitempty"` // their key
	Name   string `json:"name,omitempty"`
}

// RotaPerson is someone who can officiate, as the rota needs them: their key
// (the same as where they compete), and what they may do, event by event,
// under the competition's judging rule.
type RotaPerson struct {
	Key, Name, Club   string
	Judge             map[string]bool // events they may judge: HD and synchronisation there, and what the maps below allow
	Execution         map[string]bool // events they may judge execution at
	Difficulty        map[string]bool // events they may judge difficulty at
	Chair             map[string]bool // events they may chair
	Recorder, Marshal bool
	// Offer is what they offer, in words, and Unqualified says the
	// competition approves judges and hasn't them: to say why they can't
	// take a seat.
	Offer       string
	Unqualified bool
	Gone        []string // levels their offer says "up to" that the competition hasn't any more (Competition.GoneLevels)
}

// whyNot says why they can't take a role at an event, after a colon: "they
// aren't marked qualified", "their offer: Judge Trampoline (HD only)".
func (p RotaPerson) whyNot(role string) string {
	switch {
	case p.Unqualified && isJudge(role):
		return "they aren't marked qualified"
	case len(p.Gone) > 0 && slices.Contains(LevelRoles, role):
		line := GoneLine(p.Gone)
		return strings.ToLower(line[:1]) + line[1:]
	case p.Offer == "":
		return "they offer nothing"
	}
	return "their offer: " + p.Offer
}

// Allow lets them take a judging role at an event (and so judge there).
func (p *RotaPerson) Allow(role, event string) {
	set := func(m *map[string]bool) {
		if *m == nil {
			*m = map[string]bool{}
		}
		(*m)[event] = true
	}
	set(&p.Judge)
	switch role {
	case RoleExecution:
		set(&p.Execution)
	case RoleDifficulty:
		set(&p.Difficulty)
	case RoleChair:
		set(&p.Chair)
	}
}

// CanAny says whether they may take a role at anything: for blocked time
// that needs officials (an ad hoc event), which isn't one of the events.
func (p RotaPerson) CanAny(role string) bool {
	if isJudge(role) {
		for _, ok := range p.judging(role) {
			if ok {
				return true
			}
		}
		return false
	}
	return p.Can(role, "")
}

// Can says whether they may take a role at an event.
func (p RotaPerson) Can(role, event string) bool {
	switch role {
	case RoleRecorder:
		return p.Recorder
	case RoleMarshal:
		return p.Marshal
	}
	return p.judging(role)[event]
}

// judging are the events they may take a judging role at; nil for another role.
func (p RotaPerson) judging(role string) map[string]bool {
	switch role {
	case RoleChair:
		return p.Chair
	case RoleExecution:
		return p.Execution
	case RoleDifficulty:
		return p.Difficulty
	case RoleHD, RoleSync:
		return p.Judge
	}
	return nil
}

// jobs are what needs officials: every flight, then each block that needs
// them, as a flight named for the block across its areas. block says which
// block each job after the flights is.
func (s Schedule) jobs() (jobs []ScheduledFlight, block []int) {
	jobs = slices.Clone(s.Flights)
	for i, b := range s.Blocks {
		if len(s.blockSeats(b)) == 0 && len(b.Officials) == 0 {
			continue
		}
		jobs = append(jobs, ScheduledFlight{Flight: Flight{Event: b.Name}, Day: b.Day, Area: strings.Join(b.Areas, ", "), Start: b.Start, End: b.End, Officials: b.Officials})
		block = append(block, i)
	}
	return jobs, block
}

// Staffed is everything with a panel: the flights, then each block that
// needs officials, named for the block, across its areas.
func (s Schedule) Staffed() []ScheduledFlight {
	jobs, _ := s.jobs()
	return jobs
}

// blockSeats are the seats a placed block's setup asks for.
func (s Schedule) blockSeats(b ScheduledBlock) []string {
	for _, sb := range s.Setup.Blocks {
		if sb.Name == b.Name && sb.Day == b.Day {
			return sb.Officials.Seats()
		}
	}
	return nil
}

// rota is one attempt at filling the panels.
type rota struct {
	s               *Schedule
	jobs            []ScheduledFlight // the flights, then the blocks that need officials
	flights         int               // how many of the jobs are flights
	people          []RotaPerson
	busy            [][]interval      // competing, by person index
	duties          [][]interval      // officiating, by person index
	minutes         []int             // officiating, by person index
	own             map[string]int    // times a club's officials judged a flight with its gymnasts in
	lastOn          []lastDuty        // the person's last duty, by index
	hasLast         []bool            // whether lastOn is set, by index
	taken           []bool            // reused per job: person already seated on this job
	clubsIn         []map[string]bool // by flight
	mustByIdx       [][]parsedRule    // must rules about a person, hours pre-parsed
	preferByIdx     [][]parsedRule    // prefer rules about a person, hours pre-parsed
	mustRoleByEvent map[string][]Rule // must RuleRole, by event
	cost            float64
	empty           int
	assigned        [][]Duty
	byKey           map[string]int
	rng             *rand.Rand
}

// parsedRule is a person rule with its RuleHours clocks already parsed to
// minutes from midnight, so the inner rota loop doesn't parse them per candidate.
type parsedRule struct {
	Rule
	from, to int
}

func parsePersonRule(rule Rule) parsedRule {
	pr := parsedRule{Rule: rule, from: 0, to: 24 * 60}
	if rule.Kind == RuleHours {
		if rule.From != "" {
			pr.from, _ = clock(rule.From)
		}
		if rule.To != "" {
			pr.to, _ = clock(rule.To)
		}
	}
	return pr
}

func (pr parsedRule) breaks(f ScheduledFlight) bool {
	switch pr.Kind {
	case RuleOff:
		return pr.Event == "" || pr.Event == f.Event
	case RuleHours:
		return f.Day == pr.Day && (f.Start < pr.from || f.End > pr.to)
	}
	return false
}

// lastDuty is where a person last officiated.
type lastDuty struct {
	day  int
	area string
	end  int
}

// rotaJob is what one panel staffs: an event's run (its flights back to
// back on one area), or one of its flights for the seats that change
// between flights, or blocked time.
type rotaJob struct {
	flights []int    // the flights it staffs, by index
	block   int      // the block, if it's blocked time; -1 otherwise
	roles   []string // its seats
}

// rotaJobs are the panels to staff, and each as a flight spanning its time
// with all its gymnasts: runs (and their flights, for recorders and
// marshals who change) first, then blocks that need officials.
func (s Schedule) rotaJobs(settings OfficialSettings) ([]ScheduledFlight, []rotaJob) {
	var jobs []ScheduledFlight
	var meta []rotaJob
	for _, seg := range s.segments() {
		first, last := s.Flights[seg[0]], s.Flights[seg[len(seg)-1]]
		if !s.Offers(first.Event) {
			continue // an event no longer offered: its panel isn't staffed
		}
		span := ScheduledFlight{Flight: Flight{Event: first.Event, Category: first.Category, Number: 1, Of: 1}, Discipline: first.Discipline, Day: first.Day, Area: first.Area, Start: first.Start, End: last.End}
		for _, i := range seg {
			span.Entries = append(span.Entries, s.Flights[i].Entries...)
		}
		var judges, helpers []string
		for _, role := range settings.Panel(first.Discipline).Seats() {
			if !settings.Stays(role) {
				helpers = append(helpers, role)
			} else {
				judges = append(judges, role)
			}
		}
		jobs, meta = append(jobs, span), append(meta, rotaJob{flights: seg, block: -1, roles: judges})
		for _, i := range seg {
			if len(helpers) > 0 {
				jobs, meta = append(jobs, s.Flights[i]), append(meta, rotaJob{flights: []int{i}, block: -1, roles: helpers})
			}
		}
	}
	for i, b := range s.Blocks {
		if len(s.blockSeats(b)) == 0 && len(b.Officials) == 0 {
			continue
		}
		jobs = append(jobs, ScheduledFlight{Flight: Flight{Event: b.Name}, Day: b.Day, Area: strings.Join(b.Areas, ", "), Start: b.Start, End: b.End})
		meta = append(meta, rotaJob{block: i, roles: s.blockSeats(b)})
	}
	return jobs, meta
}

// segments are each event's runs: its flights back to back on one area and
// day, by index, in order. A run split manually is a segment for each part.
func (s Schedule) segments() [][]int {
	idx := make([]int, len(s.Flights))
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(a, b int) int {
		fa, fb := s.Flights[a], s.Flights[b]
		return cmp.Or(fa.Day-fb.Day, strings.Compare(fa.Area, fb.Area), fa.Start-fb.Start)
	})
	var out [][]int
	for k := 0; k < len(idx); {
		f := s.Flights[idx[k]]
		seg := []int{idx[k]}
		for k+len(seg) < len(idx) {
			g := s.Flights[idx[k+len(seg)]]
			if g.Day != f.Day || g.Area != f.Area || g.Group() != f.Group() {
				break
			}
			seg = append(seg, idx[k+len(seg)])
		}
		out = append(out, seg)
		k += len(seg)
	}
	return out
}

// Rota fills every placed event's panel (Decision 12; ADR 0006), replacing
// any it had. entries are the scheduled entries (for who competes when, and
// their clubs); people are those who can officiate.
func (s *Schedule) Rota(entries []SchedEntry, people []RotaPerson, settings OfficialSettings, seed uint64) {
	rng := rand.New(rand.NewPCG(seed, 11))
	byEntry := map[string]SchedEntry{}
	for _, e := range entries {
		byEntry[e.ID] = e
	}
	jobs, meta := s.rotaJobs(settings)
	busy := map[string][]interval{} // competing: each flight, not its whole run
	for _, f := range s.Flights {
		for _, id := range f.Entries {
			for _, p := range byEntry[id].People {
				busy[p] = append(busy[p], interval{f.Day, f.Start, f.End})
			}
		}
	}
	var clubsIn []map[string]bool
	flights := 0
	for k, f := range jobs {
		clubs := map[string]bool{}
		for _, id := range f.Entries {
			if e := byEntry[id]; e.Club != "" {
				clubs[e.Club] = true
			}
		}
		clubsIn = append(clubsIn, clubs)
		if meta[k].block < 0 {
			flights++
		}
	}
	order := make([]int, len(jobs))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		fa, fb := jobs[a], jobs[b]
		return cmp.Or(fa.Day-fb.Day, fa.Start-fb.Start, strings.Compare(fa.Area, fb.Area))
	})
	byKey := make(map[string]int, len(people))
	for i, p := range people {
		byKey[p.Key] = i
	}
	mustRoleByEvent := map[string][]Rule{}
	for _, rule := range s.Setup.Rules {
		if rule.Must && rule.Kind == RuleRole && rule.Person != "" {
			mustRoleByEvent[rule.Event] = append(mustRoleByEvent[rule.Event], rule)
			if _, ok := byKey[rule.Person]; !ok {
				byKey[rule.Person] = len(byKey)
			}
		}
	}
	totalKeys := len(byKey)
	busyIdx := make([][]interval, totalKeys)
	for key, ivs := range busy {
		if idx, ok := byKey[key]; ok {
			busyIdx[idx] = ivs
		}
	}
	mustByIdx := make([][]parsedRule, totalKeys)
	preferByIdx := make([][]parsedRule, totalKeys)
	for _, rule := range s.Setup.Rules {
		idx, ok := byKey[rule.Person]
		if !ok {
			continue
		}
		pr := parsePersonRule(rule)
		if rule.Must {
			mustByIdx[idx] = append(mustByIdx[idx], pr)
		} else {
			preferByIdx[idx] = append(preferByIdx[idx], pr)
		}
	}
	var best *rota
	for range 12 {
		r := &rota{
			s: s, jobs: jobs, flights: flights, people: people, busy: busyIdx,
			duties: make([][]interval, totalKeys), minutes: make([]int, totalKeys),
			own: map[string]int{}, lastOn: make([]lastDuty, totalKeys), hasLast: make([]bool, totalKeys),
			taken: make([]bool, totalKeys), clubsIn: clubsIn,
			mustByIdx: mustByIdx, preferByIdx: preferByIdx, mustRoleByEvent: mustRoleByEvent,
			assigned: make([][]Duty, len(jobs)), byKey: byKey, rng: rng,
		}
		for _, i := range order {
			r.staff(i, meta[i].roles)
		}
		r.cost += float64(r.empty) * 1000
		if best == nil || r.cost < best.cost {
			best = r
		}
	}
	for i := range s.Flights {
		s.Flights[i].Officials = nil
	}
	for k, m := range meta {
		if m.block >= 0 {
			s.Blocks[m.block].Officials = best.assigned[k]
			continue
		}
		for _, i := range m.flights { // a run's judges, then a flight's own seats: the panel's order
			s.Flights[i].Officials = append(s.Flights[i].Officials, best.assigned[k]...)
		}
	}
}

// staff fills one flight's seats: the organiser's musts first, then each
// seat with whoever costs least.
func (r *rota) staff(i int, seats []string) {
	f := r.jobs[i]
	duties := make([]Duty, len(seats))
	for k, role := range seats {
		duties[k].Role = role
	}
	clear(r.taken)
	take := func(k, idx int, key string, cost float64) {
		duties[k].Person = key
		if idx < len(r.people) {
			duties[k].Name = r.people[idx].Name
		}
		r.taken[idx] = true
		iv := interval{f.Day, f.Start, f.End}
		r.duties[idx] = append(r.duties[idx], iv)
		r.minutes[idx] += f.End - f.Start
		r.lastOn[idx] = lastDuty{f.Day, f.Area, f.End}
		r.hasLast[idx] = true
		if idx < len(r.people) && r.clubsIn[i][r.people[idx].Club] && isJudge(duties[k].Role) {
			r.own[r.people[idx].Club]++
		}
		r.cost += cost
	}
	// The organiser's musts: this person in this role, if they're free.
	for _, rule := range r.mustRoleByEvent[f.Event] {
		idx := r.byKey[rule.Person]
		if r.taken[idx] || !r.free(idx, i) {
			continue
		}
		for k := range duties {
			if duties[k].Role == rule.Role && duties[k].Person == "" {
				take(k, idx, rule.Person, 0)
				break
			}
		}
	}
	for k := range duties {
		if duties[k].Person != "" {
			continue
		}
		bestCost, bestIdx := math.Inf(1), -1
		for idx, p := range r.people {
			if r.taken[idx] || !r.can(p, duties[k].Role, i) || !r.free(idx, i) {
				continue
			}
			if c := r.costOf(idx, p, duties[k].Role, i) + r.rng.Float64(); c < bestCost {
				bestCost, bestIdx = c, idx
			}
		}
		if bestIdx < 0 {
			r.empty++
			continue
		}
		take(k, bestIdx, r.people[bestIdx].Key, bestCost)
	}
	r.assigned[i] = duties
}

// can says whether a person may take a role at a job.
func (r *rota) can(p RotaPerson, role string, i int) bool {
	if i >= r.flights {
		return p.CanAny(role)
	}
	return p.Can(role, r.jobs[i].Event)
}

func isJudge(role string) bool {
	return role == RoleChair || role == RoleDifficulty || role == RoleHD || role == RoleSync || role == RoleExecution
}

// free says whether a person can officiate a flight: not competing or
// officiating then, not kept off it by a must, and not kept for another
// flight at the same time that a must gives them a role in.
func (r *rota) free(idx, i int) bool {
	f := r.jobs[i]
	iv := interval{f.Day, f.Start, f.End}
	for _, used := range r.busy[idx] {
		if overlaps(iv, used) {
			return false
		}
	}
	for _, used := range r.duties[idx] {
		if overlaps(iv, used) {
			return false
		}
	}
	for _, rule := range r.mustByIdx[idx] {
		if rule.breaks(f) {
			return false
		}
		if rule.Kind == RuleRole && rule.Event != f.Event {
			for j, g := range r.jobs[:r.flights] {
				if j != i && g.Event == rule.Event && overlaps(iv, interval{g.Day, g.Start, g.End}) {
					return false
				}
			}
		}
	}
	return true
}

// breaksPersonRule says whether a person officiating a flight breaks a rule
// about them; for RuleRole, whether it's the rule's event (so another role
// there falls short of it).
func (s *Schedule) breaksPersonRule(rule Rule, f ScheduledFlight, key string) (bool, bool) {
	if rule.Person != key {
		return false, false
	}
	switch rule.Kind {
	case RuleOff:
		return rule.Event == "" || rule.Event == f.Event, true
	case RuleHours:
		if f.Day != rule.Day {
			return false, true
		}
		from, to := 0, 24*60
		if rule.From != "" {
			from, _ = clock(rule.From)
		}
		if rule.To != "" {
			to, _ = clock(rule.To)
		}
		return f.Start < from || f.End > to, true
	}
	return false, false
}

// costOf is what giving a person a seat costs: lower is better.
func (r *rota) costOf(idx int, p RotaPerson, role string, i int) float64 {
	f := r.jobs[i]
	cost := float64(r.minutes[idx]) * 0.1 // spread the work
	// Keep a panel together on its area from one flight to the next.
	if r.hasLast[idx] {
		last := r.lastOn[idx]
		if last.day == f.Day && last.area == f.Area && f.Start-last.end <= 30 {
			cost -= 10
		}
	}
	// Own-club judging, shared between clubs: each time costs more for a club
	// that's done it more.
	if isJudge(role) && p.Club != "" && r.clubsIn[i][p.Club] {
		cost += 4 + 2*float64(r.own[p.Club])
	}
	// Helpers who could judge here are better kept for judging, and HD and
	// synchronisation judges who could judge execution or difficulty here
	// for those, which fewer can.
	if !isJudge(role) && p.Judge[f.Event] {
		cost += 5
	}
	if (role == RoleHD || role == RoleSync) && (p.Execution[f.Event] || p.Difficulty[f.Event]) {
		cost += 3
	}
	// Rest before (and, less, after) their own turn to compete.
	if rest := r.s.Setup.Rest; rest > 0 {
		for _, iv := range r.busy[idx] {
			if iv.day != f.Day {
				continue
			}
			if gap := iv.start - f.End; gap >= 0 && gap < rest {
				cost += 2 * float64(rest-gap)
			}
			if gap := f.Start - iv.end; gap >= 0 && gap < rest {
				cost += float64(rest - gap)
			}
		}
	}
	// The organiser's prefers.
	for _, rule := range r.preferByIdx[idx] {
		if rule.Kind == RuleRole && rule.Event == f.Event {
			if rule.Role == role {
				cost -= 200
			}
			continue
		}
		if rule.breaks(f) {
			cost += 200
		}
	}
	return cost
}

// RotaReport is how the rota meets its goals.
type RotaReport struct {
	Short   []string    // seats no one could take, a line a flight
	Empty   int         // seats no one could take, in all
	OwnClub []ClubCount // times each club's officials judged a flight with their club's gymnasts in
	Busiest []Workload  // who officiates most
	Broken  []string    // the organiser's rules about people that aren't kept
}

// ClubCount is a club and a number of times.
type ClubCount struct {
	Club  string
	Times int
}

// Workload is a person's officiating; Name is as their seat names them
// (Duty.Name).
type Workload struct {
	Person, Name string
	Duties       int
	Minutes      int
}

// RotaReport reports on the rota, a seat at a time over the flights one
// person holds it for (an event's, as a rule). clubs are each entry's club;
// officials are the people who can officiate.
func (s Schedule) RotaReport(clubs map[string]string, officials []RotaPerson) RotaReport {
	var rr RotaReport
	clubOf := map[string]string{}
	for _, p := range officials {
		clubOf[p.Key] = p.Club
	}
	own := map[string]int{}
	work := map[string]*Workload{}
	type seats struct {
		label string
		short map[string]int
	}
	var shorts []*seats
	shortAt := map[string]*seats{}
	held := func(d Duty, label string, minutes int, in map[string]bool) {
		person, role := d.Person, d.Role
		if person == "" {
			if shortAt[label] == nil {
				shortAt[label] = &seats{label: label, short: map[string]int{}}
				shorts = append(shorts, shortAt[label])
			}
			shortAt[label].short[role]++
			rr.Empty++
			return
		}
		w := work[person]
		if w == nil {
			w = &Workload{Person: person}
			work[person] = w
		}
		w.Name = cmp.Or(w.Name, d.Name)
		w.Duties++
		w.Minutes += minutes
		if c := clubOf[person]; c != "" && in[c] && isJudge(role) {
			own[c]++
		}
	}
	for _, st := range s.seatStretches() {
		iv := s.span(st)
		in := map[string]bool{}
		for _, i := range st.flights {
			for _, id := range s.Flights[i].Entries {
				in[clubs[id]] = true
			}
		}
		d := s.Flights[st.flights[0]].Officials[st.seat]
		held(d, s.label(st), iv.end-iv.start, in)
	}
	for _, b := range s.Blocks {
		for _, d := range b.Officials {
			held(d, b.Name+" on "+strings.Join(b.Areas, ", "), b.End-b.Start, nil)
		}
	}
	for _, sh := range shorts {
		var parts []string
		for _, role := range Roles {
			if n := sh.short[role]; n > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", n, strings.ToLower(roleNames[role])+plural(n)))
			}
		}
		rr.Short = append(rr.Short, fmt.Sprintf("%s: no one for %s", sh.label, JoinList(parts)))
	}
	for c, n := range own {
		rr.OwnClub = append(rr.OwnClub, ClubCount{c, n})
	}
	slices.SortFunc(rr.OwnClub, func(a, b ClubCount) int { return cmp.Or(b.Times-a.Times, strings.Compare(a.Club, b.Club)) })
	for _, w := range work {
		rr.Busiest = append(rr.Busiest, *w)
	}
	slices.SortFunc(rr.Busiest, func(a, b Workload) int { return cmp.Or(b.Minutes-a.Minutes, strings.Compare(a.Person, b.Person)) })
	rr.Busiest = rr.Busiest[:min(len(rr.Busiest), 5)]

	for _, rule := range s.Setup.Rules {
		if personRule(rule.Kind) && s.personRuleBroken(rule) {
			rr.Broken = append(rr.Broken, rule.Describe(s.Setup.Days))
		}
	}
	return rr
}

// personRuleBroken says whether the rota breaks one of the organiser's rules
// about a person (a role, off, hours).
func (s Schedule) personRuleBroken(rule Rule) bool {
	jobs, _ := s.jobs()
	broken := false
	for i, f := range jobs {
		if i < len(s.Flights) && !s.Offers(f.Event) {
			continue
		}
		has, inRole := false, false
		for _, d := range f.Officials {
			if d.Person == rule.Person {
				has, inRole = true, inRole || d.Role == rule.Role
			}
		}
		if rule.Kind == RuleRole {
			broken = broken || (f.Event == rule.Event && !inRole)
			continue
		}
		if b, _ := s.breaksPersonRule(rule, f, rule.Person); has && b {
			broken = true
		}
	}
	return broken
}

// seatStretches are every flight's seats, each in the stretch one person
// (or no one) holds it for: the rest of its event's run, or its flight.
func (s Schedule) seatStretches() []stretch {
	var out []stretch
	for i, f := range s.Flights {
		if !s.Offers(f.Event) {
			continue // no panel is kept for an event no longer offered
		}
		for seat := range f.Officials {
			if prev := s.before(i); prev >= 0 && seat < len(s.Flights[prev].Officials) && s.Flights[prev].Officials[seat].same(f.Officials[seat]) {
				continue // in the stretch that starts earlier
			}
			out = append(out, s.stretchFrom(i, seat))
		}
	}
	return out
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// SetBlockDuty gives a seat on blocked time's panel to a person, by key and
// name ("" to empty it).
func (s *Schedule) SetBlockDuty(block, seat int, person, name string) bool {
	if block < 0 || block >= len(s.Blocks) || seat < 0 || seat >= len(s.Blocks[block].Officials) {
		return false
	}
	s.Blocks[block].Officials[seat].give(person, name)
	return true
}

// same says whether two seats are the same role held by the same person.
func (d Duty) same(o Duty) bool { return d.Role == o.Role && d.Person == o.Person }

// give gives the seat to a person, by key and name ("" to empty it).
func (d *Duty) give(person, name string) {
	if person == "" {
		name = ""
	}
	d.Person, d.Name = person, name
}

// SetDuty gives a seat on a flight's panel to a person, by key and name (""
// to empty it), for all the flights of its event whoever has it now holds
// it for.
func (s *Schedule) SetDuty(flight, seat int, person, name string) bool {
	if flight < 0 || flight >= len(s.Flights) || seat < 0 || seat >= len(s.Flights[flight].Officials) {
		return false
	}
	start := flight
	for prev := s.before(start); prev >= 0 && seat < len(s.Flights[prev].Officials) && s.Flights[prev].Officials[seat].same(s.Flights[flight].Officials[seat]); prev = s.before(start) {
		start = prev
	}
	for _, i := range s.stretchFrom(start, seat).flights {
		s.Flights[i].Officials[seat].give(person, name)
	}
	return true
}

// RotaProblems are what manual changes (to flights or seats) have broken in the
// rota: someone officiating while competing or officiating elsewhere, or in a
// role they can't take. people are each entry's people; names name people.
func (s Schedule) RotaProblems(people map[string][]string, officials []RotaPerson, names map[string]string) []string {
	var out []string
	for _, b := range s.RotaBreaks(people, officials, names) {
		out = append(out, b.Line)
	}
	return out
}

// RotaBreaks are RotaProblems as breaks, for Breaks' company.
func (s Schedule) RotaBreaks(people map[string][]string, officials []RotaPerson, names map[string]string) []Break {
	out, name := s.holderBreaks(officials, names)
	seen := map[string]bool{}
	for _, b := range out {
		seen[b.Line] = true
	}
	add := func(person string, rank int, msg string) {
		if !seen[msg] {
			seen[msg] = true
			out = append(out, Break{Line: msg, Person: person, Rank: rank})
		}
	}
	jobs, _ := s.jobs()
	for i, f := range jobs {
		if i < len(s.Flights) && !s.Offers(f.Event) {
			continue
		}
		iv := interval{f.Day, f.Start, f.End}
		seated := map[string]bool{}
		for _, d := range f.Officials {
			if d.Person == "" {
				continue
			}
			if seated[d.Person] {
				add(d.Person, TwoPlaces, fmt.Sprintf("%s has two seats on %s's panel", name(d), f.Name()))
			}
			seated[d.Person] = true
			for j, g := range jobs {
				if !overlaps(iv, interval{g.Day, g.Start, g.End}) {
					continue
				}
				for _, id := range g.Entries {
					if slices.Contains(people[id], d.Person) {
						add(d.Person, TwoPlaces, fmt.Sprintf("%s officiates %s while competing in %s", name(d), f.Name(), g.Name()))
					}
				}
				if j > i {
					for _, e := range g.Officials {
						if e.Person == d.Person {
							add(d.Person, TwoPlaces, fmt.Sprintf("%s officiates %s and %s at once", name(d), f.Name(), g.Name()))
						}
					}
				}
			}
		}
	}
	return out
}

// HolderBreaks are the seats whose holders can't have them any more: gone
// from the officials (they withdrew, their entry was removed, their club
// stopped sending their offer), or no longer offering, or qualified for,
// the seat's role. A seat is given to someone who can take it, so these are
// changes since, for the organiser to see to. names names people by key.
func (s Schedule) HolderBreaks(officials []RotaPerson, names map[string]string) []Break {
	out, _ := s.holderBreaks(officials, names)
	return out
}

// holderBreaks are HolderBreaks, and how they name a seat's holder: as the
// officials or names have them, else as named when given the seat.
func (s Schedule) holderBreaks(officials []RotaPerson, names map[string]string) ([]Break, func(Duty) string) {
	byKey := map[string]RotaPerson{}
	for _, p := range officials {
		byKey[p.Key] = p
	}
	name := func(d Duty) string {
		return cmp.Or(names[d.Person], byKey[d.Person].Name, d.Name, "Someone")
	}
	var out []Break
	seen := map[string]bool{}
	add := func(person string, msg string) {
		if !seen[msg] {
			seen[msg] = true
			out = append(out, Break{Line: msg, Person: person, Rank: MustBreak})
		}
	}
	check := func(d Duty, where, event string, block bool) {
		if d.Person == "" {
			return
		}
		if p, ok := byKey[d.Person]; !ok {
			add(d.Person, fmt.Sprintf("%s isn't an official any more (%s, %s)", name(d), RoleWord(d.Role), where))
		} else if (!block && !p.Can(d.Role, event)) || (block && !p.CanAny(d.Role)) {
			add(d.Person, fmt.Sprintf("%s can't take the %s seat at %s: %s", name(d), RoleWord(d.Role), event, p.whyNot(d.Role)))
		}
	}
	for _, st := range s.seatStretches() { // a line for the flights they hold it for, not each
		f := s.Flights[st.flights[0]]
		check(f.Officials[st.seat], s.stretchName(st), f.Event, false)
	}
	for _, b := range s.Blocks {
		for _, d := range b.Officials {
			check(d, b.Name, b.Name, true)
		}
	}
	return out, name
}

// RoleWord is a role's name inside a sentence: lower case, but where it
// starts with an abbreviation ("HD judge").
func RoleWord(r string) string {
	name := RoleName(r)
	if len(name) > 1 && name[1] >= 'A' && name[1] <= 'Z' {
		return name
	}
	return strings.ToLower(name[:1]) + name[1:]
}
