package competitions

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"tariffCalculator/skills"
)

// An entry's problems come in one order wherever they're shown: its pair's
// levels, then its card.
func TestEntryProblems(t *testing.T) {
	c := competition(t)
	gone := Entered{Entry: Entry{Gymnast: "Ann", Level: "No such level"}, People: []string{"m:ann"}}
	got := c.EntryProblems(gone, nil)
	if len(got) != 1 {
		t.Errorf("a card that can't be checked says why, and only that: %v", got)
	}
	if _, err := c.Check(gone.Entry); err == nil || got[0] != err.Error() {
		t.Errorf("why: %v", got)
	}

	// A pair far apart individually.
	pair := Entered{Entry: Entry{Gymnast: "Ann", Discipline: Synchro, Level: "BUCS L1", Partner: &Partner{Name: "Bea"}}, People: []string{"m:ann", "i:bea"}}
	all := []Entered{
		{Entry: Entry{Gymnast: "Ann", Level: "BUCS L1"}, People: []string{"m:ann"}},
		{Entry: Entry{Gymnast: "Bea", Level: "BUCS L7"}, People: []string{"i:bea"}},
	}
	if c.PairLevel(pair, all) == "" || c.PairLevel(pair, nil) != "" {
		t.Errorf("a pair's levels are checked against their individual ones: %q", c.PairLevel(pair, all))
	}
	if got := c.EntryProblems(pair, all); len(got) == 0 || got[0] != c.PairLevel(pair, all) {
		t.Errorf("the pair's problem comes first: %v", got)
	}
}

// The few words say what the full list says: each problem's words name only
// elements and counts its sentence does, and the summary accounts for every
// problem.
func TestProblemWords(t *testing.T) {
	c := competition(t)
	jump := skills.TrampolineSkill{TakeoffPosition: skills.Feet}
	level := c.LevelNames(Trampoline)[0]
	for name, routine := range map[string][]skills.TrampolineSkill{
		"empty":             nil,
		"one straight jump": {jump},
		"too many":          slices.Repeat([]skills.TrampolineSkill{backTuck}, 12),
		"repeats":           slices.Repeat([]skills.TrampolineSkill{backTuck}, 9),
		"ended early":       {backTuck, jump, backTuck, backTuck},
	} {
		e := Entry{Gymnast: "Ann", Level: level, Exercises: [2]Exercise{{Skills: routine}, {Skills: routine}}}
		list := c.EntryProblemList(Entered{Entry: e}, nil)
		full := c.EntryProblems(Entered{Entry: e}, nil)
		if len(list) != len(full) {
			t.Fatalf("%s: %d problems, %d in full", name, len(list), len(full))
		}
		for i, p := range list {
			if p.Long != full[i] {
				t.Errorf("%s: %q is not %q", name, p.Long, full[i])
			}
			// The set routine's long words name what it has, the short ones
			// the same numbers.
			for _, words := range []string{p.Short, p.Alone} {
				for _, n := range regexp.MustCompile(`\d+(\.\d+)?`).FindAllString(words, -1) {
					if !strings.Contains(p.Long, n) && !strings.Contains(p.Long, " to ") {
						t.Errorf("%s: %q says %s, which %q doesn't", name, words, n, p.Long)
					}
				}
			}
		}
		words, more := Summary(list)
		said := 0
		if words != "" {
			said = 1 + strings.Count(words, " · ")
		}
		if said+more != len(list) {
			t.Errorf("%s: %q and %d more of %d: %q", name, words, more, len(list), full)
		}
	}
}

func TestSummary(t *testing.T) {
	nine := Problem{Long: "Second exercise: 10 elements (it has 9)", Short: "9 elements, needs 10"}
	repeat := Problem{Long: "Second exercise: Element 8 repeats an earlier element.", Short: "element 8 repeats", Alone: "element 8 repeats an earlier one"}
	own := Problem{Long: "Second exercise: A barani (found 0)"}
	for _, c := range []struct {
		list  []Problem
		words string
		more  int
	}{
		{nil, "", 0},
		{[]Problem{repeat}, "Element 8 repeats an earlier one", 0},
		{[]Problem{own}, own.Long, 0},
		{[]Problem{nine, repeat}, "9 elements, needs 10 · element 8 repeats", 0},
		{[]Problem{repeat, repeat}, "Element 8 repeats", 1},
		{[]Problem{nine, own}, "9 elements, needs 10", 1},
		{[]Problem{own, nine}, own.Long, 1},
		{[]Problem{nine, repeat, own, nine}, "9 elements, needs 10", 3},
	} {
		if words, more := Summary(c.list); words != c.words || more != c.more {
			t.Errorf("%v: %q and %d more, not %q and %d", c.list, words, more, c.words, c.more)
		}
	}
}
