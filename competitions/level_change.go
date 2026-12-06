package competitions

import (
	"fmt"
	"maps"
	"slices"
)

// Changing the trampoline levels after the competition is made (roadmap
// 2026-11-30): built-ins added or taken away, own levels added, taken away or
// replaced by a later copy. Entries are checked against the levels as they
// are, so an entry at a replaced level is checked against the new copy. What
// names the levels by name (the men and women split, the timetable's setup)
// follows a rename and lets go of a level taken away.

// LevelChange is what a change to the levels renamed and took away, by event
// name (a trampoline level's is its own name, a tumbling or DMT level's has
// the discipline before it: EventsRenamed).
type LevelChange struct {
	Renamed [][2]string // {was, now}: own levels replaced by a copy of another name
	Gone    []string    // levels no longer offered, not renamed
}

// WithLevels is the competition with these trampoline levels, and own
// levels replaced by the name of the copy each replaces, with what the
// change renamed and took away. Levels that stay keep their order, a
// replaced one its place; new ones go where OrderLevels puts them. Two
// levels of one name are refused.
func (c Competition) WithLevels(levels []Level, replaced map[string]Level) (Competition, LevelChange, error) {
	order := slices.Clone(c.Levels)
	for i, l := range order {
		if l.Custom == nil {
			continue
		}
		if r, ok := replaced[l.Custom.Name]; ok {
			order[i] = r
		}
	}
	all := slices.Clone(levels)
	var ch LevelChange
	for _, was := range slices.Sorted(maps.Keys(replaced)) {
		r := replaced[was]
		all = append(all, r)
		if r.Custom != nil && r.Custom.Name != was {
			ch.Renamed = append(ch.Renamed, [2]string{was, r.Custom.Name})
		}
	}
	for i, l := range all {
		if slices.ContainsFunc(all[:i], l.same) {
			name, _ := l.eventName()
			return c, LevelChange{}, fmt.Errorf("two levels are called %q", name)
		}
	}
	out := c
	out.Levels = OrderLevels(order, all)
	now := out.LevelNames(Trampoline)
	for _, name := range c.LevelNames(Trampoline) {
		if !slices.Contains(now, name) && !slices.ContainsFunc(ch.Renamed, func(r [2]string) bool { return r[0] == name }) {
			ch.Gone = append(ch.Gone, name)
		}
	}
	return out.FollowEvents(ch), ch, nil
}

// FollowEvents is the competition with what names its events by name
// following a change: the men and women split (Split.Follow) and the limits,
// which follow a rename.
func (c Competition) FollowEvents(ch LevelChange) Competition {
	c.Split = c.Split.Follow(ch)
	if len(ch.Renamed) > 0 && len(c.Limits) > 0 {
		limits := map[string]int{}
		for ev, n := range c.Limits {
			limits[ch.Name(ev)] = n
		}
		c.Limits = limits
	}
	return c
}

// TypedRenames are the tumbling and DMT levels renamed between the
// competition and changed, whose levels are typed one a line: a line changed
// in place is a rename (RenamedLevels), a level taken away and another added
// elsewhere isn't.
func (c Competition) TypedRenames(changed Competition) []LevelRename {
	var out []LevelRename
	for _, d := range []string{Tumbling, DMT} {
		for _, r := range RenamedLevels(c.LevelNames(d), changed.LevelNames(d)) {
			out = append(out, LevelRename{Discipline: d, From: r[0], To: r[1]})
		}
	}
	return out
}

// EventsRenamed is the change renamed levels make to their events' names,
// e.g. Tumbling L1 to Tumbling Level 1.
func EventsRenamed(renames []LevelRename) LevelChange {
	var ch LevelChange
	for _, r := range renames {
		ch.Renamed = append(ch.Renamed, [2]string{EventName(r.Discipline, r.From), EventName(r.Discipline, r.To)})
	}
	return ch
}

// Follow is the split after a change to the trampoline levels: a renamed
// level stays split under its new name, and one taken away is no longer
// split.
func (s Split) Follow(ch LevelChange) Split {
	if s.Mode != SplitSome {
		return s
	}
	out := Split{Mode: s.Mode}
	for _, l := range s.Levels {
		if slices.Contains(ch.Gone, l) {
			continue
		}
		out.Levels = append(out.Levels, ch.Name(l))
	}
	return out
}

// Name is a level's name after the change.
func (ch LevelChange) Name(level string) string {
	for _, r := range ch.Renamed {
		if r[0] == level {
			return r[1]
		}
	}
	return level
}

// FollowLevels changes the setup after a change to the levels (by event name):
// separate men's and women's flights, events' own times and rules follow a
// rename, and a level taken away is no longer flown separately or timed on
// its own. A rule about a level taken away stays, for the organiser to see.
func (s *Setup) FollowLevels(ch LevelChange) {
	s.Separate = s.Separate.Follow(ch)
	if len(s.EventTimes) > 0 {
		times := map[string]EventTimes{}
		for ev, t := range s.EventTimes {
			if !slices.Contains(ch.Gone, ev) {
				times[ch.Name(ev)] = t
			}
		}
		s.EventTimes = times
	}
	s.Rules = slices.Clone(s.Rules)
	for i := range s.Rules {
		s.Rules[i].Event, s.Rules[i].Event2 = ch.Name(s.Rules[i].Event), ch.Name(s.Rules[i].Event2)
	}
}
