package competitions

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// What if there's a delay: an area (or several) held up from a time for some
// minutes. Each delayed area's later flights shift back, only as far as they
// must (slack absorbs the delay) and around blocked time; a flight that would
// then run past the day's end, or put someone in two places, moves to another
// area of its discipline if one is free, no earlier than it was. An event's
// flights stay together (ADR 0006): unless the organiser lets events run
// across breaks, the rest of a run waits for a break as one, and a run only
// moves with all of its flights still to come. The organiser
// can ease it on the held-up areas: breaks moved, shortened or worked
// through, shorter changeovers, quicker turns, bigger flights, and running
// past the end. Nothing is saved: the timetable stays as published.

// How a held-up area treats its breaks (blocked time such as lunch).
const (
	BreaksWait    = ""        // flights wait for them
	BreaksMove    = "move"    // a break moves later, keeping its length
	BreaksShorten = "shorten" // a break starts late, by up to Delay.Shorten minutes
	BreaksThrough = "through" // the area carries on through it
)

// Delay is a hold-up: on a day, from a time, for some minutes, on some areas
// (none for all of the day's), and how the organiser would ease it there.
type Delay struct {
	Day     int
	Areas   []string
	From    int // minutes since midnight
	Minutes int

	Breaks    string // BreaksWait, BreaksMove, BreaksShorten or BreaksThrough
	Shorten   int    // with BreaksShorten, the most a break can lose
	Between   *int   // minutes between flights from the delay; nil for as set up
	Quicker   int    // percent less time per competitor from the delay
	MaxFlight int    // flights of an event next to each other merge up to this many; 0 for none
	Overrun   int    // minutes the day can run past its end
}

// Eased says whether the delay eases anything.
func (d Delay) Eased() bool {
	return d.Breaks != BreaksWait || d.Between != nil || d.Quicker > 0 || d.MaxFlight > 0 || d.Overrun > 0
}

// DelayChange is a flight that starts later, or moves to another area.
type DelayChange struct {
	Flight           string
	Area, NewArea    string
	Start, NewStart  int
	End, NewEnd      int
	Moved            bool   // to another area
	PastEnd, Clashes bool   // what made it move
	After            string // the blocked time it waited for, e.g. "Lunch": it wouldn't have finished first
}

// Clash is a person needed in two flights at once.
type Clash struct {
	Person        string // their key
	First, Second string // the flights
	At            int    // when they overlap
}

// DelayReport is what a delay does to the timetable.
type DelayReport struct {
	Changes   []DelayChange
	Unplaced  []string // flights that no longer fit the day, by name
	Clashes   []Clash  // people needed in two places
	Before    []DayReport
	After     []DayReport
	ShortRest [2]int   // people with less rest than wanted, before and after
	Merged    []string // flights merged into bigger ones, e.g. "BUCS L6 Women · flights 1 and 2 on Panel 2 (22)"
	Breaks    []string // breaks moved, shortened or worked through
	// PastMidnight are the flights the delay would have finish after midnight,
	// by name: a timetable with one can't be kept (Keepable).
	PastMidnight []string
}

// Keepable says why the timetable after a delay can't be kept as the draft:
// a flight has to finish on its own day.
func (r DelayReport) Keepable() error {
	switch n := len(r.PastMidnight); {
	case n == 1:
		return errors.New("a flight would finish after midnight, so this can't be kept. Ease the delay, or first move some flights to another day")
	case n > 1:
		return fmt.Errorf("%d flights would finish after midnight, so this can't be kept. Ease the delay, or first move some flights to another day", n)
	}
	return nil
}

// CheckDelay reports what's wrong with a delay for the schedule.
func (s Schedule) CheckDelay(d Delay) error {
	if d.Day < 0 || d.Day >= len(s.Setup.Days) {
		return errors.New("choose a day")
	}
	day := s.Setup.Days[d.Day]
	start, end := day.Hours()
	var errs []error
	if d.From < start || d.From >= end {
		errs = append(errs, fmt.Errorf("the delay should start between %s and %s", day.Start, day.End))
	}
	if d.Minutes < 1 || d.Minutes > 600 {
		errs = append(errs, errors.New("the delay should be from 1 to 600 minutes"))
	}
	for _, a := range d.Areas {
		if !slices.Contains(s.dayAreas(d.Day), a) {
			errs = append(errs, fmt.Errorf("%s isn't in use on %s", a, day.Name))
		}
	}
	if !slices.Contains([]string{BreaksWait, BreaksMove, BreaksShorten, BreaksThrough}, d.Breaks) {
		errs = append(errs, fmt.Errorf("unknown way with breaks %q", d.Breaks))
	}
	switch {
	case d.Shorten < 0 || d.Shorten > 120:
		errs = append(errs, errors.New("breaks can be shortened by 0 to 120 minutes"))
	case d.Between != nil && (*d.Between < 0 || *d.Between > 60):
		errs = append(errs, errors.New("changeovers should be from 0 to 60 minutes"))
	case d.Quicker < 0 || d.Quicker > 50:
		errs = append(errs, errors.New("turns can be 0 to 50% quicker"))
	case d.MaxFlight < 0 || d.MaxFlight > 40:
		errs = append(errs, errors.New("flights can be merged up to 40"))
	case d.Overrun < 0 || d.Overrun > 240:
		errs = append(errs, errors.New("the day can run 0 to 240 minutes over"))
	}
	return errors.Join(errs...)
}

// dayAreas are the areas a day uses.
func (s Schedule) dayAreas(day int) []string {
	var out []string
	for _, a := range s.Setup.Areas {
		if s.Setup.Days[day].uses(a.Name) {
			out = append(out, a.Name)
		}
	}
	return out
}

// Delayed is the schedule after a delay, and what changed. people are each
// entry's people, by entry id, as the planner keys them.
func (s Schedule) Delayed(d Delay, people map[string][]string) (Schedule, DelayReport, error) {
	if err := s.CheckDelay(d); err != nil {
		return s, DelayReport{}, err
	}
	out := s
	out.Blocks = slices.Clone(s.Blocks)
	for i := range out.Blocks {
		out.Blocks[i].Areas = slices.Clone(out.Blocks[i].Areas)
	}
	areas := d.Areas
	if len(areas) == 0 {
		areas = s.dayAreas(d.Day)
	}
	_, dayEnd := s.Setup.Days[d.Day].Hours()
	dayEnd += d.Overrun
	r := DelayReport{}

	// Flights of an event next to each other on a held-up area merge, up to
	// MaxFlight, saving a changeover. origin is each flight's index in s.
	out.Flights = slices.Clone(s.Flights)
	gone, merged := map[int]bool{}, map[int]bool{}
	for _, area := range areas {
		if d.MaxFlight == 0 {
			break
		}
		var idx []int
		for i, f := range out.Flights {
			if f.Day == d.Day && f.Area == area && f.Start >= d.From {
				idx = append(idx, i)
			}
		}
		slices.SortFunc(idx, func(a, b int) int { return out.Flights[a].Start - out.Flights[b].Start })
		for k := 0; k < len(idx); k++ {
			first := &out.Flights[idx[k]]
			for k+1 < len(idx) {
				next := out.Flights[idx[k+1]]
				if next.Event != first.Event || next.Category != first.Category || next.Discipline != first.Discipline || len(first.Entries)+len(next.Entries) > d.MaxFlight {
					break
				}
				r.Merged = append(r.Merged, fmt.Sprintf("%s and %s on %s (%d)", first.Name(), next.Name(), area, len(first.Entries)+len(next.Entries)))
				first.Entries = append(slices.Clone(first.Entries), next.Entries...)
				// A merged flight goes by the averages: neither's own times fit it.
				first.WarmUpMinutes, first.CompetingMinutes = nil, nil
				merged[idx[k]], gone[idx[k+1]] = true, true
				k++
			}
		}
	}
	var origin []int
	var kept []ScheduledFlight
	wasMerged := map[int]bool{} // by index in out
	for i, f := range out.Flights {
		if !gone[i] {
			wasMerged[len(kept)] = merged[i]
			kept, origin = append(kept, f), append(origin, i)
		}
	}
	out.Flights, merged = kept, wasMerged

	// Shift each delayed area's later flights, keeping their order.
	var shifted []int
	waited := map[int]string{} // flights that waited for blocked time
	leads := map[int]int{}     // eased flights' changeover and warm-up, by index in out
	underWay := map[int]bool{}
	for _, area := range areas {
		var idx []int
		for i, f := range out.Flights {
			if f.Day == d.Day && f.Area == area && f.End > d.From {
				idx = append(idx, i)
			}
		}
		slices.SortFunc(idx, func(a, b int) int { return out.Flights[a].Start - out.Flights[b].Start })
		cursor := d.From + d.Minutes
		eased := map[int]bool{} // breaks on this area already moved or shortened
		for u := 0; u < len(idx); {
			i := idx[u]
			f := &out.Flights[i]
			if f.Start < d.From { // under way: it finishes that much later
				f.End += d.Minutes
				underWay[i] = true
				cursor = f.End
				shifted = append(shifted, i)
				u++
				continue
			}
			// The flights placed as one: this one, and unless events can run
			// across breaks, the rest of its run next on this area.
			unit := []int{i}
			for !s.Setup.AcrossBreaks && u+len(unit) < len(idx) && out.Flights[idx[u+len(unit)]].Group() == f.Group() {
				unit = append(unit, idx[u+len(unit)])
			}
			lengths, total := make([]int, len(unit)), 0
			for k, j := range unit {
				g := out.Flights[j]
				lengths[k] = g.End - g.Start
				if d.Between != nil || d.Quicker > 0 || merged[j] {
					leads[j], lengths[k] = out.easedTimes(g, d)
				}
				total += lengths[k]
			}
			t, waitedFor := out.placeAround(d, area, max(f.Start, cursor), total, eased, &r)
			if waitedFor != "" {
				waited[i] = waitedFor
			}
			for k, j := range unit {
				g := &out.Flights[j]
				// A flight that had a gap before it (it waited for a break)
				// doesn't come earlier: the rest of the unit goes from its
				// own time, around the breaks as the delay says.
				if k > 0 && g.Start > t {
					rest := 0
					for _, l := range lengths[k:] {
						rest += l
					}
					if t, waitedFor = out.placeAround(d, area, g.Start, rest, eased, &r); waitedFor != "" {
						waited[j] = waitedFor
					}
				}
				if t != g.Start || t+lengths[k] != g.End {
					g.Start, g.End = t, t+lengths[k]
					shifted = append(shifted, j)
				}
				t += lengths[k]
			}
			cursor = t
			u += len(unit)
		}
	}

	// A shifted flight past the day's end, or putting someone in two places,
	// moves if it can.
	// It moves with the rest of its run that hasn't started.
	why := map[int][2]bool{}
	slices.SortFunc(shifted, func(a, b int) int { return out.Flights[a].Start - out.Flights[b].Start })
	done := map[int]bool{}
	for _, i := range shifted {
		f := out.Flights[i]
		if done[i] {
			continue
		}
		pastEnd, clashes := f.End > dayEnd, len(out.clashes(i, people)) > 0
		if !pastEnd && !clashes {
			continue
		}
		var unit []int
		for _, j := range out.runOf(i) {
			if g := out.Flights[j]; g.Day == f.Day && g.Area == f.Area && g.Start >= d.From {
				unit = append(unit, j)
			}
		}
		if len(unit) == 0 { // under way: it can't move
			unit = []int{i}
		}
		for _, j := range unit {
			done[j] = true
			why[j] = [2]bool{pastEnd, clashes}
		}
		if area, t, ok := out.freeSlot(unit, s.Flights[origin[unit[0]]].Start, dayEnd, people, d, areas); ok {
			for _, j := range unit {
				g := &out.Flights[j]
				length := g.End - g.Start
				g.Area, g.Start, g.End = area, t, t+length
				t += length
			}
		} else if pastEnd {
			for _, j := range unit {
				if out.Flights[j].End > dayEnd {
					r.Unplaced = append(r.Unplaced, out.Flights[j].Name())
				}
			}
		}
	}

	// When competing starts follows each flight: as far into it as it was, or
	// as the easing makes it. One under way starts competing that much later
	// if it hadn't yet.
	for i := range out.Flights {
		f, was := &out.Flights[i], s.Flights[origin[i]]
		from := was.CompetingStarts(s.Setup)
		switch lead, eased := leads[i]; {
		case underWay[i] && from >= d.From:
			f.CompetingAt = from + d.Minutes
		case underWay[i]:
			f.CompetingAt = from
		case eased:
			f.CompetingAt = min(f.Start+lead, f.End)
		default:
			f.CompetingAt = min(f.Start+from-was.Start, f.End)
		}
	}

	for i, f := range out.Flights {
		was := s.Flights[origin[i]]
		if f.Start == was.Start && f.Area == was.Area && f.End == was.End {
			continue
		}
		r.Changes = append(r.Changes, DelayChange{
			Flight: f.Name(), Area: was.Area, NewArea: f.Area, Start: was.Start, NewStart: f.Start, End: was.End, NewEnd: f.End,
			Moved: f.Area != was.Area, PastEnd: why[i][0], Clashes: why[i][1],
		})
		if f.End > midnight {
			r.PastMidnight = append(r.PastMidnight, f.Name())
		}
		if !r.Changes[len(r.Changes)-1].Moved {
			r.Changes[len(r.Changes)-1].After = waited[i]
		}
	}
	slices.SortStableFunc(r.Changes, func(a, b DelayChange) int { return a.NewStart - b.NewStart })
	seen := map[Clash]bool{}
	for i := range out.Flights {
		for _, c := range out.clashes(i, people) {
			if !seen[c] {
				seen[c] = true
				r.Clashes = append(r.Clashes, c)
			}
		}
	}
	before, after := s.Report(people), out.Report(people)
	r.Before, r.After = before.Days, after.Days
	r.ShortRest = [2]int{len(before.ShortRest), len(after.ShortRest)}
	return out, r, nil
}

// afterBlocks is the earliest start from t that a flight of length minutes
// can have on an area without overlapping its blocked time.
func (s Schedule) afterBlocks(day int, area string, t, length int) int {
	for moved := true; moved; {
		moved = false
		for _, b := range s.Blocks {
			if b.Day == day && slices.Contains(b.Areas, area) && t < b.End && b.Start < t+length {
				t, moved = b.End, true
			}
		}
	}
	return t
}

// who are a flight's people: its gymnasts and officials.
func (s Schedule) who(i int, people map[string][]string) []string {
	var out []string
	for _, id := range s.Flights[i].Entries {
		out = append(out, people[id]...)
	}
	for _, d := range s.Flights[i].Officials {
		if d.Person != "" {
			out = append(out, d.Person)
		}
	}
	return out
}

// clashes are the people a flight shares with another at the same time.
func (s Schedule) clashes(i int, people map[string][]string) []Clash {
	f := s.Flights[i]
	mine := s.who(i, people)
	var out []Clash
	for j, g := range s.Flights {
		if j == i || g.Day != f.Day || !(f.Start < g.End && g.Start < f.End) {
			continue
		}
		for _, p := range s.who(j, people) {
			if slices.Contains(mine, p) {
				first, second := f, g
				if j < i {
					first, second = g, f
				}
				out = append(out, Clash{Person: p, First: first.Name(), Second: second.Name(), At: max(f.Start, g.Start)})
			}
		}
	}
	return out
}

// freeSlot is the earliest place for some flights back to back (the rest of
// a run), no earlier than they were published, on an area of their
// discipline that day, ending by the day's end, clear of other flights,
// blocked time and the delay on the area and of their people's other
// flights. Their own area wins a tie.
func (s Schedule) freeSlot(unit []int, notBefore, dayEnd int, people map[string][]string, d Delay, delayed []string) (string, int, bool) {
	f := s.Flights[unit[0]]
	length := 0
	var mine []string
	for _, i := range unit {
		length += s.Flights[i].End - s.Flights[i].Start
		mine = append(mine, s.who(i, people)...)
	}
	areas := []string{f.Area}
	for _, a := range s.Setup.Areas {
		if a.Name != f.Area && a.runs(f.Discipline) && s.Setup.Days[f.Day].uses(a.Name) {
			areas = append(areas, a.Name)
		}
	}
	bestArea, bestStart, found := "", 0, false
	for _, area := range areas {
		if !s.mustAllowArea(f.Event, area) {
			continue
		}
		for t := notBefore; t+length <= dayEnd; {
			t = s.afterBlocks(f.Day, area, t, length)
			if t+length > dayEnd {
				break
			}
			blocked := -1 // the end of whatever's in the way
			if slices.Contains(delayed, area) && t < d.From+d.Minutes && d.From < t+length {
				blocked = d.From + d.Minutes
			}
			for j, g := range s.Flights {
				if slices.Contains(unit, j) || g.Day != f.Day || !(t < g.End && g.Start < t+length) {
					continue
				}
				if g.Area == area || slices.ContainsFunc(s.who(j, people), func(p string) bool { return slices.Contains(mine, p) }) || s.mustApart(f.Event, g.Event) {
					blocked = max(blocked, g.End)
				}
			}
			if blocked < 0 {
				if !found || t < bestStart {
					bestArea, bestStart, found = area, t, true
				}
				break
			}
			t = blocked
		}
	}
	return bestArea, bestStart, found
}

// mustAllowArea says whether an event's flights may go on an area: no must
// rule puts the event on another.
func (s Schedule) mustAllowArea(event, area string) bool {
	for _, r := range s.Setup.Rules {
		if r.Must && r.Kind == RuleArea && r.Event == event && r.Area != area {
			return false
		}
	}
	return true
}

// mustApart says whether a must rule keeps two events from running at once.
func (s Schedule) mustApart(a, b string) bool {
	for _, r := range s.Setup.Rules {
		if r.Must && r.Kind == RuleApart && (r.Event == a && r.Event2 == b || r.Event == b && r.Event2 == a) {
			return true
		}
	}
	return false
}

// easedTimes are how far into a flight competing starts (its changeover and
// warm-up) and its length, with the delay's changeovers and quicker turns:
// shorter changeovers shorten its changeover, quicker turns its competing,
// from its own times where it has them.
func (s Schedule) easedTimes(f ScheduledFlight, d Delay) (lead, length int) {
	changeover, warmUp, competing := s.Setup.FlightTimes(f)
	if d.Between != nil {
		changeover = *d.Between
	}
	if d.Quicker > 0 {
		if f.CompetingMinutes != nil {
			competing = int(math.Ceil(float64(competing) * float64(100-d.Quicker) / 100))
		} else {
			per := s.Setup.TimingsForEvent(f.Discipline, f.Event).PerCompetitor * float64(100-d.Quicker) / 100
			competing = int(math.Ceil(float64(len(f.Entries)) * per))
		}
	}
	return changeover + warmUp, changeover + warmUp + competing
}

// placeAround is where a flight of length minutes from t goes on a held-up
// area, around its breaks as the delay says: waiting for them, moving them
// later, shortening them (each break once), or carrying on through them. It
// says which break the flight waited for, if any.
func (s *Schedule) placeAround(d Delay, area string, t, length int, eased map[int]bool, r *DelayReport) (int, string) {
	waited := ""
	for again := true; again; {
		again = false
		for bi := 0; bi < len(s.Blocks); bi++ {
			b := s.Blocks[bi]
			if b.Day != d.Day || !slices.Contains(b.Areas, area) || !(t < b.End && b.Start < t+length) {
				continue
			}
			mine := s.areaBlock(bi, area) // this area's copy, to change alone
			b = s.Blocks[mine]
			switch {
			case d.Breaks == BreaksThrough:
				s.Blocks = slices.Delete(s.Blocks, mine, mine+1)
				r.Breaks = append(r.Breaks, fmt.Sprintf("%s works through %s (%s)", area, b.Name, ClockRange(b.Start, b.End)))
				again = true
			case d.Breaks == BreaksMove && !eased[mine]:
				eased[mine] = true
				start := t + length
				s.Blocks[mine].Start, s.Blocks[mine].End = start, start+b.End-b.Start
				r.Breaks = append(r.Breaks, fmt.Sprintf("%s on %s moves to %s", b.Name, area, ClockRange(start, start+b.End-b.Start)))
			case d.Breaks == BreaksShorten && !eased[mine] && t+length <= b.Start+d.Shorten && t+length < b.End:
				eased[mine] = true
				s.Blocks[mine].Start = t + length
				r.Breaks = append(r.Breaks, fmt.Sprintf("%s on %s starts at %s, %d min shorter", b.Name, area, ClockOver(t+length), t+length-b.Start))
			default:
				t, waited, again = b.End, b.Name, true
			}
			if again {
				break
			}
		}
	}
	return t, waited
}

// areaBlock is the index of a block's copy for one area: the block itself if
// it's on that area alone, else a new one, the area taken off the original.
func (s *Schedule) areaBlock(bi int, area string) int {
	b := s.Blocks[bi]
	if len(b.Areas) == 1 {
		return bi
	}
	s.Blocks[bi].Areas = slices.DeleteFunc(slices.Clone(b.Areas), func(a string) bool { return a == area })
	own := b
	own.Areas, own.Officials = []string{area}, nil
	s.Blocks = append(s.Blocks, own)
	return len(s.Blocks) - 1
}
