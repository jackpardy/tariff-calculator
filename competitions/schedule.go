package competitions

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"time"
)

// The scheduler (ADR 0005 Decisions 6–10 and 13): a competition's flights,
// placed at times on the venue's named areas across its days, around blocked
// time, keeping the organiser's rules, never putting a person in two places
// at once, and finishing each day by its end. Each event's flights go as one
// run, back to back on one area and day, so one panel can judge them all
// (ADR 0006). What can't be placed is reported, not forced.

// Area is one of the venue's named areas: a trampoline panel (which also
// runs synchro), a tumbling track or a DMT.
type Area struct {
	Name       string `json:"name"`
	Discipline string `json:"discipline"` // Trampoline, Tumbling or DMT
}

// AreaDiscipline is the discipline of the areas that run a discipline:
// trampoline for synchro.
func AreaDiscipline(discipline string) string {
	if discipline == Synchro {
		return Trampoline
	}
	return discipline
}

// runs says whether an area runs a discipline: synchro on trampolines.
func (a Area) runs(discipline string) bool {
	return a.Discipline == AreaDiscipline(discipline)
}

// Day is one of the competition's days, with its strict end.
type Day struct {
	Name  string   `json:"name"`            // e.g. "Friday"
	Start string   `json:"start"`           // "09:00"
	End   string   `json:"end"`             // "18:00": everything finishes by then
	Areas []string `json:"areas,omitempty"` // the areas in use; none for all
}

// uses says whether a day uses an area.
func (d Day) uses(area string) bool { return len(d.Areas) == 0 || slices.Contains(d.Areas, area) }

// Hours are when the day starts and ends, in minutes since midnight (0 for a
// time that can't be read; Setup.Check reports it).
func (d Day) Hours() (start, end int) {
	start, _ = clock(d.Start)
	end, _ = clock(d.End)
	return start, end
}

// Block is blocked time: lunch, awards, warm-ups, or an ad hoc event taking
// entries on the day. It's at a fixed time, or anywhere within a window.
type Block struct {
	Name    string   `json:"name"`
	Minutes int      `json:"minutes"`
	Day     int      `json:"day"`             // which day (0-based)
	Areas   []string `json:"areas,omitempty"` // the areas it takes; none for all
	At      string   `json:"at,omitempty"`    // a fixed start, "12:30"
	From    string   `json:"from,omitempty"`  // or a window: between From
	To      string   `json:"to,omitempty"`    // and To it starts and ends
	// Officials it needs, as a flight's panel does (an ad hoc event's judges,
	// say); none for lunch.
	Officials Panel `json:"officials,omitzero"`
}

// Rule kinds: an event on an area or day, an event before another, or two
// events never at the same time; and for officials, a person in a role at an
// event, a person not officiating (at an event, or at all), or a person
// officiating on a day only between two times.
const (
	RuleArea   = "area"
	RuleDay    = "day"
	RuleBefore = "before"
	RuleApart  = "apart"
	RuleRole   = "role"
	RuleOff    = "off"
	RuleHours  = "hours"
)

// personRule says whether a rule is about an official.
func personRule(kind string) bool { return kind == RuleRole || kind == RuleOff || kind == RuleHours }

// Rule is one of the organiser's rules, a must (never broken) or a prefer
// (a cost if broken).
type Rule struct {
	Kind   string `json:"kind"`
	Must   bool   `json:"must,omitempty"`
	Event  string `json:"event"`
	Event2 string `json:"event2,omitempty"` // RuleBefore, RuleApart
	Area   string `json:"area,omitempty"`   // RuleArea
	Day    int    `json:"day,omitempty"`    // RuleDay, RuleHours
	Person string `json:"person,omitempty"` // RuleRole, RuleOff, RuleHours: their key
	Name   string `json:"name,omitempty"`   // and their name
	Role   string `json:"role,omitempty"`   // RuleRole
	From   string `json:"from,omitempty"`   // RuleHours: "" for the day's start
	To     string `json:"to,omitempty"`     // RuleHours: "" for the day's end
}

// Describe says what a rule says, e.g. "Synchro BUCS L3 on Panel 2 (must)".
func (r Rule) Describe(days []Day) string {
	var out string
	day := fmt.Sprintf("day %d", r.Day+1)
	if r.Day >= 0 && r.Day < len(days) && days[r.Day].Name != "" {
		day = days[r.Day].Name
	}
	switch r.Kind {
	case RuleArea:
		out = r.Event + " on " + r.Area
	case RuleDay:
		out = r.Event + " on " + day
	case RuleRole:
		out = r.Name + " " + roleVerbs[r.Role] + " " + r.Event
	case RuleOff:
		out = r.Name + " doesn't officiate"
		if r.Event != "" {
			out += " at " + r.Event
		}
	case RuleHours:
		out = r.Name + " officiates on " + day + " only"
		switch {
		case r.From != "" && r.To != "":
			out += " between " + r.From + " and " + r.To
		case r.From != "":
			out += " from " + r.From
		default:
			out += " until " + r.To
		}
	case RuleBefore:
		out = r.Event + " before " + r.Event2
	case RuleApart:
		out = r.Event + " and " + r.Event2 + " not at the same time"
	}
	if r.Must {
		return out + " (must)"
	}
	return out + " (prefer)"
}

// Timings are a discipline's settings (Decision 13, roadmap 15). A flight is
// its changeover, then its warm-up (its gymnasts times WarmUp, but no less
// than LeastWarmUp), then its competing (its gymnasts times PerCompetitor),
// each rounded up to a whole minute. Timetables saved before warm-up had
// figures of its own read with none, so "between" was warm-up and changeover
// together and is the changeover now.
type Timings struct {
	WarmUp        float64 `json:"warm_up,omitempty"`       // minutes warming up per competitor
	LeastWarmUp   int     `json:"least_warm_up,omitempty"` // the least warm-up a flight has, in minutes
	PerCompetitor float64 `json:"per_competitor"`          // minutes competing, all their turns (a pair, for synchro)
	Between       int     `json:"between"`                 // the changeover before each flight, in minutes
	MaxFlight     int     `json:"max_flight"`              // the most in a flight
}

// EventTimes are an event's own warm-up and competing figures, in place of
// its discipline's; the changeover and largest flight stay the discipline's.
type EventTimes struct {
	WarmUp        float64 `json:"warm_up,omitempty"`
	LeastWarmUp   int     `json:"least_warm_up,omitempty"`
	PerCompetitor float64 `json:"per_competitor"`
}

// lengths are the warm-up and competing, in whole minutes, the timings give
// a flight of n.
func (t Timings) lengths(n int) (warmUp, competing int) {
	warmUp = max(t.LeastWarmUp, int(math.Ceil(float64(n)*t.WarmUp)))
	return warmUp, int(math.Ceil(float64(n) * t.PerCompetitor))
}

// DefaultTimings are a discipline's defaults: 5 minutes per gymnast for
// trampoline's two rounds (British Gymnastics allows 4½–6½), 2½ per synchro
// pair, who do one routine, and 2 for tumbling's and DMT's two passes, until
// better figures are known.
func DefaultTimings(discipline string) Timings {
	switch discipline {
	case Tumbling, DMT:
		return Timings{PerCompetitor: 2, Between: 10, MaxFlight: 15}
	case Synchro:
		return Timings{PerCompetitor: 2.5, Between: 10, MaxFlight: 12}
	}
	return Timings{PerCompetitor: 5, Between: 10, MaxFlight: 12}
}

// Setup is everything the organiser plans with.
type Setup struct {
	Areas   []Area             `json:"areas"`
	Days    []Day              `json:"days"`
	Blocks  []Block            `json:"blocks,omitempty"`
	Rules   []Rule             `json:"rules,omitempty"`
	Timings map[string]Timings `json:"timings,omitempty"` // by discipline; missing: the defaults
	// EventTimes are events' own figures, by event (as Rule.Event names it);
	// an event without is timed by its discipline's.
	EventTimes map[string]EventTimes `json:"event_times,omitempty"`
	// Rest is the minutes wanted between a person's turns, so one running long
	// doesn't make them late for the next; RestMust makes it a must.
	Rest     int   `json:"rest,omitempty"`
	RestMust bool  `json:"rest_must,omitempty"`
	Separate Split `json:"separate"` // levels with separate men's and women's flights
	// AcrossBreaks lets an event's run pause for blocked time on its area
	// (lunch, say) and finish afterwards; otherwise it's all before or after.
	AcrossBreaks bool `json:"across_breaks,omitempty"`
}

// TimingsFor are a discipline's timings.
func (s Setup) TimingsFor(discipline string) Timings {
	if t, ok := s.Timings[discipline]; ok {
		return t
	}
	return DefaultTimings(discipline)
}

// TimingsForEvent are the timings an event's flights go by: its discipline's,
// with the event's own warm-up and competing figures where it has them.
func (s Setup) TimingsForEvent(discipline, event string) Timings {
	t := s.TimingsFor(discipline)
	if e, ok := s.EventTimes[event]; ok {
		t.WarmUp, t.LeastWarmUp, t.PerCompetitor = e.WarmUp, e.LeastWarmUp, e.PerCompetitor
	}
	return t
}

// AverageTimes are the warm-up and competing, in whole minutes, a flight's
// figures give its gymnasts (its event's, else its discipline's), leaving
// aside any times of its own.
func (s Setup) AverageTimes(f ScheduledFlight) (warmUp, competing int) {
	return s.TimingsForEvent(f.Discipline, f.Event).lengths(len(f.Entries))
}

// FlightTimes are a flight's changeover, warm-up and competing, in whole
// minutes: its own warm-up and competing where it has them, else what the
// averages give. Its length is the three together.
func (s Setup) FlightTimes(f ScheduledFlight) (changeover, warmUp, competing int) {
	warmUp, competing = s.AverageTimes(f)
	if f.WarmUpMinutes != nil {
		warmUp = *f.WarmUpMinutes
	}
	if f.CompetingMinutes != nil {
		competing = *f.CompetingMinutes
	}
	return s.TimingsFor(f.Discipline).Between, warmUp, competing
}

// lead is how far into a flight competing starts: its changeover and warm-up.
func (s Setup) lead(f ScheduledFlight) int {
	changeover, warmUp, _ := s.FlightTimes(f)
	return changeover + warmUp
}

// DefaultSetup is a starting point: one day, a trampoline panel per discipline
// the competition offers, no breaks.
func DefaultSetup(disciplines []string) Setup {
	s := Setup{Days: []Day{{Name: "Day 1", Start: "09:00", End: "18:00"}}, Rest: 20, Separate: Split{Mode: SplitAll}}
	names := map[string]string{Trampoline: "Panel", Tumbling: "Track", DMT: "DMT"}
	seen := map[string]bool{}
	for _, d := range disciplines {
		area := d
		if d == Synchro {
			area = Trampoline
		}
		if seen[area] {
			continue
		}
		seen[area] = true
		s.Areas = append(s.Areas, Area{Name: names[area] + " 1", Discipline: area})
	}
	return s
}

// clock reads "09:30" as minutes since midnight.
func clock(s string) (int, error) {
	t, err := time.Parse("15:04", strings.TrimSpace(s))
	if err != nil {
		return 0, fmt.Errorf("times should be written as 09:30, not %q", s)
	}
	return t.Hour()*60 + t.Minute(), nil
}

// Clock writes minutes since midnight as "09:30".
func Clock(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

// midnight is the end of a day, in minutes since its start: a flight has to
// finish on its own day.
const midnight = 24 * 60

// ClockOver is Clock for a time that may run past midnight, as after a long
// delay: "01:30 the next day".
func ClockOver(m int) string {
	if m <= midnight {
		return Clock(m)
	}
	return Clock(m-midnight) + " the next day"
}

// ClockRange is a start and end, "23:30–00:15 the next day" when it runs past
// midnight.
func ClockRange(start, end int) string {
	if start >= midnight {
		start -= midnight // the end says it's the next day
	}
	return Clock(start) + "–" + ClockOver(end)
}

// Check reports what's wrong with the setup, for a competition's events.
func (s Setup) Check(events []string) error {
	var errs []error
	if len(s.Days) == 0 {
		errs = append(errs, errors.New("the competition needs at least one day"))
	}
	areas := map[string]bool{}
	for _, a := range s.Areas {
		switch {
		case strings.TrimSpace(a.Name) == "":
			errs = append(errs, errors.New("every area needs a name"))
		case areas[a.Name]:
			errs = append(errs, fmt.Errorf("two areas are called %q", a.Name))
		case !slices.Contains([]string{Trampoline, Tumbling, DMT}, a.Discipline):
			errs = append(errs, fmt.Errorf("%s: unknown discipline %q", a.Name, a.Discipline))
		}
		areas[a.Name] = true
	}
	for i, d := range s.Days {
		start, err1 := clock(d.Start)
		end, err2 := clock(d.End)
		switch {
		case err1 != nil || err2 != nil:
			errs = append(errs, fmt.Errorf("day %d: times should be written as 09:30", i+1))
		case end <= start:
			errs = append(errs, fmt.Errorf("day %d ends before it starts", i+1))
		}
		for _, a := range d.Areas {
			if !areas[a] {
				errs = append(errs, fmt.Errorf("day %d uses an area %q that isn't set up", i+1, a))
			}
		}
	}
	type blockDay struct {
		name string
		day  int
	}
	named := map[blockDay]bool{}
	for _, b := range s.Blocks {
		if strings.TrimSpace(b.Name) == "" || b.Minutes <= 0 {
			errs = append(errs, errors.New("blocked time needs a name and a length"))
		}
		// A placed block is found again by its name and day, so two the
		// same would be taken for one: the second dropped without a word.
		if k := (blockDay{b.Name, b.Day}); named[k] {
			errs = append(errs, fmt.Errorf("two blocks on the same day are called %q: give each its own name", b.Name))
		} else {
			named[k] = true
		}
		if b.Day < 0 || b.Day >= len(s.Days) {
			errs = append(errs, fmt.Errorf("%s is on a day the competition doesn't have", b.Name))
		}
		if _, err := clock(b.At); b.At != "" && err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", b.Name, err))
		}
		if b.At == "" {
			from, err1 := clock(b.From)
			to, err2 := clock(b.To)
			if err1 != nil || err2 != nil || to-from < b.Minutes {
				errs = append(errs, fmt.Errorf("%s needs a fixed time, or a window at least as long as it", b.Name))
			}
		}
		for _, a := range b.Areas {
			if !areas[a] {
				errs = append(errs, fmt.Errorf("%s takes an area %q that isn't set up", b.Name, a))
			}
		}
		if err := b.Officials.check(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", b.Name, err))
		}
	}
	for _, r := range s.Rules {
		if (r.Event != "" || !personRule(r.Kind)) && !slices.Contains(events, r.Event) {
			errs = append(errs, fmt.Errorf("a rule is about an event %q the competition doesn't offer", r.Event))
		}
		if personRule(r.Kind) && r.Person == "" {
			errs = append(errs, errors.New("a rule about an official needs a person"))
		}
		switch r.Kind {
		case RuleRole:
			if !slices.Contains(Roles, r.Role) {
				errs = append(errs, fmt.Errorf("a rule gives %s an unknown role %q", r.Name, r.Role))
			}
			if r.Event == "" {
				errs = append(errs, fmt.Errorf("a rule about %s's role needs an event", r.Name))
			}
		case RuleOff:
		case RuleHours:
			from, err1 := clock(r.From)
			to, err2 := clock(r.To)
			switch {
			case r.Day < 0 || r.Day >= len(s.Days):
				errs = append(errs, fmt.Errorf("a rule about %s is on a day the competition doesn't have", r.Name))
			case r.From == "" && r.To == "":
				errs = append(errs, fmt.Errorf("a rule about %s's hours needs a time", r.Name))
			case (r.From != "" && err1 != nil) || (r.To != "" && err2 != nil):
				errs = append(errs, fmt.Errorf("a rule about %s: times should be written as 09:30", r.Name))
			case r.From != "" && r.To != "" && to <= from:
				errs = append(errs, fmt.Errorf("a rule about %s's hours ends before it starts", r.Name))
			}
		case RuleArea:
			if !areas[r.Area] {
				errs = append(errs, fmt.Errorf("a rule puts %s on an area %q that isn't set up", r.Event, r.Area))
			}
		case RuleDay:
			if r.Day < 0 || r.Day >= len(s.Days) {
				errs = append(errs, fmt.Errorf("a rule puts %s on a day the competition doesn't have", r.Event))
			}
		case RuleBefore, RuleApart:
			if !slices.Contains(events, r.Event2) || r.Event2 == r.Event {
				errs = append(errs, fmt.Errorf("a rule about %s needs another event", r.Event))
			}
		default:
			errs = append(errs, fmt.Errorf("unknown rule %q", r.Kind))
		}
	}
	for d, t := range s.Timings {
		if !warmUpAndCompeting(t.WarmUp, t.LeastWarmUp, t.PerCompetitor) || t.Between < 0 || t.Between > 120 || t.MaxFlight < 1 || t.MaxFlight > 60 {
			errs = append(errs, fmt.Errorf("%s's timings are out of range", DisciplineName(d)))
		}
	}
	for _, ev := range slices.Sorted(maps.Keys(s.EventTimes)) {
		t := s.EventTimes[ev]
		switch {
		case !slices.Contains(events, ev):
			errs = append(errs, fmt.Errorf("times of its own are for an event %q the competition doesn't offer", ev))
		case !warmUpAndCompeting(t.WarmUp, t.LeastWarmUp, t.PerCompetitor):
			errs = append(errs, fmt.Errorf("%s's own times are out of range", ev))
		}
	}
	if s.Rest < 0 || s.Rest > 240 {
		errs = append(errs, errors.New("rest should be from 0 to 240 minutes"))
	}
	return errors.Join(errs...)
}

// warmUpAndCompeting says whether warm-up and competing figures are in range:
// up to 30 minutes per competitor (some competing), and a least warm-up up
// to 120.
func warmUpAndCompeting(warmUp float64, least int, competing float64) bool {
	return warmUp >= 0 && warmUp <= 30 && least >= 0 && least <= 120 && competing > 0 && competing <= 30
}

// ScheduledFlight is a flight placed on an area at a time.
type ScheduledFlight struct {
	// ID is the flight's own, given when it's planned (Identify) and kept
	// through every change: moving, redrawing and renumbering it. What
	// happens to it on the day is kept by it (FlightKey).
	ID string `json:"id,omitempty"`
	Flight
	Discipline string `json:"discipline,omitempty"`
	Day        int    `json:"day"`
	Area       string `json:"area"`
	Start      int    `json:"start"` // minutes since midnight, when its warm-up starts (its changeover first)
	End        int    `json:"end"`
	// CompetingAt is when its competing starts, after its changeover and
	// warm-up; 0 in a timetable saved before it was kept (CompetingStarts).
	CompetingAt int    `json:"competing_at,omitempty"`
	Officials   []Duty `json:"officials,omitempty"` // its panel's seats, from the rota
	// Its own warm-up and competing, in minutes all told, set by the
	// organiser in place of what the averages give; nil for the averages.
	WarmUpMinutes    *int `json:"warm_up_minutes,omitempty"`
	CompetingMinutes *int `json:"competing_minutes,omitempty"`
}

// CompetingStarts is when a flight's competing starts. A flight in a
// timetable saved before that was kept starts competing after its
// changeover, by the setup it's in, and never after it ends.
func (f ScheduledFlight) CompetingStarts(setup Setup) int {
	if f.CompetingAt > 0 {
		return f.CompetingAt
	}
	return min(f.Start+setup.TimingsFor(f.Discipline).Between, f.End)
}

// OwnTimes says whether a flight has times of its own, either of them.
func (f ScheduledFlight) OwnTimes() bool { return f.WarmUpMinutes != nil || f.CompetingMinutes != nil }

// ScheduledBlock is blocked time placed on its areas.
type ScheduledBlock struct {
	Name      string   `json:"name"`
	Day       int      `json:"day"`
	Areas     []string `json:"areas"`
	Start     int      `json:"start"`
	End       int      `json:"end"`
	Officials []Duty   `json:"officials,omitempty"` // its seats, from the rota, if it needs officials
}

// Schedule is the timetable: the setup it was planned with, every flight and
// block placed, and what couldn't be.
type Schedule struct {
	Setup          Setup             `json:"setup"`
	Flights        []ScheduledFlight `json:"flights"`
	Blocks         []ScheduledBlock  `json:"blocks,omitempty"`
	Unplaced       []ScheduledFlight `json:"unplaced,omitempty"` // flights that fit nowhere
	UnplacedBlocks []string          `json:"unplaced_blocks,omitempty"`
	Published      bool              `json:"published,omitempty"`
	Planned        bool              `json:"planned,omitempty"` // planned at least once
	Stale          bool              `json:"stale,omitempty"`   // the setup changed since it was planned
	// offered is the events the competition offers (SetOffered), where known;
	// nil means every event is. Not saved: it's set when the competition is read.
	offered []string
}

// SchedEntry is an entry as the scheduler needs it: its event, discipline,
// category and club, and the people in it (one, or a synchro pair), by a key
// that's the same wherever the same person appears.
type SchedEntry struct {
	PlanEntry
	Discipline string
	People     []string
}

// interval is a span of minutes on a day.
type interval struct{ day, start, end int }

func overlaps(a, b interval) bool { return a.day == b.day && a.start < b.end && b.start < a.end }

// planner is one attempt at a schedule.
type planner struct {
	setup       Setup
	areas       []Area
	days        [][2]int              // each day's start and end
	busy        map[string][]interval // by area
	people      [][]interval          // by dense person index
	staffJudges map[string][]int      // by event: dense person indices of judges
	staffNeed   map[string]int        // by discipline
	placed      []ScheduledFlight
	blocks      []ScheduledBlock
	byEvent     map[string][]ScheduledFlight
	cost        float64
}

// runPlan holds the invariant per-run data precomputed once across all
// scheduling attempts.
type runPlan struct {
	flights  []ScheduledFlight
	whos     [][]int  // unique person indices per flight
	whoHas   [][]bool // per flight: person index in flight (when staff != nil)
	allHas   []bool   // union of all flights in run (when staff != nil)
	lengths  []int    // setup.duration per flight
	leads    []int    // setup.lead per flight
	totalLen int      // sum of lengths
}

// flightsOf builds each event's flights, in event order, with their people.
func flightsOf(entries []SchedEntry, eventOrder []string, setup Setup, rng *rand.Rand) ([]ScheduledFlight, map[string][]string) {
	people := map[string][]string{}
	discipline := map[string]string{}
	var plan []PlanEntry
	for _, e := range entries {
		people[e.ID] = e.People
		discipline[e.Level] = e.Discipline
		plan = append(plan, e.PlanEntry)
	}
	var out []ScheduledFlight
	for _, g := range groups(plan, eventOrder, setup.Separate) {
		d := discipline[g.level]
		for _, f := range flightsFor(g, setup.TimingsFor(d).MaxFlight, rng) {
			out = append(out, ScheduledFlight{Flight: f, Discipline: d})
		}
	}
	return out, people
}

// duration is how long a flight takes, in whole minutes: its changeover,
// warm-up and competing (FlightTimes).
func (s Setup) duration(f ScheduledFlight) int {
	changeover, warmUp, competing := s.FlightTimes(f)
	return changeover + warmUp + competing
}

// Staffing is who may judge each event, so that flights go where enough of
// them are free (not competing), and how many judges each discipline's
// panel needs.
type Staffing struct {
	Judges map[string][]string // by event: the keys of the people who may judge it
	Need   map[string]int      // by discipline
}

// PlanSchedule schedules the entries: each event's flights, placed around blocked
// time, keeping the rules and people's clashes, as early as they can go. It
// tries several orders (deterministically, from seed) and keeps the best.
func PlanSchedule(entries []SchedEntry, eventOrder []string, setup Setup, seed uint64) Schedule {
	return PlanStaffed(entries, eventOrder, setup, nil, seed)
}

// PlanStaffed is PlanSchedule, also preferring times when enough of each
// event's judges are free to fill its panel.
func PlanStaffed(entries []SchedEntry, eventOrder []string, setup Setup, staff *Staffing, seed uint64) Schedule {
	return planStaffed(entries, eventOrder, setup, staff, seed, nil)
}

// planStaffed is PlanStaffed; keep, if any, gives the flights IDs and own
// times once they're made, before they're placed.
func planStaffed(entries []SchedEntry, eventOrder []string, setup Setup, staff *Staffing, seed uint64, keep func([]ScheduledFlight)) Schedule {
	rng := rand.New(rand.NewPCG(seed, 7))
	flights, people := flightsOf(entries, eventOrder, setup, rng)
	if keep != nil {
		keep(flights)
	}
	runs := runsOf(flights)
	// Assign dense integer indices to every competitor and judge, and
	// precompute invariant per-run data once across all 40 attempts.
	personIdx := map[string]int{}
	idxOf := func(key string) int {
		if id, ok := personIdx[key]; ok {
			return id
		}
		id := len(personIdx)
		personIdx[key] = id
		return id
	}
	for _, run := range runs {
		for _, f := range run {
			for _, id := range f.Entries {
				for _, person := range people[id] {
					idxOf(person)
				}
			}
		}
	}
	var staffJudges map[string][]int
	var staffNeed map[string]int
	if staff != nil {
		staffJudges = make(map[string][]int, len(staff.Judges))
		staffNeed = staff.Need
		for ev, keys := range staff.Judges {
			ids := make([]int, len(keys))
			for i, k := range keys {
				ids[i] = idxOf(k)
			}
			staffJudges[ev] = ids
		}
	}
	numPeople := len(personIdx)
	runPlans := make([]runPlan, len(runs))
	for i, run := range runs {
		rp := runPlan{
			flights: run,
			whos:    make([][]int, len(run)),
			lengths: make([]int, len(run)),
			leads:   make([]int, len(run)),
		}
		if staff != nil {
			rp.whoHas = make([][]bool, len(run))
			rp.allHas = make([]bool, numPeople)
		}
		seen := make([]bool, numPeople)
		for k, f := range run {
			clear(seen)
			var who []int
			for _, id := range f.Entries {
				for _, person := range people[id] {
					pi := personIdx[person]
					if !seen[pi] {
						seen[pi] = true
						who = append(who, pi)
					}
				}
			}
			rp.whos[k] = who
			if staff != nil {
				has := make([]bool, numPeople)
				for _, pi := range who {
					has[pi] = true
					rp.allHas[pi] = true
				}
				rp.whoHas[k] = has
			}
			rp.lengths[k] = setup.duration(f)
			rp.leads[k] = setup.lead(f)
			rp.totalLen += rp.lengths[k]
		}
		runPlans[i] = rp
	}
	days := make([][2]int, len(setup.Days))
	for i, d := range setup.Days {
		start, end := d.Hours()
		days[i] = [2]int{start, end}
	}
	// Longest first packs the days best, after the events a must ties to a
	// day or area, which have least choice.
	longest := make([]int, len(runs))
	isTied := make([]bool, len(runs))
	for i := range longest {
		longest[i] = i
		isTied[i] = slices.ContainsFunc(setup.Rules, func(r Rule) bool {
			return r.Must && r.Event == runs[i][0].Event && (r.Kind == RuleDay || r.Kind == RuleArea)
		})
	}
	slices.SortStableFunc(longest, func(a, b int) int { return runPlans[b].totalLen - runPlans[a].totalLen })
	slices.SortStableFunc(longest, func(a, b int) int {
		if isTied[a] == isTied[b] {
			return 0
		}
		if isTied[a] {
			return -1
		}
		return 1
	})
	var best *planner
	var bestUnplaced []ScheduledFlight
	var squeaky []int // the last order that missed something, what it missed moved first
	for attempt := range 40 {
		var order []int
		switch {
		case attempt == 0:
			order = slices.Clone(longest)
		case attempt == 1: // the events' order
			order = make([]int, len(runs))
			for i := range runs {
				order[i] = i
			}
		case squeaky != nil && attempt%2 == 1:
			order = slices.Clone(squeaky)
		default: // longest first, jumbled a little
			order = slices.Clone(longest)
			weight := make([]float64, len(runs))
			for i := range runs {
				weight[i] = float64(runPlans[i].totalLen) * (1 + 0.3*rng.Float64())
			}
			slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(weight[b], weight[a]) })
		}
		order = beforeOrder(order, runs, setup.Rules)
		var jumble *rand.Rand
		if attempt >= 2 {
			jumble = rng
		}
		p := newPlanner(setup, days, numPeople, staffJudges, staffNeed, jumble)
		var unplaced []ScheduledFlight
		var missed []int
		for _, i := range order {
			if !p.placeRun(&runPlans[i]) {
				unplaced = append(unplaced, runs[i]...)
				missed = append(missed, i)
			}
		}
		if len(missed) > 0 {
			squeaky = append(slices.Clone(missed), slices.DeleteFunc(slices.Clone(order), func(i int) bool { return slices.Contains(missed, i) })...)
		}
		p.cost += float64(len(unplaced)) * 1e6
		if best == nil || p.cost < best.cost {
			best, bestUnplaced = p, unplaced
		}
	}
	out := Schedule{Setup: setup, Flights: best.placed, Blocks: best.blocks, Unplaced: bestUnplaced, Planned: true}
	for _, b := range setup.Blocks {
		found := false
		for _, sb := range best.blocks {
			found = found || sb.Name == b.Name && sb.Day == b.Day
		}
		if !found {
			out.UnplacedBlocks = append(out.UnplacedBlocks, b.Name)
		}
	}
	sortFlights(out.Flights)
	out.number()
	out.OrderForRest(people)
	ids := rand.New(rand.NewPCG(seed, 13)) // from the seed, so a plan is the same each time
	out.identify(ids.Uint64)
	return out
}

// runsOf groups flights into runs: each event's flights (each of its men
// and women, where they fly separately), in order. One panel judges a run
// (ADR 0006 Decision 1).
func runsOf(flights []ScheduledFlight) [][]ScheduledFlight {
	var out [][]ScheduledFlight
	at := map[string]int{}
	for _, f := range flights {
		i, ok := at[f.Group()]
		if !ok {
			i = len(out)
			at[f.Group()] = i
			out = append(out, nil)
		}
		out[i] = append(out[i], f)
	}
	return out
}

// beforeOrder moves runs (by index) so every "before" must's first event
// comes ahead of its second, keeping the order otherwise. (A prefer is
// scored instead.)
func beforeOrder(order []int, runs [][]ScheduledFlight, rules []Rule) []int {
	rank := map[string]int{}
	for i := 0; i < len(rules)+1; i++ {
		for _, r := range rules {
			if r.Kind == RuleBefore && r.Must && rank[r.Event2] <= rank[r.Event] {
				rank[r.Event2] = rank[r.Event] + 1
			}
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return rank[runs[a][0].Event] - rank[runs[b][0].Event] })
	return order
}

// newPlanner starts an attempt with the blocks placed; with rng, windowed
// blocks try a random time in their window first.
func newPlanner(setup Setup, days [][2]int, numPeople int, staffJudges map[string][]int, staffNeed map[string]int, rng *rand.Rand) *planner {
	p := &planner{
		setup: setup, areas: setup.Areas, days: days,
		busy:        make(map[string][]interval, len(setup.Areas)),
		people:      make([][]interval, numPeople),
		staffJudges: staffJudges,
		staffNeed:   staffNeed,
		byEvent:     map[string][]ScheduledFlight{},
	}
	p.placeBlocks(rng)
	return p
}

// placeBlocks puts blocked time first: fixed blocks at their time, windowed
// ones at the earliest time in their window that all their areas are free
// (with rng, from a random quarter hour in it, then round to the earliest).
func (p *planner) placeBlocks(rng *rand.Rand) {
	for _, b := range p.setup.Blocks {
		if b.Day < 0 || b.Day >= len(p.days) {
			continue
		}
		areas := b.Areas
		if len(areas) == 0 {
			for _, a := range p.areas {
				if p.setup.Days[b.Day].uses(a.Name) {
					areas = append(areas, a.Name)
				}
			}
		}
		var starts []int
		if b.At != "" {
			at, _ := clock(b.At)
			starts = []int{at}
		} else {
			from, _ := clock(b.From)
			to, _ := clock(b.To)
			for t := from; t+b.Minutes <= to; t += 5 {
				starts = append(starts, t)
			}
			if rng != nil && len(starts) > 0 {
				k := 3 * rng.IntN((len(starts)+2)/3)
				starts = append(starts[k:], starts[:k]...)
			}
		}
		for _, t := range starts {
			iv := interval{b.Day, t, t + b.Minutes}
			if t < p.days[b.Day][0] || iv.end > p.days[b.Day][1] {
				continue // blocked time sits within its day
			}
			free := true
			for _, a := range areas {
				for _, used := range p.busy[a] {
					if overlaps(iv, used) {
						free = false
						break
					}
				}
				if !free {
					break
				}
			}
			if free {
				for _, a := range areas {
					p.busy[a] = append(p.busy[a], iv)
				}
				p.blocks = append(p.blocks, ScheduledBlock{Name: b.Name, Day: b.Day, Areas: areas, Start: iv.start, End: iv.end})
				break
			}
		}
	}
}

// placeRun puts an event's flights, in order, back to back on one area and
// day (ADR 0006 Decision 2), where they fit best, if they fit anywhere.
func (p *planner) placeRun(rp *runPlan) bool {
	event := rp.flights[0].Event
	bestCost := math.Inf(1)
	var best []ScheduledFlight
	for day := range p.days {
		for _, a := range p.areas {
			if !a.runs(rp.flights[0].Discipline) || !p.setup.Days[day].uses(a.Name) || p.broken(event, a.Name, day, true) {
				continue
			}
			cand, ok := p.earliestRun(rp, a.Name, day)
			if !ok {
				continue
			}
			cost := 0.0
			for k, f := range cand {
				var whoHas []bool
				if rp.whoHas != nil {
					whoHas = rp.whoHas[k]
				}
				cost += p.score(f, rp.whos[k], whoHas)
			}
			// One panel judges the whole run: too few of its judges free
			// for all of it costs too.
			if p.staffJudges != nil {
				span := cand[0]
				span.End = cand[len(cand)-1].End
				cost += 30 * float64(p.short(span, interval{span.Day, span.Start, span.End}, rp.allHas))
			}
			if cost < bestCost {
				bestCost, best = cost, cand
			}
		}
	}
	if best == nil {
		return false
	}
	// The area is the run's from its first flight to its last, the wait for
	// a break included (where events run across breaks): another event put
	// in that wait would part the run, and one panel judges all of it.
	first, last := best[0], best[len(best)-1]
	p.busy[first.Area] = append(p.busy[first.Area], interval{first.Day, first.Start, last.End})
	for k, f := range best {
		p.placed = append(p.placed, f)
		p.byEvent[f.Event] = append(p.byEvent[f.Event], f)
		iv := interval{f.Day, f.Start, f.End}
		for _, person := range rp.whos[k] {
			p.people[person] = append(p.people[person], iv)
		}
	}
	p.cost += bestCost
	return true
}

// broken says whether putting an event on an area and day breaks a rule
// about where it goes: musts only, or prefers too.
func (p *planner) broken(event, area string, day int, mustOnly bool) bool {
	for _, r := range p.setup.Rules {
		if r.Event != event || (mustOnly && !r.Must) || (!mustOnly && r.Must) {
			continue
		}
		if (r.Kind == RuleArea && r.Area != area) || (r.Kind == RuleDay && r.Day != day) {
			return true
		}
	}
	return false
}

// earliestRun is a run laid out from the earliest start on an area and day
// that fits it before the day's end: each flight clear of the area's other
// flights and blocks, its people's other turns (and their rest, if it's a
// must), and the order rules. Flights follow each other without a gap; where
// the organiser lets events run across breaks, a flight that would overlap
// blocked time waits for it instead.
func (p *planner) earliestRun(rp *runPlan, area string, day int) ([]ScheduledFlight, bool) {
	dayStart, dayEnd := p.days[day][0], p.days[day][1]
	rest := 0
	if p.setup.RestMust {
		rest = p.setup.Rest
	}
	notBefore, notAfter, apart, ok := p.orderLimits(rp.flights[0].Event, day)
	if !ok {
		return nil, false
	}
	// Starts worth trying: where something the run must follow ends, less
	// the time before the flight it holds up.
	candidates := []int{max(dayStart, notBefore)}
	for _, iv := range p.busy[area] {
		if iv.day == day {
			candidates = append(candidates, iv.end)
		}
	}
	offset := 0
	for k := range rp.flights {
		for _, person := range rp.whos[k] {
			for _, iv := range p.people[person] {
				if iv.day == day {
					candidates = append(candidates, iv.end+rest-offset)
				}
			}
		}
		for _, iv := range apart {
			if iv.day == day {
				candidates = append(candidates, iv.end-offset)
			}
		}
		offset += rp.lengths[k]
	}
	sort.Ints(candidates)
	candidates = slices.Compact(candidates)
	endLimit := min(dayEnd, notAfter)
	laid := make([]ScheduledFlight, len(rp.flights))
	for _, t := range candidates {
		if t < dayStart || t < notBefore {
			continue
		}
		p.layoutInto(laid, rp, area, day, t)
		fits := true
		for k, f := range laid {
			if f.End > endLimit || !p.clear(interval{day, f.Start, f.End}, area, rp.whos[k], rest, apart) {
				fits = false
				break
			}
		}
		if fits {
			return laid, true
		}
	}
	return nil, false
}

// layoutInto places a run's flights one after another on an area from t into
// out; where events can run across breaks, a flight overlapping blocked time
// on the area starts after it.
func (p *planner) layoutInto(out []ScheduledFlight, rp *runPlan, area string, day, t int) {
	for k, f := range rp.flights {
		if p.setup.AcrossBreaks {
			t = p.afterBlocks(area, day, t, rp.lengths[k])
		}
		out[k] = f
		out[k].Day, out[k].Area, out[k].Start, out[k].End, out[k].CompetingAt = day, area, t, t+rp.lengths[k], t+rp.leads[k]
		t += rp.lengths[k]
	}
}

// afterBlocks is the earliest start from t that a flight of length minutes
// can have on an area without overlapping its blocked time.
func (p *planner) afterBlocks(area string, day, t, length int) int {
	for moved := true; moved; {
		moved = false
		for _, b := range p.blocks {
			if b.Day == day && slices.Contains(b.Areas, area) && t < b.End && b.Start < t+length {
				t, moved = b.End, true
			}
		}
	}
	return t
}

// orderLimits are the must rules about order for an event on a day: the
// earliest it can start and latest it can end, the times it must keep clear
// of, and whether it can go on that day at all.
func (p *planner) orderLimits(event string, day int) (notBefore, notAfter int, apart []interval, ok bool) {
	notBefore, notAfter = p.days[day][0], p.days[day][1]
	for _, r := range p.setup.Rules {
		if !r.Must {
			continue
		}
		switch {
		case r.Kind == RuleBefore && r.Event2 == event:
			for _, f := range p.byEvent[r.Event] {
				switch {
				case f.Day > day:
					return 0, 0, nil, false
				case f.Day == day && f.End > notBefore:
					notBefore = f.End
				}
			}
		case r.Kind == RuleBefore && r.Event == event:
			for _, f := range p.byEvent[r.Event2] {
				switch {
				case f.Day < day:
					return 0, 0, nil, false
				case f.Day == day && f.Start < notAfter:
					notAfter = f.Start
				}
			}
		case r.Kind == RuleApart && (r.Event == event || r.Event2 == event):
			other := r.Event2
			if other == event {
				other = r.Event
			}
			for _, f := range p.byEvent[other] {
				apart = append(apart, interval{f.Day, f.Start, f.End})
			}
		}
	}
	return notBefore, notAfter, apart, true
}

// clear says whether a span is free on an area, for the people (with rest
// either side), and apart from the events it mustn't share time with.
func (p *planner) clear(iv interval, area string, who []int, rest int, apart []interval) bool {
	for _, used := range p.busy[area] {
		if overlaps(iv, used) {
			return false
		}
	}
	wide := interval{iv.day, iv.start - rest, iv.end + rest}
	for _, person := range who {
		for _, used := range p.people[person] {
			if overlaps(wide, used) {
				return false
			}
		}
	}
	for _, used := range apart {
		if overlaps(iv, used) {
			return false
		}
	}
	return true
}

// score is how good a placement is: lower is better. Earlier is better
// (later days much worse), and each broken prefer costs.
func (p *planner) score(f ScheduledFlight, who []int, whoHas []bool) float64 {
	cost := float64(f.Day*24*60 + f.End)
	if p.broken(f.Event, f.Area, f.Day, false) {
		cost += 120
	}
	// Rest, as a prefer: each minute short costs.
	if !p.setup.RestMust && p.setup.Rest > 0 {
		for _, person := range who {
			for _, iv := range p.people[person] {
				if iv.day != f.Day {
					continue
				}
				gap := f.Start - iv.end
				if iv.start >= f.End {
					gap = iv.start - f.End
				}
				if gap < p.setup.Rest {
					cost += float64(p.setup.Rest - gap)
				}
			}
		}
	}
	// Too few of an event's judges free, this one's or one already placed at
	// the same time (whose judges this one's gymnasts would take): each judge
	// short costs.
	if p.staffJudges != nil {
		iv := interval{f.Day, f.Start, f.End}
		cost += 30 * float64(p.short(f, iv, whoHas))
		for _, g := range p.placed {
			giv := interval{g.Day, g.Start, g.End}
			if overlaps(iv, giv) {
				cost += 30 * float64(p.short(g, giv, whoHas)-p.short(g, giv, nil))
			}
		}
	}
	// Order and apart, as prefers.
	for _, r := range p.setup.Rules {
		if r.Must {
			continue
		}
		switch {
		case r.Kind == RuleBefore && r.Event2 == f.Event:
			for _, other := range p.byEvent[r.Event] {
				if other.Day > f.Day || (other.Day == f.Day && other.End > f.Start) {
					cost += 120
				}
			}
		case r.Kind == RuleBefore && r.Event == f.Event:
			for _, other := range p.byEvent[r.Event2] {
				if f.Day > other.Day || (f.Day == other.Day && f.End > other.Start) {
					cost += 120
				}
			}
		case r.Kind == RuleApart && (r.Event == f.Event || r.Event2 == f.Event):
			other := r.Event2
			if other == f.Event {
				other = r.Event
			}
			for _, o := range p.byEvent[other] {
				if overlaps(interval{o.Day, o.Start, o.End}, interval{f.Day, f.Start, f.End}) {
					cost += 120
				}
			}
		}
	}
	return cost
}

// short is how many judges a flight's panel would be short of, counting as
// busy whoever competes then, and also the people in who.
func (p *planner) short(f ScheduledFlight, iv interval, who []bool) int {
	need := p.staffNeed[f.Discipline]
	if need <= 0 {
		return 0
	}
	free := 0
	for _, key := range p.staffJudges[f.Event] {
		if who != nil && who[key] {
			continue
		}
		busy := false
		for _, used := range p.people[key] {
			if overlaps(iv, used) {
				busy = true
				break
			}
		}
		if !busy {
			free++
			if free >= need {
				return 0
			}
		}
	}
	return need - free
}

// sortFlights orders flights by day, area, then time.
func sortFlights(fs []ScheduledFlight) {
	slices.SortStableFunc(fs, func(a, b ScheduledFlight) int {
		if a.Day != b.Day {
			return a.Day - b.Day
		}
		if a.Area != b.Area {
			return strings.Compare(a.Area, b.Area)
		}
		return a.Start - b.Start
	})
}
