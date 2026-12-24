package requirements

import (
	"slices"
	"strings"
	"testing"

	"tariffCalculator/skills"
)

func skill(rotation int, twists []int, shape skills.Shape, backward bool) skills.TrampolineSkill {
	return skills.TrampolineSkill{Rotation: rotation, TwistDistribution: twists, TakeoffPosition: skills.Feet, Shape: shape, Backward: backward}
}

var (
	frontTuck     = skill(4, []int{0}, skills.Tuck, false)
	backPike      = skill(4, []int{0}, skills.Pike, true)
	baraniTuck    = skill(4, []int{1}, skills.Tuck, false)
	rudi          = skill(4, []int{3}, skills.Straight, false)
	doubleBack    = skill(8, []int{0, 0}, skills.Tuck, true)
	seatDrop      = skills.TrampolineSkill{TwistDistribution: []int{0}, TakeoffPosition: skills.Feet, SeatLanding: true}
	seatToFeet    = skills.TrampolineSkill{TwistDistribution: []int{0}, TakeoffPosition: skills.Seat}
	sampleRoutine = []skills.TrampolineSkill{frontTuck, backPike, baraniTuck, rudi, seatDrop, seatToFeet}
)

func ptr[T any](v T) *T { return &v }

func evaluate(t *testing.T, rules ...Rule) []Result {
	t.Helper()
	set := Set{Format: Format, Name: "Test", Rules: rules}
	if err := set.Validate(); err != nil {
		t.Fatalf("invalid test set: %v", err)
	}
	return Evaluate(set, skills.ValidateRoutine(sampleRoutine))
}

func TestParseAndValidate(t *testing.T) {
	good := `{"format":1,"name":"Novice","rules":[
		{"type":"count","match":{"direction":"backward","rotation":{"min":4}},"min":1,"label":"A back somersault"},
		{"type":"every","match":{"rotation":{"max":5}}},
		{"type":"elements","min":10,"max":10},
		{"type":"difficulty","max":3.5},
		{"type":"position","position":10,"match":{"landing":["feet"]}},
		{"type":"sequence","sequence":[{"fig":"4 - o"},{"fig":"(4 1 o)"}]}
	]}`
	set, err := Parse([]byte(good))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(set.Rules) != 6 || set.Rules[0].Label != "A back somersault" {
		t.Errorf("parsed %+v", set)
	}

	bad := map[string]string{
		"unknown field":       `{"format":1,"name":"x","rules":[],"colour":"red"}`,
		"wrong format":        `{"format":2,"name":"x","rules":[]}`,
		"no name":             `{"format":1,"name":" ","rules":[]}`,
		"unknown type":        `{"format":1,"name":"x","rules":[{"type":"vibes"}]}`,
		"count without match": `{"format":1,"name":"x","rules":[{"type":"count","min":1}]}`,
		"count without bound": `{"format":1,"name":"x","rules":[{"type":"count","match":{}}]}`,
		"fractional count":    `{"format":1,"name":"x","rules":[{"type":"count","match":{},"min":1.5}]}`,
		"min over max":        `{"format":1,"name":"x","rules":[{"type":"elements","min":10,"max":8}]}`,
		"bad shape":           `{"format":1,"name":"x","rules":[{"type":"every","match":{"shapes":["layout"]}}]}`,
		"bad position name":   `{"format":1,"name":"x","rules":[{"type":"every","match":{"landing":["head"]}}]}`,
		"bad direction":       `{"format":1,"name":"x","rules":[{"type":"every","match":{"direction":"sideways"}}]}`,
		"position zero":       `{"format":1,"name":"x","rules":[{"type":"position","position":0,"match":{}}]}`,
		"empty sequence":      `{"format":1,"name":"x","rules":[{"type":"sequence","sequence":[]}]}`,
	}
	for name, data := range bad {
		if _, err := Parse([]byte(data)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}

	// Every problem is reported, not just the first.
	_, err = Parse([]byte(`{"format":1,"name":"","rules":[{"type":"vibes"},{"type":"elements"}]}`))
	if err == nil || strings.Count(err.Error(), "\n") < 2 {
		t.Errorf("want three problems reported, got: %v", err)
	}
}

func TestMatcher(t *testing.T) {
	cases := []struct {
		name string
		m    Matcher
		s    skills.TrampolineSkill
		want bool
	}{
		{"any", Matcher{}, frontTuck, true},
		{"backward somersault", Matcher{Direction: "backward", Rotation: &Range{Min: ptr(4)}}, backPike, true},
		{"forward isn't backward", Matcher{Direction: "backward"}, frontTuck, false},
		{"no twist", Matcher{Twist: &Range{Max: ptr(0)}}, baraniTuck, false},
		{"at least a full twist", Matcher{Twist: &Range{Min: ptr(2)}}, rudi, true},
		{"single somersault at most", Matcher{Rotation: &Range{Max: ptr(7)}}, doubleBack, false},
		{"pike", Matcher{Shapes: []string{"pike"}}, backPike, true},
		{"tuck or pike", Matcher{Shapes: []string{"tuck", "pike"}}, frontTuck, true},
		{"shape that doesn't matter counts as straight", Matcher{Shapes: []string{"straight"}}, rudi, true},
		{"seat landing", Matcher{Landing: []string{"seat"}}, seatDrop, true},
		{"from seat", Matcher{Takeoff: []string{"seat"}}, seatToFeet, true},
		{"tariff at least", Matcher{Tariff: &TariffRange{Min: ptr(0.6)}}, baraniTuck, true},
		{"tariff below", Matcher{Tariff: &TariffRange{Min: ptr(0.6)}}, frontTuck, false},
		{"exact FIG", Matcher{FIG: "4 1 o"}, baraniTuck, true},
		{"FIG ignores brackets and spaces", Matcher{FIG: "(41o)"}, baraniTuck, true},
		{"different FIG", Matcher{FIG: "4 - <"}, frontTuck, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := c.s
			s.SetTariff()
			if got := c.m.Matches(s); got != c.want {
				t.Errorf("Matches = %v, want %v", got, c.want)
			}
		})
	}
}

func TestEvaluate(t *testing.T) {
	results := evaluate(t,
		Rule{Type: Count, Match: &Matcher{Direction: "backward", Rotation: &Range{Min: ptr(4)}}, Min: ptr(1.0)},
		Rule{Type: Count, Match: &Matcher{Rotation: &Range{Min: ptr(8)}}, Max: ptr(0.0)},
		Rule{Type: Count, Match: &Matcher{Twist: &Range{Min: ptr(1)}}, Min: ptr(3.0)},
		Rule{Type: Every, Match: &Matcher{Rotation: &Range{Max: ptr(4)}}},
		Rule{Type: Every, Match: &Matcher{Twist: &Range{Max: ptr(0)}}},
		Rule{Type: Elements, Min: ptr(10.0), Max: ptr(10.0)},
		Rule{Type: Difficulty, Max: ptr(3.0)},
		Rule{Type: Position, Position: 6, Match: &Matcher{Landing: []string{"feet"}}},
		Rule{Type: Position, Position: 10, Match: &Matcher{}},
		Rule{Type: Sequence, Sequence: []Matcher{{FIG: "4 - o", Direction: "forward"}, {FIG: "4 - <"}}},
	)
	want := []struct {
		passed   bool
		elements []int
		detail   string
	}{
		{true, []int{2}, "found 1"},
		{true, nil, "found 0"},
		{false, []int{3, 4}, "found 2"},
		{true, nil, ""},
		{false, []int{3, 4}, "not elements 3, 4"},
		{false, nil, "has 6"},
		{true, nil, "is 2.7"}, // 0.5 + 0.6 + 0.6 + 0.8 + 0.1 + 0.1
		{true, nil, ""},
		{false, []int{10}, "there is no element 10"},
		{false, []int{3, 4, 5, 6}, "differs at 3, 4, 5, 6"},
	}
	for i, w := range want {
		r := results[i]
		if r.Passed != w.passed || r.Detail != w.detail || !equalInts(r.Elements, w.elements) {
			t.Errorf("rule %d (%s): got passed=%v detail=%q elements=%v, want %v %q %v",
				i+1, r.Description, r.Passed, r.Detail, r.Elements, w.passed, w.detail, w.elements)
		}
	}
}

func TestRequiredElements(t *testing.T) {
	set := Set{Format: Format, Name: "x", Rules: []Rule{
		{Type: Count, Match: &Matcher{Direction: "backward"}, Min: ptr(1.0)},
		{Type: Count, Match: &Matcher{Landing: []string{"seat"}}, Min: ptr(1.0)},
		{Type: Count, Match: &Matcher{Rotation: &Range{Min: ptr(8)}}, Max: ptr(0.0)}, // a ban, not a requirement
	}}
	rv := skills.ValidateRoutine(sampleRoutine)
	got := RequiredElements(set, Evaluate(set, rv), rv)
	if len(got) != 2 || !got[2] || !got[5] {
		t.Errorf("RequiredElements = %v, want elements 2 and 5", got)
	}
	// A rule that fails (at most 0 backward) ticks none of its elements.
	set.Rules[0].Max = ptr(0.0)
	if got := RequiredElements(set, Evaluate(set, rv), rv); len(got) != 1 || !got[5] {
		t.Errorf("RequiredElements = %v, want element 5 only", got)
	}
}

func TestDescribe(t *testing.T) {
	cases := []struct {
		rule Rule
		want string
	}{
		{Rule{Type: Count, Label: "A back somersault"}, "A back somersault"},
		{Rule{Type: Count, Match: &Matcher{Direction: "backward", Rotation: &Range{Min: ptr(4)}}, Min: ptr(1.0)}, "At least 1 element: backward, at least 1 somersault"},
		{Rule{Type: Count, Match: &Matcher{Rotation: &Range{Min: ptr(8)}}, Max: ptr(0.0)}, "No elements: at least 2 somersaults"},
		{Rule{Type: Count, Match: &Matcher{Twist: &Range{Min: ptr(3)}}, Min: ptr(2.0), Max: ptr(2.0)}, "Exactly 2 elements: at least 1½ twists"},
		{Rule{Type: Every, Match: &Matcher{Twist: &Range{Max: ptr(0)}, Shapes: []string{"tuck", "pike"}}}, "Every element: no twist, in tuck or pike"},
		{Rule{Type: Every, Match: &Matcher{Rotation: &Range{Max: ptr(5)}}}, "Every element: at most 1¼ somersaults"},
		{Rule{Type: Every, Match: &Matcher{}}, "Every element: any element"},
		{Rule{Type: Elements, Min: ptr(10.0), Max: ptr(10.0)}, "Exactly 10 elements"},
		{Rule{Type: Difficulty, Min: ptr(2.5)}, "Difficulty at least 2.5"},
		{Rule{Type: Position, Position: 10, Match: &Matcher{Landing: []string{"feet"}}}, "Element 10: landing on feet"},
		{Rule{Type: Count, Match: &Matcher{Landing: []string{"seat", "front", "back"}}, Min: ptr(1.0)}, "At least 1 element: landing on seat, front or back"},
		{Rule{Type: Sequence, Sequence: []Matcher{{}, {}}}, "Set routine of 2 elements"},
		{Rule{Type: Sequence, Sequence: []Matcher{{Label: "Tuck jump"}, {Label: "Seat landing"}}}, "Set routine: Tuck jump, Seat landing"},
		{Rule{Type: Separate, Each: []Matcher{{Label: "To front or back"}, {Twist: &Range{Min: ptr(3)}, Rotation: &Range{Max: ptr(5)}}}}, "Each by a different element: To front or back; at most 1¼ somersaults, at least 1½ twists"},
		{Rule{Type: Different}, "No element repeated"},
		{Rule{Type: Difficulty, Cap: ptr(1.7)}, "Each element's difficulty counts at most 1.7"},
		{Rule{Type: Difficulty, Min: ptr(3.3), Cap: ptr(0.7)}, "Difficulty at least 3.3, each element counting at most 0.7"},
	}
	for _, c := range cases {
		if got := Describe(c.rule); got != c.want {
			t.Errorf("Describe = %q, want %q", got, c.want)
		}
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestBuiltinsLoad(t *testing.T) {
	if len(BuiltinGroups()) == 0 || len(Builtins()) == 0 {
		t.Fatal("no built-in sets")
	}
	for _, g := range BuiltinGroups() {
		for _, b := range g.Sets {
			if b.Set.Source == "" {
				t.Errorf("%s: a built-in set must name its source", b.ID)
			}
		}
	}
	if _, ok := LookupBuiltin("builtin:fig-ag1-first"); !ok {
		t.Errorf("a built-in set should be found by reference")
	}
	if _, ok := LookupBuiltin("builtin:nope"); ok {
		t.Errorf("an unknown reference should not be found")
	}
}

// common is a common skill in the given shape.
func common(t *testing.T, key string, shape skills.Shape) skills.TrampolineSkill {
	t.Helper()
	s, ok := skills.CommonSkills[key]
	if !ok {
		t.Fatalf("no common skill %q", key)
	}
	s.Shape = shape
	return s
}

// checkBuiltin evaluates a built-in set against a routine and reports any rule
// that fails, and any transition the routine gets wrong.
func checkBuiltin(t *testing.T, id string, routine []skills.TrampolineSkill) {
	t.Helper()
	set, ok := LookupBuiltin(id)
	if !ok {
		t.Fatalf("no built-in set %s", id)
	}
	rv := skills.ValidateRoutine(routine)
	if rv.HasInvalidTransitions || rv.InterruptedAt >= 0 {
		t.Errorf("%s: the routine itself is wrong: %v", id, rv.Messages)
	}
	for _, r := range Evaluate(set, rv) {
		if !r.Passed {
			t.Errorf("%s: %s: %s", id, r.Description, r.Detail)
		}
	}
}

// The BG set routines, built from the app's own skills, meet their sets.
func TestBuiltinSetRoutines(t *testing.T) {
	c := func(key string) skills.TrampolineSkill { return common(t, key, skills.CommonSkills[key].Shape) }
	jump := func(shape skills.Shape) skills.TrampolineSkill { return common(t, "shapeJump", shape) }
	back := func(shape skills.Shape) skills.TrampolineSkill { return common(t, "backSomersault", shape) }
	front := func(shape skills.Shape) skills.TrampolineSkill { return common(t, "front", shape) }
	barani := func(shape skills.Shape) skills.TrampolineSkill { return common(t, "barani", shape) }
	halfToFront := skills.TrampolineSkill{Rotation: 1, TwistDistribution: []int{1}, TakeoffPosition: skills.Feet, Backward: true}

	routines := map[string][]skills.TrampolineSkill{
		"bg-club-l1": {c("frontDrop"), c("frontToFeet"), jump(skills.Straddle), c("seatDrop"), c("seatToFeet"),
			c("halfTwist"), jump(skills.Tuck), jump(skills.Pike), c("backDrop"), c("backToFeet")},
		"bg-club-l2": {halfToFront, c("frontToFeet"), jump(skills.Straddle), c("seatDrop"), c("seatHalfToSeat"),
			c("seatHalfToFeet"), jump(skills.Tuck), jump(skills.Pike), c("backDrop"), c("backHalfToFeet")},
		"bg-club-l3": {c("fullTwist"), jump(skills.Straddle), c("seatDrop"), c("seatHalfToSeat"), c("seatHalfToFeet"),
			jump(skills.Pike), c("backDrop"), c("backHalfToFeet"), jump(skills.Tuck), front(skills.Tuck)},
		"bg-regional-l1-first": {back(skills.Tuck), jump(skills.Straddle), c("seatDrop"), c("seatHalfToFeet"), c("halfTwist"),
			jump(skills.Pike), c("backDrop"), c("backHalfToFeet"), jump(skills.Tuck), front(skills.Pike)},
		"bg-regional-l2-first": {back(skills.Straight), jump(skills.Straddle), back(skills.Tuck), barani(skills.Tuck), c("halfTwist"),
			jump(skills.Tuck), c("backToSeat"), c("seatHalfToFeet"), jump(skills.Pike), front(skills.Pike)},
		"bg-regional-l3-first": {back(skills.Straight), barani(skills.Straight), jump(skills.Straddle), back(skills.Pike), barani(skills.Pike),
			jump(skills.Tuck), barani(skills.Tuck), back(skills.Tuck), jump(skills.Pike), front(skills.Pike)},
		"bucs-l3-option-1": {c("lazyBack"), c("frontToFeet"), jump(skills.Straddle), back(skills.Pike), barani(skills.Pike),
			jump(skills.Tuck), barani(skills.Tuck), back(skills.Tuck), jump(skills.Pike), c("fullTwist")},
		"bucs-l3-option-2": {back(skills.Straight), barani(skills.Straight), jump(skills.Straddle), back(skills.Tuck), barani(skills.Tuck),
			jump(skills.Pike), c("halfTwist"), jump(skills.Tuck), c("crashDive"), c("backHalfToFeet")},
		"bucs-l4-option-1": {back(skills.Straight), jump(skills.Straddle), barani(skills.Tuck), jump(skills.Tuck), c("halfTwist"),
			jump(skills.Pike), c("backDrop"), c("backHalfToFeet"), jump(skills.Tuck), front(skills.Tuck)},
		"bucs-l4-option-2": {back(skills.Pike), jump(skills.Straddle), back(skills.Tuck), jump(skills.Pike), c("halfTwist"),
			jump(skills.Tuck), halfToFront, c("frontToFeet"), jump(skills.Tuck), barani(skills.Pike)},
		"bucs-l5-option-1": {back(skills.Tuck), jump(skills.Straddle), c("seatDrop"), c("seatHalfToSeat"), c("seatHalfToFeet"),
			jump(skills.Pike), c("backDrop"), c("backHalfToFeet"), jump(skills.Tuck), front(skills.Pike)},
		"bucs-l5-option-2": {back(skills.Pike), jump(skills.Straddle), c("halfToSeat"), c("seatHalfToFeet"), c("halfTwist"),
			jump(skills.Tuck), c("frontDrop"), c("frontToFeet"), jump(skills.Pike), front(skills.Tuck)},
		"bucs-l6-option-1": {c("fullTwist"), jump(skills.Straddle), c("seatDrop"), c("seatHalfToSeat"), c("seatHalfToFeet"),
			jump(skills.Pike), c("backDrop"), c("backHalfToFeet"), jump(skills.Tuck), front(skills.Tuck)},
		"bucs-l6-option-2": {back(skills.Tuck), jump(skills.Straddle), c("seatDrop"), c("seatHalfToSeat"), c("seatHalfToFeet"),
			jump(skills.Tuck), halfToFront, c("frontToFeet"), jump(skills.Pike), c("fullTwist")},
		"bucs-l7-option-1": {c("halfTwist"), jump(skills.Straddle), c("seatDrop"), c("seatToFeet"), c("halfTwist"),
			jump(skills.Pike), c("halfToSeat"), c("seatHalfToFeet"), jump(skills.Tuck), c("fullTwist")},
		"bucs-l7-option-2": {c("fullTwist"), jump(skills.Straddle), c("seatDrop"), c("seatHalfToFeet"), jump(skills.Pike),
			c("seatDrop"), c("seatToFeet"), jump(skills.Tuck), c("frontDrop"), c("frontToFeet")},
		"isto-novice-set-a": {c("fullTwist"), jump(skills.Straddle), c("halfTwist"), c("seatDrop"), c("seatHalfToSeat"),
			c("seatToFeet"), jump(skills.Tuck), jump(skills.Pike), c("backDrop"), c("backToFeet")},
		"isto-novice-set-b": {c("frontDrop"), c("frontToFeet"), jump(skills.Pike), c("seatDrop"), c("seatHalfToSeat"),
			c("seatHalfToFeet"), jump(skills.Tuck), c("fullTwist"), jump(skills.Straddle), c("halfTwist")},
		"isto-intermediate-set-a": {back(skills.Tuck), jump(skills.Straddle), c("fullTwist"), jump(skills.Pike), c("seatDrop"),
			c("seatHalfToSeat"), c("seatToFeet"), jump(skills.Tuck), halfToFront, c("frontToFeet")},
		"isto-intermediate-set-b": {c("backDrop"), c("backHalfToFeet"), jump(skills.Straddle), c("halfToSeat"), c("seatHalfToFeet"),
			c("fullTwist"), jump(skills.Pike), c("halfTwist"), jump(skills.Tuck), front(skills.Tuck)},
		"isto-intervanced-set-a": {barani(skills.Pike), jump(skills.Tuck), back(skills.Tuck), c("seatDrop"), c("seatHalfToFeet"),
			jump(skills.Straddle), c("backDrop"), c("backToFeet"), jump(skills.Pike), front(skills.Pike)},
		"isto-intervanced-set-b": {c("frontDrop"), c("frontToFeet"), jump(skills.Straddle), back(skills.Pike), jump(skills.Tuck),
			barani(skills.Tuck), c("seatDrop"), c("seatHalfToFeet"), jump(skills.Pike), front(skills.Tuck)},
		"isto-advanced-set-a": {back(skills.Pike), barani(skills.Tuck), jump(skills.Straddle), c("backToSeat"), c("seatHalfToFeet"),
			c("halfTwist"), jump(skills.Tuck), c("crashDive"), c("backHalfToFeet"), front(skills.Pike)},
		"isto-advanced-set-b": {c("lazyBack"), c("frontToFeet"), jump(skills.Straddle), back(skills.Pike), jump(skills.Pike),
			barani(skills.Pike), back(skills.Tuck), c("fullTwist"), jump(skills.Tuck), barani(skills.Straight)},
		"isto-disability-l1-set": {c("frontDrop"), c("frontToFeet"), jump(skills.Straddle), c("seatDrop"), c("seatHalfToFeet"),
			jump(skills.Tuck), c("halfTwist"), jump(skills.Pike), c("backDrop"), c("backToFeet")},
		"isto-disability-l2-set": {halfToFront, c("frontToFeet"), jump(skills.Straddle), c("seatDrop"), c("seatHalfToSeat"),
			c("seatHalfToFeet"), c("halfTwist"), jump(skills.Pike), c("backDrop"), c("backHalfToFeet")},
		"isto-disability-l3-set": {c("halfTwist"), jump(skills.Straddle), c("seatDrop"), c("seatHalfToSeat"), c("seatHalfToFeet"),
			jump(skills.Pike), c("backDrop"), c("backHalfToFeet"), jump(skills.Tuck), front(skills.Tuck)},
	}
	// The disability routines repeat others.
	routines["bucs-disability-l1-option-1"] = routines["bg-regional-l1-first"]
	routines["bucs-disability-l1-option-2"] = routines["bg-regional-l2-first"]
	routines["bucs-disability-l2-option-1"] = routines["bucs-l7-option-1"]
	routines["bucs-disability-l2-option-2"] = routines["bg-club-l3"]
	routines["isto-disability-l4-set"] = routines["bucs-l5-option-1"]
	// ISTO 2027's.
	for id, routine := range map[string][]skills.TrampolineSkill{
		"l1-set-a": {c("backDrop"), c("backToFeet"), jump(skills.Straddle), c("halfTwist"), c("seatDrop"),
			c("seatHalfToSeat"), c("seatHalfToFeet"), jump(skills.Tuck), c("fullTwist"), jump(skills.Pike)},
		"l1-set-b": {jump(skills.Pike), c("fullTwist"), c("halfToSeat"), c("seatHalfToSeat"), c("seatToFeet"),
			jump(skills.Straddle), c("halfTwist"), jump(skills.Tuck), c("frontDrop"), c("frontToFeet")},
		"l2-set-a": {back(skills.Tuck), c("seatDrop"), c("seatHalfToFeet"), jump(skills.Pike), c("backDrop"),
			c("backHalfToFeet"), jump(skills.Straddle), c("frontDrop"), c("frontToFeet"), c("fullTwist")},
		"l2-set-b": {halfToFront, c("frontToFeet"), jump(skills.Tuck), c("fullTwist"), jump(skills.Straddle),
			c("backDrop"), c("backToFeet"), c("halfTwist"), jump(skills.Pike), front(skills.Tuck)},
		"l3-set-a": {back(skills.Pike), jump(skills.Pike), c("backDrop"), c("backHalfToFeet"), jump(skills.Tuck),
			barani(skills.Tuck), c("halfToSeat"), c("seatHalfToFeet"), jump(skills.Straddle), front(skills.Tuck)},
		"l3-set-b": {barani(skills.Pike), c("halfTwist"), jump(skills.Tuck), back(skills.Tuck), c("fullTwist"),
			jump(skills.Straddle), c("frontDrop"), c("frontToFeet"), jump(skills.Pike), front(skills.Pike)},
		"l4-set-a": {back(skills.Straight), barani(skills.Tuck), jump(skills.Straddle), barani(skills.Pike), jump(skills.Pike),
			c("backToSeat"), c("seatHalfToFeet"), jump(skills.Tuck), c("crashDive"), c("backHalfToFeet")},
		"l4-set-a-ball-out": {back(skills.Straight), barani(skills.Tuck), jump(skills.Straddle), barani(skills.Pike), jump(skills.Pike),
			c("backToSeat"), c("seatHalfToFeet"), jump(skills.Tuck), c("crashDive"), c("ballOut")},
		"l4-set-b": {c("lazyBack"), c("frontToFeet"), jump(skills.Straddle), barani(skills.Tuck), back(skills.Pike),
			jump(skills.Tuck), back(skills.Tuck), c("fullTwist"), jump(skills.Pike), front(skills.Pike)},
		"l4-set-b-cody": {c("lazyBack"), c("cody"), jump(skills.Straddle), barani(skills.Tuck), back(skills.Pike),
			jump(skills.Tuck), back(skills.Tuck), c("fullTwist"), jump(skills.Pike), front(skills.Pike)},
	} {
		routines["isto-2027-"+id] = routine
	}
	for id, routine := range routines {
		checkBuiltin(t, id, routine)
	}
	// Every built-in set routine is covered.
	for _, b := range Builtins() {
		if b.Set.Rules[0].Type == Sequence && routines[b.ID] == nil {
			t.Errorf("%s: no test routine", b.ID)
		}
	}

	// The wrong shape somewhere is caught.
	wrong := slices.Clone(routines["bg-regional-l3-first"])
	wrong[3] = back(skills.Tuck)
	set, _ := LookupBuiltin("bg-regional-l3-first")
	if r := Evaluate(set, skills.ValidateRoutine(wrong))[0]; r.Passed || !equalInts(r.Elements, []int{4}) || r.Detail != "differs at 4 (Back somersault (P))" {
		t.Errorf("a back tuck instead of a back pike: got %+v", r)
	}
}

// Routines meeting the FIG special requirements pass them.
func TestBuiltinSpecialRequirements(t *testing.T) {
	c := func(key string) skills.TrampolineSkill { return common(t, key, skills.CommonSkills[key].Shape) }
	back := func(shape skills.Shape) skills.TrampolineSkill { return common(t, "backSomersault", shape) }
	front := func(shape skills.Shape) skills.TrampolineSkill { return common(t, "front", shape) }
	barani := func(shape skills.Shape) skills.TrampolineSkill { return common(t, "barani", shape) }

	// Every element at least ¾ somersault; a back landing (crash dive), a
	// front landing (lazy back) and a full back meet the requirements.
	ag1 := []skills.TrampolineSkill{barani(skills.Tuck), back(skills.Pike), c("crashDive"), c("ballOut"),
		c("lazyBack"), c("cody"), c("fullBack"), front(skills.Pike), back(skills.Straight), barani(skills.Pike)}
	checkBuiltin(t, "fig-ag1-first", ag1)

	// One element under ¾ somersault (the back drop, which is also "to back"),
	// a ball-out "from back", a double back and a Rudi.
	doubleBack := skill(8, []int{0, 0}, skills.Tuck, true)
	ag2 := []skills.TrampolineSkill{barani(skills.Tuck), c("backDrop"), c("ballOut"), doubleBack, c("rudi"),
		back(skills.Pike), front(skills.Pike), back(skills.Straight), barani(skills.Straight), c("fullBack")}
	checkBuiltin(t, "fig-ag2-junior-first", ag2)

	// BUCS Level 1: at least nine somersaults of ¾ or more, including a crash
	// dive (¾ to back) straight into a ball-out (1¼), or a full twisting
	// somersault.
	l1 := []skills.TrampolineSkill{barani(skills.Tuck), back(skills.Pike), c("crashDive"), c("ballOut"),
		back(skills.Tuck), front(skills.Pike), back(skills.Straight), barani(skills.Pike), front(skills.Tuck), barani(skills.Straight)}
	checkBuiltin(t, "bucs-l1-first", l1)
	l1[2], l1[3] = c("fullBack"), front(skills.Straight) // the alternative: a full back
	checkBuiltin(t, "bucs-l1-first", l1)
	l1[2], l1[3] = c("lazyBack"), c("frontToFeet") // neither: ¾ to front, but then only a quarter
	set, _ := LookupBuiltin("bucs-l1-first")
	for _, r := range Evaluate(set, skills.ValidateRoutine(l1)) {
		if set.Rules[r.Rule].Type == Includes && (r.Passed || r.Detail != "not found") {
			t.Errorf("neither option: got %+v", r)
		}
	}

	// Missing the double: reported, and the other requirements still met.
	ag2[3] = back(skills.Tuck)
	set, _ = LookupBuiltin("fig-ag2-junior-first")
	for _, r := range Evaluate(set, skills.ValidateRoutine(ag2)) {
		if set.Rules[r.Rule].Type == Separate && (r.Passed || r.Detail != "missing: A double front or back somersault, with or without twist") {
			t.Errorf("without a double: got %+v", r)
		}
	}
}

func TestSeparateRequirements(t *testing.T) {
	// Twisting elements are 3 (Barani) and 4 (Rudi), but only the Barani
	// matches "4 1 o": the first requirement must give way and take the Rudi.
	results := evaluate(t, Rule{Type: Separate, Each: []Matcher{
		{Twist: &Range{Min: ptr(1)}},
		{FIG: "4 1 o"},
	}})
	if r := results[0]; !r.Passed || !equalInts(r.Assigned, []int{4, 3}) || r.Detail != "by elements 4, 3" {
		t.Errorf("got passed=%v assigned=%v detail=%q", r.Passed, r.Assigned, r.Detail)
	}

	// The seat drop (element 5) is the only element for either requirement,
	// and one element can't meet both.
	results = evaluate(t, Rule{Type: Separate, Each: []Matcher{
		{Takeoff: []string{"feet"}, Rotation: &Range{Max: ptr(0)}},
		{Label: "Landing on the seat", Landing: []string{"seat"}},
	}})
	if r := results[0]; r.Passed || !equalInts(r.Assigned, []int{5, 0}) || r.Detail != "missing: Landing on the seat" {
		t.Errorf("got passed=%v assigned=%v detail=%q", r.Passed, r.Assigned, r.Detail)
	}

	set := Set{Format: Format, Name: "x", Rules: []Rule{{Type: Separate, Each: []Matcher{{FIG: "4 1 o"}, {Landing: []string{"seat"}}}}}}
	rv := skills.ValidateRoutine(sampleRoutine)
	if got := RequiredElements(set, Evaluate(set, rv), rv); len(got) != 2 || !got[3] || !got[5] {
		t.Errorf("RequiredElements = %v, want elements 3 and 5", got)
	}
}

func TestDifferentElements(t *testing.T) {
	set := Set{Format: Format, Name: "x", Rules: []Rule{{Type: Different}}}
	if r := Evaluate(set, skills.ValidateRoutine(sampleRoutine))[0]; !r.Passed {
		t.Errorf("no repeats: got %+v", r)
	}
	repeated := append(slices.Clone(sampleRoutine), skill(4, []int{0}, skills.Pike, false), frontTuck)
	if r := Evaluate(set, skills.ValidateRoutine(repeated))[0]; r.Passed || !equalInts(r.Elements, []int{8}) || r.Detail != "element 8 repeats element 1" {
		t.Errorf("a front pike is a different element, a second front tuck isn't: got %+v", r)
	}
}

func TestDifficultyCap(t *testing.T) {
	// Tariffs 0.5, 0.6, 0.6, 0.8, 0.1, 0.1: capped at 0.5, 0.5 + 0.5×3 + 0.2 = 2.2.
	results := evaluate(t,
		Rule{Type: Difficulty, Min: ptr(2.5), Cap: ptr(0.5)},
		Rule{Type: Difficulty, Cap: ptr(1.7)},
	)
	if r := results[0]; r.Passed || r.Detail != "is 2.2 with the cap (2.7 without)" {
		t.Errorf("capped minimum: got passed=%v detail=%q", r.Passed, r.Detail)
	}
	if r := results[1]; !r.Passed || r.Detail != "is 2.7" {
		t.Errorf("cap alone: got passed=%v detail=%q", r.Passed, r.Detail)
	}

	for name, data := range map[string]string{
		"negative cap":           `{"format":1,"name":"x","rules":[{"type":"difficulty","cap":-1}]}`,
		"separate without items": `{"format":1,"name":"x","rules":[{"type":"separate","each":[]}]}`,
	} {
		if _, err := Parse([]byte(data)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestIncludes(t *testing.T) {
	baraniThenFront := []Matcher{{FIG: "4 1 o"}, {FIG: "4 - o"}} // both present, but not in this order
	results := evaluate(t,
		Rule{Type: Includes, Options: [][]Matcher{{{Landing: []string{"seat"}}, {Takeoff: []string{"seat"}}}}},
		Rule{Type: Includes, Options: [][]Matcher{baraniThenFront}},
		Rule{Type: Includes, Options: [][]Matcher{baraniThenFront, {{FIG: "4 3"}}}},
	)
	want := []struct {
		passed   bool
		elements []int
		detail   string
	}{
		{true, []int{5, 6}, "by elements 5, 6"},
		{false, nil, "not found"},
		{true, []int{4}, "by element 4"},
	}
	for i, w := range want {
		if r := results[i]; r.Passed != w.passed || !equalInts(r.Elements, w.elements) || r.Detail != w.detail {
			t.Errorf("rule %d: got passed=%v elements=%v detail=%q", i+1, r.Passed, r.Elements, r.Detail)
		}
	}

	if got := Describe(Rule{Type: Includes, Options: [][]Matcher{
		{{Label: "¾ to front or back"}, {Label: "1¼ somersault"}},
		{{Label: "A full somersault with a full twist"}},
	}}); got != "Includes one of: ¾ to front or back, then 1¼ somersault; or A full somersault with a full twist" {
		t.Errorf("Describe = %q", got)
	}
	for name, data := range map[string]string{
		"no options":   `{"format":1,"name":"x","rules":[{"type":"includes","options":[]}]}`,
		"empty option": `{"format":1,"name":"x","rules":[{"type":"includes","options":[[]]}]}`,
	} {
		if _, err := Parse([]byte(data)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

// BUCS FIG Level allows two body landings; seat landings don't count.
func TestBUCSBodyLandings(t *testing.T) {
	c := func(key string) skills.TrampolineSkill { return common(t, key, skills.CommonSkills[key].Shape) }
	set, _ := LookupBuiltin("bucs-fig")
	limit := func(routine []skills.TrampolineSkill) Result {
		t.Helper()
		for _, r := range Evaluate(set, skills.ValidateRoutine(routine)) {
			if strings.Contains(r.Description, "front or back landings") {
				return r
			}
		}
		t.Fatal("no body landing rule")
		return Result{}
	}
	twoAndSeats := []skills.TrampolineSkill{c("crashDive"), c("ballOut"), c("lazyBack"), c("cody"),
		c("seatDrop"), c("seatToFeet"), c("seatDrop"), c("seatToFeet")}
	if r := limit(twoAndSeats); !r.Passed {
		t.Errorf("two body landings and two seat landings: got %+v", r)
	}
	three := append(twoAndSeats, c("backDrop"), c("backToFeet"))
	if r := limit(three); r.Passed || !equalInts(r.Elements, []int{1, 3, 9}) {
		t.Errorf("three body landings: got %+v", r)
	}
}

// Every built-in set routine loads as a real routine that meets its own set,
// with every element a named skill.
func TestSetRoutineLoads(t *testing.T) {
	loaded := 0
	for _, b := range Builtins() {
		routine, ok := SetRoutine(b.Set)
		if !ok {
			if b.Set.Rules[0].Type == Sequence {
				t.Errorf("%s: its set routine didn't load", b.ID)
			}
			continue
		}
		loaded++
		rv := skills.ValidateRoutine(routine)
		if rv.HasInvalidTransitions || rv.InterruptedAt >= 0 {
			t.Errorf("%s: the loaded routine isn't valid: %v", b.ID, rv.Messages)
		}
		for _, r := range Evaluate(b.Set, rv) {
			if !r.Passed {
				t.Errorf("%s: the loaded routine fails %s: %s", b.ID, r.Description, r.Detail)
			}
		}
		for i, s := range routine {
			if s.Name == "Custom Skill" {
				t.Errorf("%s: element %d has no name: %+v", b.ID, i+1, s)
			}
		}
	}
	if loaded != 42 {
		t.Errorf("loaded %d set routines, want 42", loaded)
	}
	if _, ok := SetRoutine(Set{Rules: []Rule{{Type: Different}}}); ok {
		t.Errorf("a set without a set routine has nothing to load")
	}
	if _, ok := (Matcher{Rotation: &Range{Min: ptr(20)}}).Example(); ok {
		t.Errorf("a matcher no skill can meet has no example")
	}
}

// A set routine made from a built routine loads back as the same skills, and
// is met by them: drops, seat work, shaped jumps, singles and doubles with
// the twist in either phase.
func TestSetRoutineFromSkills(t *testing.T) {
	var routine []skills.TrampolineSkill
	for _, key := range []string{"seatDrop", "seatHalfToFeet", "backDrop", "backToFeet", "frontDrop", "frontToFeet", "barani", "backSomersault", "fullBack", "halfOut", "fullFull", "doubleBack", "ballOut", "halfToSeat"} {
		s := skills.CommonSkills[key]
		s.Name = skills.FindCommonSkillName(s)
		routine = append(routine, s)
	}
	tuckJump := skills.TrampolineSkill{Rotation: 0, TwistDistribution: []int{0}, TakeoffPosition: skills.Feet, Shape: skills.Tuck}
	pikedBack := skills.CommonSkills["backSomersault"]
	pikedBack.Shape = skills.Pike
	fullIn := skills.TrampolineSkill{Rotation: 8, TwistDistribution: []int{2, 0}, TakeoffPosition: skills.Feet, Shape: skills.Pike, Backward: true}
	labelled := skills.CommonSkills["barani"]
	labelled.CustomName = "Our barani"
	routine = append(routine, tuckJump, pikedBack, fullIn, labelled)

	set := SetRoutineFrom("Club routine", routine)
	if err := set.Validate(); err != nil {
		t.Fatal(err)
	}
	if !set.NoDifficulty || !set.RepeatsAllowed {
		t.Error("a set routine scores no difficulty and allows repeats")
	}
	loaded, ok := SetRoutine(set)
	if !ok || len(loaded) != len(routine) {
		t.Fatalf("loads %d skills (ok %v), want %d", len(loaded), ok, len(routine))
	}
	for i := range routine {
		want, got := routine[i], loaded[i]
		want.NormalizePhases()
		if !got.Equal(&want) || got.Shape != want.Shape && want.ShapeIsRelevant() || got.SeatLanding != want.SeatLanding || got.TakeoffPosition != want.TakeoffPosition {
			t.Errorf("element %d: loaded %s %v, want %s %v", i+1, got.Name, got.TwistDistribution, want.Name, want.TwistDistribution)
		}
	}
	if set.Rules[0].Sequence[len(routine)-1].Label != "Our barani" {
		t.Error("an element keeps the coach's label")
	}
	for _, r := range Evaluate(set, skills.ValidateRoutineWith(routine, skills.ValidateOptions{AllowRepeats: true})) {
		if !r.Passed {
			t.Errorf("the routine meets its own set routine: %s %s", r.Description, r.Detail)
		}
	}
	// A different direction or landing doesn't.
	other := append([]skills.TrampolineSkill{}, routine...)
	other[2] = skills.CommonSkills["frontDrop"]
	if r := Evaluate(set, skills.ValidateRoutineWith(other, skills.ValidateOptions{AllowRepeats: true})); r[0].Passed {
		t.Error("a front drop in place of a back drop isn't the set routine")
	}
}

// A rule that doesn't say which skill is listed, and isn't met by anything
// until it does; a position's "any element" is a rule of its own.
func TestVague(t *testing.T) {
	set := Set{Format: Format, Name: "x", Rules: []Rule{
		{Type: Count, Match: &Matcher{}, Min: ptr(1.0)},
		{Type: Count, Match: &Matcher{Direction: "backward", Or: []Matcher{{}}}, Min: ptr(1.0)},
		{Type: Includes, Options: [][]Matcher{{{Direction: "backward"}, {}}}},
		{Type: Position, Position: 1, Match: &Matcher{}},
	}}
	want := []string{"rule 1 doesn't say which skill", "rule 2: other skill 1 doesn't say which skill", "rule 3: option 1, element 2 doesn't say which skill"}
	if got := Vague(set); !slices.Equal(got, want) {
		t.Errorf("Vague = %q", got)
	}
	if res := Evaluate(set, skills.ValidateRoutine(sampleRoutine))[0]; res.Passed || res.Detail != "Choose which skill first" {
		t.Errorf("an open Must include isn't met: %+v", res)
	}
}
