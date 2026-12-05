package competitions

import (
	"slices"
	"testing"

	"tariffCalculator/requirements"
)

func ownCopy(name string) Level {
	return Level{Custom: &requirements.Level{Format: 1, Name: name, First: requirements.Exercise{Options: []string{"builtin:bucs-l3-option-1"}}}}
}

func TestWithLevels(t *testing.T) {
	c := Competition{
		Levels: []Level{ownCopy("Club A"), {Ref: "builtin-level:bucs-l3"}, ownCopy("Club B"), ownCopy("Club C")},
		Split:  Split{Mode: SplitSome, Levels: []string{"Club A", "Club C", "BUCS L3"}},
	}
	// Club A renamed, Club B kept, Club C taken away, BUCS L1 and Club D
	// added.
	kept := []Level{{Ref: "builtin-level:bucs-l3"}, c.Levels[2], {Ref: "builtin-level:bucs-l1"}, ownCopy("Club D")}
	out, ch, err := c.WithLevels(kept, map[string]Level{"Club A": ownCopy("Club Starter")})
	if err != nil {
		t.Fatal(err)
	}
	if got := out.LevelNames(Trampoline); !slices.Equal(got, []string{"Club Starter", "BUCS L3", "BUCS L1", "Club B", "Club D"}) {
		t.Errorf("the organiser's order kept, the rename in its place, new levels placed: %v", got)
	}
	if !slices.Equal(ch.Renamed, [][2]string{{"Club A", "Club Starter"}}) || !slices.Equal(ch.Gone, []string{"Club C"}) {
		t.Errorf("what changed: %+v", ch)
	}
	if !slices.Equal(out.Split.Levels, []string{"Club Starter", "BUCS L3"}) {
		t.Errorf("the split follows: %v", out.Split.Levels)
	}
	if !slices.Equal(c.LevelNames(Trampoline), []string{"Club A", "BUCS L3", "Club B", "Club C"}) || len(c.Split.Levels) != 3 {
		t.Error("the competition itself isn't changed")
	}
	if _, _, err := c.WithLevels([]Level{ownCopy("Club B"), ownCopy("Club B")}, nil); err == nil {
		t.Error("two levels of one name are refused")
	}

	all := Split{Mode: SplitAll}
	if got := all.Follow(ch); got.Mode != SplitAll || got.Levels != nil {
		t.Errorf("every level split stays so: %+v", got)
	}
}

func TestSetupFollowLevels(t *testing.T) {
	s := Setup{
		Separate:   Split{Mode: SplitSome, Levels: []string{"Club A", "Club C"}},
		EventTimes: map[string]EventTimes{"Club A": {WarmUp: 1}, "Club C": {WarmUp: 2}, "Synchro BUCS L3": {WarmUp: 3}},
		Rules:      []Rule{{Kind: RuleBefore, Event: "Club A", Event2: "Club C"}},
	}
	s.FollowLevels(LevelChange{Renamed: [][2]string{{"Club A", "Club Starter"}}, Gone: []string{"Club C"}})
	if !slices.Equal(s.Separate.Levels, []string{"Club Starter"}) {
		t.Errorf("separate flights: %v", s.Separate.Levels)
	}
	if len(s.EventTimes) != 2 || s.EventTimes["Club Starter"].WarmUp != 1 || s.EventTimes["Synchro BUCS L3"].WarmUp != 3 {
		t.Errorf("events' own times: %v", s.EventTimes)
	}
	if s.Rules[0].Event != "Club Starter" || s.Rules[0].Event2 != "Club C" {
		t.Errorf("a rule follows the rename; one about a level taken away stays to be seen: %+v", s.Rules[0])
	}
}
