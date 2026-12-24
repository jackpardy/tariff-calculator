package requirements

import (
	"math"
	"slices"
	"strings"
	"testing"

	"tariffCalculator/skills"
)

// routineOf is a routine by its skills' keys in the catalogue, a shape after
// a dot where it isn't the skill's usual one: "barani.P".
func routineOf(t *testing.T, keys string) []skills.TrampolineSkill {
	t.Helper()
	shapes := map[string]skills.Shape{"T": skills.Tuck, "P": skills.Pike, "S": skills.Straight, "V": skills.Straddle}
	short := map[string]string{"back": "backSomersault", "jump": "shapeJump", "half": "halfTwist", "full": "fullTwist"}
	var out []skills.TrampolineSkill
	for _, k := range strings.Fields(keys) {
		key, shape, _ := strings.Cut(k, ".")
		if s, ok := short[key]; ok {
			key = s
		}
		if shape == "" {
			out = append(out, common(t, key, skills.CommonSkills[key].Shape))
		} else {
			out = append(out, common(t, key, shapes[shape]))
		}
	}
	return out
}

// checked is a routine checked against a built-in set as the app checks it.
func checked(t *testing.T, id string, routine []skills.TrampolineSkill) Checked {
	t.Helper()
	set, ok := LookupBuiltin(id)
	if !ok {
		t.Fatalf("no built-in set %s", id)
	}
	return Check(Routine{Skills: routine, Set: &set}, nil)
}

// failing are the rules a routine doesn't meet, then what else is wrong with it.
func failing(c Checked) []string {
	var out []string
	for _, r := range c.Results {
		if !r.Passed {
			out = append(out, r.Description+": "+r.Detail)
		}
	}
	return append(out, skills.RoutineNotes(c.Validation.Messages)...)
}

// ISTO 2027's requirements: a routine each passes, and what each says about
// routines that break one of them.
func TestISTO2027(t *testing.T) {
	const run = "At most 2 skills of 360° somersault rotation in a row, up to 2 times in the routine"
	cases := []struct {
		id, routine string
		want        []string
	}{
		{"l1-vol", "crashDive backToFeet jump.V half seatDrop seatHalfToSeat seatHalfToFeet jump.T full jump.P", nil},
		{"l1-vol", "back.T jump.V half seatDrop seatHalfToFeet jump.T full jump.P frontDrop frontToFeet", []string{
			"No somersault rotation over 270° in a skill: found 1"}},
		{"l2-vol", "back.T jump.V front.T jump.T full jump.P seatDrop seatHalfToFeet backDrop backHalfToFeet", nil},
		{"l2-vol", "back.T front.T jump.V jump.T full jump.P seatDrop seatHalfToFeet backDrop backHalfToFeet", []string{
			"No linked somersault skills: found 1 pair (1–2)"}},
		{"l2-vol", "barani.T jump.V half jump.T full jump.P seatDrop seatHalfToFeet backDrop backHalfToFeet", []string{
			"No twisting in skills with 270° or more of somersault rotation: found 1"}},
		{"l3-vol", "back.T barani.T jump.V front.T jump.T full jump.P back.P seatDrop seatHalfToFeet", nil},
		{"l3-vol", "back.T barani.T front.T jump.V jump.T full jump.P back.P seatDrop seatHalfToFeet", []string{
			"At most 2 skills of 360° somersault rotation in a row, once in the routine: found 2 pairs (1–2, 2–3)"}},
		// Two pairs of 360°s, and a crash dive into an untwisted 450°.
		{"l4-vol", "back.T barani.T jump.V back.P barani.P jump.T crashDive ballOut jump.P full", nil},
		{"l4-vol", "back.T barani.T back.P jump.V jump.T crashDive ballOut jump.P full half", []string{
			run + ": found 2 pairs (1–2, 2–3), 3 in a row"}},
		{"l4-vol", "back.T barani.T jump.V back.P barani.P jump.T crashDive baraniBallOut jump.P full", []string{
			"No twist in the skill of 450°: found 1"}},
		{"l5-set", "back.S barani.T back.P barani.P jump.V front.P barani.S jump.T lazyBack cody", nil},
		{"l5-set", "back.S barani.T back.P barani.P jump.V front.P fullBack jump.T lazyBack cody", []string{
			"3 skills of 360° without twist, 3 of 360° with 180° of twist, 2 from the list of jumps and landings, 2 of your choice up to 450° of somersault and 540° of twist: each a different skill: missing: 360° of somersault with 180° of twist"}},
		{"l5-vol", "back.S barani.T back.P barani.P front.P rudi lazyBack cody jump.T jump.V", nil},
		{"l5-vol", "back.S barani.T back.P barani.P front.P doubleFullBack doubleBack jump.P jump.T jump.V", []string{
			"No somersault rotation over 450° in a skill: found 1", "At most 540° of twist in somersault skills (270° or more): found 1"}},
		{"l6-set", "back.T barani.T back.P barani.P back.S fullBack rudi jump.V doubleBack.T halfOut", nil},
		{"l6-vol", "crashDive ballOut fullBack doubleBack.T rudi back.P barani.P halfOut front.P back.S", nil},
		{"l6-vol", "doubleBack.T back.T back.P back.S front.T front.P front.S barani.T barani.P barani.S", []string{
			"At least 2 of the 4 criteria, each by a different skill (all 4 earn a 0.3 bonus): 1 of the 4, by element 1; not: 270° or more of somersault to front or back; 450° or more from front or back; 360° or more of somersault with 360° or more of twist"}},
		{"l6-vol", "back.S back.T back.P front.S front.T front.P barani.T barani.P barani.S jump.T", []string{
			"At least 2 of the 4 criteria, each by a different skill (all 4 earn a 0.3 bonus): found none"}},
		{"l6-vol", "crashDive ballOut fullBack doubleBack.T rudi back.P barani.P fullOutBack front.P back.T", []string{
			"At most 180° of twist in skills over 630° of somersault rotation: found 1"}},
		{"l7-set", "back.S barani.P fullBack rudi front.P back.P crashDive ballOut doubleBack.T halfOut", nil},
		{"l7-set", "back.S barani.P fullBack rudi front.P back.P lazyBack fullCody doubleBack.T halfOut", []string{
			"6 skills of 360° with at most 540° of twist, 270° to front or back, 450° to feet with at most 180° of twist, 2 of your choice from 360° to 1080°: each a different skill: missing: 450° of somersault to feet with at most 180° of twist",
			"The 270° to front or back, then straight into the 450° to feet: not found"}},
		{"l7-vol", "tripleBack doubleBack.T halfOut fullOutBack rudi fullBack back.P barani.P front.P jump.V", nil},
		{"l7-vol", "doubleBack.T halfOut doubleFullBack rudi fullBack back.P barani.P front.P back.S randi", []string{
			"At least 3 elements with 630° or more of somersault rotation: found 2"}},
		{"disability-l1", "back.T jump.V front.T jump.T full jump.P seatDrop seatHalfToFeet jump.V jump.T", nil},
		{"disability-l1", "barani.T jump.V front.T jump.T full jump.P seatDrop seatHalfToFeet jump.V jump.T", []string{
			"No twist in skills with 360° of somersault rotation: found 1"}},
		{"disability-l2", "back.T barani.T jump.V front.T back.P jump.T full jump.P jump.V jump.T", nil},
		{"disability-l2", "back.T barani.T front.T jump.V back.P jump.T full jump.P jump.V jump.T", []string{
			"At most 2 somersaults linked, on up to 2 separate occasions: found 2 pairs (1–2, 2–3), 3 in a row"}},
		{"disability-l3", "tripleBack doubleFullBack back.T back.T rudi jump.V jump.T jump.P full half", nil},
	}
	for _, c := range cases {
		got := failing(checked(t, "isto-2027-"+c.id, routineOf(t, c.routine)))
		if !slices.Equal(got, c.want) {
			t.Errorf("%s, %s:\n got %q\nwant %q", c.id, c.routine, got, c.want)
		}
	}
	for _, b := range Builtins() {
		if strings.HasPrefix(b.ID, "isto-2027-") {
			if got := Conflicts(b.Set); len(got) > 0 {
				t.Errorf("%s: %q", b.ID, got)
			}
			if got := Vague(b.Set); len(got) > 0 {
				t.Errorf("%s: %q", b.ID, got)
			}
		}
	}
}

// At Levels 6 and 7 the two skills of the gymnast's choice score, which
// aren't always the two highest: the app takes the highest that can be, and
// says so where the gymnast ticks one that can't.
func TestISTO2027Scoring(t *testing.T) {
	scoring := func(c Checked) (out []int) {
		for i, sv := range c.Validation.Skills {
			if sv.Counted {
				out = append(out, i+1)
			}
		}
		return out
	}
	is := func(what string, c Checked, total float64, want ...int) {
		t.Helper()
		if got := scoring(c); !slices.Equal(got, want) || math.Abs(c.Validation.TotalTariff-total) > 1e-9 {
			t.Errorf("%s: elements %v score %.1f, want %v and %.1f", what, got, c.Validation.TotalTariff, want, total)
		}
		for i := range c.Validation.Skills {
			if c.Required[i+1] != slices.Contains(want, i+1) {
				t.Errorf("%s: starred %v, want the ones that score", what, c.Required)
				break
			}
		}
	}
	// The rudi and the full are higher than the ¾ back and cody, but they're
	// two of the four twisting 360°s.
	small := routineOf(t, "back.T barani.T back.P barani.P back.S fullBack rudi jump.V lazyBack cody")
	c := checked(t, "isto-2027-l6-set", small)
	if got := failing(c); len(got) > 0 || !c.Validation.ScoringFitted {
		t.Errorf("Level 6's set: %q, fitted %v", got, c.Validation.ScoringFitted)
	}
	is("Level 6's set", c, 0.9, 9, 10)

	// Ticking the rudi and the full instead leaves no skill of choice.
	wrong := slices.Clone(small)
	wrong[5].Scores, wrong[6].Scores = true, true
	c = checked(t, "isto-2027-l6-set", wrong)
	if got := failing(c); len(got) != 1 || !strings.Contains(got[0], "missing: ") || !strings.Contains(got[0], "which scores") {
		t.Errorf("the wrong two ticked: %q", got)
	}

	// The two highest can score: nothing special to say.
	c = checked(t, "isto-2027-l7-set", routineOf(t, "back.S barani.P fullBack rudi front.P back.P crashDive ballOut doubleBack.T halfOut"))
	if c.Validation.ScoringFitted {
		t.Error("the highest two are simply the highest")
	}
	is("Level 7's set", c, 2.2, 9, 10)

	// Any two at Level 5.
	five := routineOf(t, "back.S barani.T back.P barani.P jump.V front.P barani.S jump.T lazyBack cody")
	five[2].Scores, five[9].Scores = true, true
	is("Level 5's set", checked(t, "isto-2027-l5-set", five), 1.2, 3, 10)

	// They carry over, and can't be repeated in the voluntary.
	set, _ := LookupBuiltin("isto-2027-l5-set")
	vol, _ := LookupBuiltin("isto-2027-l5-vol")
	p := CheckPair(Routine{Skills: five, Set: &set}, Routine{Skills: routineOf(t, "back.S barani.T back.P barani.P front.P rudi lazyBack cody jump.T jump.V"), Set: &vol})
	if !slices.Equal(p.Carried, []int{3, 10}) || !slices.Equal(p.Repeated, []int{3, 8}) {
		t.Errorf("carried %v, repeated %v", p.Carried, p.Repeated)
	}
}

// A repeat at a disability level is noted, not a problem, and counts once.
func TestRepeatsOnce(t *testing.T) {
	routine := routineOf(t, "back.T jump.V back.T jump.V")
	set := Set{Format: Format, Name: "x", RepeatsAllowed: true, RepeatsOnce: true}
	c := Check(Routine{Skills: routine, Set: &set}, nil)
	if math.Abs(c.Validation.TotalTariff-0.6) > 1e-9 || c.Validation.HasDuplicates || len(skills.RoutineNotes(c.Validation.Messages)) > 0 {
		t.Errorf("once each: %.1f, %v", c.Validation.TotalTariff, c.Validation.Messages)
	}
	if got := skills.ElementNote(2, c.Validation.Messages[2]); got != "Repeats an earlier element, so its difficulty doesn't count again." {
		t.Errorf("the repeat says %q", got)
	}
	// The coach can still have repeats flagged.
	c = Check(Routine{Skills: routine, Set: &set, Checks: `{"repeats":true}`}, nil)
	if !c.Validation.HasDuplicates || len(skills.RoutineNotes(c.Validation.Messages)) != 2 {
		t.Errorf("flagged: %v", c.Validation.Messages)
	}
	set.RepeatsOnce = false
	if c = Check(Routine{Skills: routine, Set: &set}, nil); math.Abs(c.Validation.TotalTariff-1.2) > 1e-9 {
		t.Errorf("allowed outright, each counts: %.1f", c.Validation.TotalTariff)
	}
}

// The fields added for ISTO 2027: what's wrong with them, how they read, and
// what can't be met.
func TestNewRuleFields(t *testing.T) {
	somersault, single := Matcher{Rotation: &Range{Min: ptr(3)}}, Matcher{Rotation: exactly(4)}
	for _, c := range []struct {
		rule       Rule
		err, words string
	}{
		{Rule{Type: Linked, Match: &somersault, Row: 2}, "", "At most 2 in a row: any somersault (¾ or more)"},
		{Rule{Type: Linked, Match: &somersault, Row: 2, Max: ptr(2.0)}, "", "At most 2 linked pairs, at most 2 in a row: any somersault (¾ or more)"},
		{Rule{Type: Linked, Match: &somersault, Row: 1}, "the most in a row must be 2 or more (for none linked, allow 0 pairs)", ""},
		{Rule{Type: Linked, Match: &somersault}, "needs a minimum or a maximum", ""},
		{Rule{Type: Separate, Each: []Matcher{somersault, single}, Min: ptr(1.0)}, "", "At least 1 of these, each by a different element: any somersault (¾ or more); 1 somersault"},
		{Rule{Type: Separate, Each: []Matcher{somersault}, Min: ptr(2.0)}, "how many must be met must be a whole number from 1 to 1", ""},
		{Rule{Type: Separate, Each: []Matcher{somersault}, Min: ptr(0.0)}, "how many must be met must be a whole number from 1 to 1", ""},
		{Rule{Type: Separate, Each: []Matcher{{Rotation: exactly(4), Scores: true}}}, "", "Each by a different element: 1 somersault, one that scores"},
		{Rule{Type: Every, Match: &Matcher{Rotation: exactly(4), Scores: true}}, "only a special requirement can say its element scores", ""},
		{Rule{Type: Separate, Each: []Matcher{{Rotation: exactly(4), Or: []Matcher{{Rotation: exactly(8), Scores: true}}}}}, "requirement 1: alternative 1 can't say it scores: its requirement does", ""},
		{Rule{Type: Difficulty, Min: ptr(4.0), Max: ptr(5.7), Whole: true}, "", "Difficulty of the whole routine 4.0 to 5.7"},
	} {
		got := ""
		if err := c.rule.validate(); err != nil {
			got = err.Error()
		}
		if got != c.err {
			t.Errorf("%+v: %q, want %q", c.rule, got, c.err)
		}
		if c.err == "" && Describe(c.rule) != c.words {
			t.Errorf("reads %q, want %q", Describe(c.rule), c.words)
		}
	}

	conflicts := func(scored int, rules ...Rule) []string {
		return Conflicts(Set{Format: Format, Name: "x", ScoredElements: scored, Rules: rules})
	}
	choice := Matcher{Rotation: exactly(4), Scores: true}
	if got := conflicts(1, Rule{Type: Separate, Label: "Two that score", Each: []Matcher{choice, choice}}); len(got) != 1 || !strings.Contains(got[0], "2 of its elements must score, but only 1 may") {
		t.Errorf("too many to score: %q", got)
	}
	if got := conflicts(1, Rule{Type: Difficulty, Min: ptr(7.0)}); len(got) != 1 {
		t.Errorf("one element can't add up to 7.0: %q", got)
	}
	if got := conflicts(1, Rule{Type: Difficulty, Min: ptr(7.0), Whole: true}); len(got) != 0 {
		t.Errorf("a whole routine can: %q", got)
	}
	// Eleven requirements, one of which must be met, fit a routine of ten.
	if got := conflicts(0, Rule{Type: Separate, Min: ptr(1.0), Each: slices.Repeat([]Matcher{somersault}, 11)}); len(got) != 0 {
		t.Errorf("one of eleven: %q", got)
	}
}
