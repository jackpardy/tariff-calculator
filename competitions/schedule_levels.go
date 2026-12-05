package competitions

import (
	"fmt"
	"slices"
	"strings"
)

// A timetable and the levels changing under it (roadmap 2026-12-05). Flights
// are named for their event, so a level renamed renames its flights (the
// level is the same, only its name), and a level taken away leaves its
// flights where they are, reported until the organiser moves or removes the
// entries and plans again.

// FollowLevels is the schedule after a change to the trampoline levels: its
// setup follows (Setup.FollowLevels) and its flights, placed or not, are the
// renamed event's.
func (s *Schedule) FollowLevels(ch LevelChange) {
	s.Setup.FollowLevels(ch)
	for _, fs := range [][]ScheduledFlight{s.Flights, s.Unplaced} {
		for i := range fs {
			fs[i].Event = ch.Name(fs[i].Event)
		}
	}
}

// SetOffered says which events the competition offers, as
// Competition.EventNames has them, for the reports that leave out an event
// that isn't (offers, NotOffered).
func (s *Schedule) SetOffered(events []string) { s.offered = append([]string{}, events...) }

// Offers says whether the competition offers an event, as far as the schedule
// has been told (SetOffered): any, if it hasn't.
func (s Schedule) Offers(event string) bool {
	return s.offered == nil || slices.Contains(s.offered, event)
}

// notOffered are the events of flights the competition no longer offers, in
// the order they first come, with how many flights each has.
func (s Schedule) notOffered() (events []string, flights map[string]int) {
	flights = map[string]int{}
	for _, f := range s.Flights {
		if s.Offers(f.Event) {
			continue
		}
		if flights[f.Event] == 0 {
			events = append(events, f.Event)
		}
		flights[f.Event]++
	}
	return events, flights
}

func flightCount(n int) string {
	if n == 1 {
		return "1 flight"
	}
	return fmt.Sprintf("%d flights", n)
}

// NotOffered are the problems of flights for events the competition no
// longer offers: a line for each event.
func (s Schedule) NotOffered() []string {
	events, flights := s.notOffered()
	var out []string
	for _, ev := range events {
		verb := "are"
		if flights[ev] == 1 {
			verb = "is"
		}
		out = append(out, fmt.Sprintf("%s %s for %s, which is no longer offered: move or remove its entries, then plan again", flightCount(flights[ev]), verb, ev))
	}
	return out
}

// NotOfferedNote is the same for a notice after a change to the levels, as
// a sentence with a space before it ("" for none).
func (s Schedule) NotOfferedNote() string {
	events, flights := s.notOffered()
	var parts []string
	for _, ev := range events {
		parts = append(parts, flightCount(flights[ev])+" for "+ev)
	}
	if len(parts) == 0 {
		return ""
	}
	return " The timetable has " + strings.Join(parts, " and ") + ": move or remove the entries, then plan again."
}
