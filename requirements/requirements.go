// Package requirements checks a routine against a set of competition rules:
// required and forbidden elements, element counts, difficulty limits and set
// routines (ADR 0003). A Set is plain JSON so coaches can write, share and
// adjust their own; built-in sets use the same format.
package requirements

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"tariffCalculator/skills"
)

// Format is the current version of the requirement set JSON.
const Format = 1

// Set is a named group of rules, e.g. one competition level.
type Set struct {
	Format      int    `json:"format"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Source      string `json:"source,omitempty"` // where the rules come from, and which season
	Rules       []Rule `json:"rules"`
	// How routines checked against the set are scored. Set (compulsory)
	// routines usually have neither difficulty nor a rule against repeats.
	NoDifficulty   bool `json:"no_difficulty,omitempty"`   // difficulty isn't scored
	RepeatsAllowed bool `json:"repeats_allowed,omitempty"` // elements may be repeated
	RepeatsOnce    bool `json:"repeats_once,omitempty"`    // with RepeatsAllowed: a repeat's difficulty isn't counted again
	ScoredElements int  `json:"scored_elements,omitempty"` // only this many elements score difficulty (0: all)
}

// Rule types.
const (
	Count      = "count"      // at least Min / at most Max elements match Match
	Every      = "every"      // every element matches Match
	Elements   = "elements"   // the number of elements is within Min/Max
	Difficulty = "difficulty" // the counted difficulty is within Min/Max
	Position   = "position"   // the element at Position (1-based) matches Match
	Sequence   = "sequence"   // a set routine: element i matches Sequence[i], and no more
	Separate   = "separate"   // special requirements: each of Each (or Min of them) is met by a different element
	Different  = "different"  // no element is repeated (CoP §14)
	Includes   = "includes"   // at least one of Options appears: its elements, consecutively
	Linked     = "linked"     // at least Min / at most Max pairs of elements one straight after another both match Match, and at most Row in a row
	// Track is one of a club's own skills to track on a club level (ADR
	// 0011), Item its id: something no routine shows (a handstand, a drill),
	// so a routine is never checked against it. It keeps its place among the
	// level's rules.
	Track = "track"
)

// RuleTypes lists the rule types in the order the editor offers them.
var RuleTypes = []string{Separate, Includes, Count, Linked, Every, Different, Elements, Difficulty, Position, Sequence}

// Rule is one requirement. Which fields apply depends on Type.
type Rule struct {
	Type     string    `json:"type"`
	Label    string    `json:"label,omitempty"` // the author's wording; a description is generated otherwise
	Match    *Matcher  `json:"match,omitempty"`
	Min      *float64  `json:"min,omitempty"`
	Max      *float64  `json:"max,omitempty"`
	Position int       `json:"position,omitempty"`
	Sequence []Matcher `json:"sequence,omitempty"`
	Each     []Matcher `json:"each,omitempty"` // separate: the requirements, one element each
	// Options are the alternatives of an includes rule, each one or more
	// elements performed one after another, e.g. "¾ to front, then 1¼".
	Options [][]Matcher `json:"options,omitempty"`
	// Cap limits how much one element's difficulty counts towards a difficulty
	// rule, as in age-group competition: a harder element may be performed but
	// counts as the cap (CoP §17.1).
	Cap *float64 `json:"cap,omitempty"`
	// Whole has a difficulty rule add up every element that counts, where
	// only some score (Set.ScoredElements): a limit on the whole routine.
	Whole bool `json:"whole,omitempty"`
	// Row is the most elements a linked rule allows one straight after
	// another, 0 for no limit: "two in a row, up to twice" is two pairs, but
	// so are three in a row.
	Row int `json:"row,omitempty"`
	// Item is a track rule's club skill, by its id in the club.
	Item string `json:"item,omitempty"`
}

// Range bounds a whole number; either end may be open.
type Range struct {
	Min *int `json:"min,omitempty"`
	Max *int `json:"max,omitempty"`
}

// TariffRange bounds a tariff; either end may be open.
type TariffRange struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
}

// Matcher describes elements; every condition given must hold. Shapes only
// distinguish skills whose shape matters: other skills (twisting jumps, drops,
// singles with a full twist or more) count as straight.
type Matcher struct {
	Label     string       `json:"label,omitempty"`     // the author's wording, e.g. "Landing on the front"
	Rotation  *Range       `json:"rotation,omitempty"`  // quarter somersaults
	Direction string       `json:"direction,omitempty"` // "forward" or "backward"
	Twist     *Range       `json:"twist,omitempty"`     // total half twists
	Shapes    []string     `json:"shapes,omitempty"`    // tuck, pike, straight, straddle
	Takeoff   []string     `json:"takeoff,omitempty"`   // feet, front, back, seat
	Landing   []string     `json:"landing,omitempty"`   // feet, front, back, seat
	Tariff    *TariffRange `json:"tariff,omitempty"`
	FIG       string       `json:"fig,omitempty"` // exact FIG notation, e.g. "4 - o"
	// Or are other skills that count too, which needn't fit the same
	// description: a skill counts if it fits this one or any of these
	// ("a front somersault, or a barani"). They have no Or of their own.
	Or []Matcher `json:"or,omitempty"`
	// Scores, on one of a separate rule's requirements, says the element
	// meeting it is one of those that score, where only some do
	// (Set.ScoredElements): "2 skills of your choice, whose difficulty counts".
	Scores bool `json:"scores,omitempty"`
}

var (
	shapeNames    = []string{"tuck", "pike", "straight", "straddle"}
	positionNames = []string{"feet", "front", "back", "seat"}
)

// Parse reads a requirement set from JSON and validates it. Unknown fields are
// errors, so typos in hand-written sets are caught.
func Parse(data []byte) (Set, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var s Set
	if err := dec.Decode(&s); err != nil {
		return Set{}, fmt.Errorf("reading requirements: %w", err)
	}
	return s, s.Validate()
}

// Validate reports everything wrong with a set, one problem per line.
func (s Set) Validate() error {
	var errs []error
	if s.Format != Format {
		errs = append(errs, fmt.Errorf("format must be %d, got %d", Format, s.Format))
	}
	if strings.TrimSpace(s.Name) == "" {
		errs = append(errs, errors.New("the requirements need a name"))
	}
	if s.ScoredElements < 0 || s.ScoredElements > skills.RoutineLength {
		errs = append(errs, fmt.Errorf("the number of elements that score must be 0 (all) to %d", skills.RoutineLength))
	}
	for i, r := range s.Rules {
		if err := r.validate(); err != nil {
			errs = append(errs, fmt.Errorf("rule %d: %w", i+1, err))
		}
	}
	return errors.Join(errs...)
}

func (r Rule) validate() error {
	var errs []error
	needMatch := func() {
		if r.Match == nil {
			errs = append(errs, errors.New("needs a description of the elements"))
		} else if err := r.Match.validate(); err != nil {
			errs = append(errs, err)
		}
	}
	needBounds := func(whole bool) {
		if r.Min == nil && r.Max == nil {
			errs = append(errs, errors.New("needs a minimum or a maximum"))
		}
		for _, v := range []*float64{r.Min, r.Max} {
			if v != nil && (*v < 0 || (whole && *v != math.Trunc(*v))) {
				errs = append(errs, fmt.Errorf("%v must be a whole number of at least 0", *v))
			}
		}
		if r.Min != nil && r.Max != nil && *r.Min > *r.Max {
			errs = append(errs, errors.New("minimum is more than maximum"))
		}
	}

	if r.Type != Separate && slices.ContainsFunc(r.matchers(), func(m Matcher) bool { return m.Scores }) {
		errs = append(errs, errors.New("only a special requirement can say its element scores"))
	}
	switch r.Type {
	case Count:
		needMatch()
		needBounds(true)
	case Linked:
		needMatch()
		if r.Row == 0 || r.Min != nil || r.Max != nil {
			needBounds(true)
		}
		if r.Row != 0 && r.Row < 2 {
			errs = append(errs, errors.New("the most in a row must be 2 or more (for none linked, allow 0 pairs)"))
		}
	case Every:
		needMatch()
	case Elements:
		needBounds(true)
	case Difficulty:
		if r.Cap == nil || r.Min != nil || r.Max != nil {
			needBounds(false)
		} else if *r.Cap < 0 {
			errs = append(errs, errors.New("the cap can't be negative"))
		}
	case Position:
		needMatch()
		if r.Position < 1 {
			errs = append(errs, errors.New("position must be 1 or more"))
		}
	case Sequence:
		if len(r.Sequence) == 0 {
			errs = append(errs, errors.New("a set routine needs at least one element"))
		}
		for i, m := range r.Sequence {
			if err := m.validate(); err != nil {
				errs = append(errs, fmt.Errorf("element %d: %w", i+1, err))
			}
		}
	case Separate:
		if len(r.Each) == 0 {
			errs = append(errs, errors.New("needs at least one requirement"))
		}
		for i, m := range r.Each {
			if err := m.validate(); err != nil {
				errs = append(errs, fmt.Errorf("requirement %d: %w", i+1, err))
			}
		}
		if n := r.Min; n != nil && (*n < 1 || *n > float64(len(r.Each)) || *n != math.Trunc(*n)) {
			errs = append(errs, fmt.Errorf("how many must be met must be a whole number from 1 to %d", len(r.Each)))
		}
	case Includes:
		if len(r.Options) == 0 {
			errs = append(errs, errors.New("needs at least one option"))
		}
		for i, option := range r.Options {
			if len(option) == 0 {
				errs = append(errs, fmt.Errorf("option %d needs at least one element", i+1))
			}
			for j, m := range option {
				if err := m.validate(); err != nil {
					errs = append(errs, fmt.Errorf("option %d, element %d: %w", i+1, j+1, err))
				}
			}
		}
	case Different:
	case Track:
		if strings.TrimSpace(r.Item) == "" {
			errs = append(errs, errors.New("needs one of the club's own skills"))
		}
	default:
		errs = append(errs, fmt.Errorf("unknown rule type %q", r.Type))
	}
	return errors.Join(errs...)
}

// matchers are all of a rule's matchers, but for others' alternatives.
func (r Rule) matchers() []Matcher {
	out := slices.Concat(append([][]Matcher{r.Sequence, r.Each}, r.Options...)...)
	if r.Match != nil {
		out = append(out, *r.Match)
	}
	return out
}

// Validate reports what's wrong with a matcher on its own, e.g. outside a set.
func (m Matcher) Validate() error { return m.validate() }

func (m Matcher) validate() error {
	var errs []error
	for k, o := range m.Or {
		if len(o.Or) > 0 {
			errs = append(errs, fmt.Errorf("alternative %d can't have alternatives of its own", k+1))
		}
		if o.Scores {
			errs = append(errs, fmt.Errorf("alternative %d can't say it scores: its requirement does", k+1))
		}
		if err := o.validate(); err != nil {
			errs = append(errs, fmt.Errorf("alternative %d: %w", k+1, err))
		}
	}
	checkRange := func(name string, r *Range) {
		if r == nil {
			return
		}
		if (r.Min != nil && *r.Min < 0) || (r.Max != nil && *r.Max < 0) {
			errs = append(errs, fmt.Errorf("%s can't be negative", name))
		}
		if r.Min != nil && r.Max != nil && *r.Min > *r.Max {
			errs = append(errs, fmt.Errorf("%s minimum is more than maximum", name))
		}
	}
	checkRange("rotation", m.Rotation)
	checkRange("twist", m.Twist)
	if m.Tariff != nil && m.Tariff.Min != nil && m.Tariff.Max != nil && *m.Tariff.Min > *m.Tariff.Max {
		errs = append(errs, errors.New("tariff minimum is more than maximum"))
	}
	if m.Direction != "" && m.Direction != "forward" && m.Direction != "backward" {
		errs = append(errs, fmt.Errorf("direction must be forward or backward, got %q", m.Direction))
	}
	for _, v := range m.Shapes {
		if !slices.Contains(shapeNames, v) {
			errs = append(errs, fmt.Errorf("unknown shape %q", v))
		}
	}
	for _, list := range [][]string{m.Takeoff, m.Landing} {
		for _, v := range list {
			if !slices.Contains(positionNames, v) {
				errs = append(errs, fmt.Errorf("unknown position %q", v))
			}
		}
	}
	return errors.Join(errs...)
}

// Matches reports whether a skill meets every condition of the matcher.
func (m Matcher) Matches(s skills.TrampolineSkill) bool {
	return m.matchesOwn(s) || slices.ContainsFunc(m.Or, func(o Matcher) bool { return o.matchesOwn(s) })
}

// matchesOwn reports whether the skill fits the matcher's own description,
// leaving its alternatives (Or) aside.
func (m Matcher) matchesOwn(s skills.TrampolineSkill) bool {
	if !inRange(m.Rotation, s.Rotation) || !inRange(m.Twist, s.TotalTwist()) {
		return false
	}
	if m.Direction == "forward" && s.Backward || m.Direction == "backward" && !s.Backward {
		return false
	}
	if len(m.Shapes) > 0 && !slices.Contains(m.Shapes, shapeOf(s)) {
		return false
	}
	if len(m.Takeoff) > 0 && !slices.Contains(m.Takeoff, strings.ToLower(s.TakeoffPosition.String())) {
		return false
	}
	if len(m.Landing) > 0 && !slices.Contains(m.Landing, strings.ToLower(s.LandingPosition().String())) {
		return false
	}
	if m.Tariff != nil && (m.Tariff.Min != nil && s.Tariff < *m.Tariff.Min-1e-9 || m.Tariff.Max != nil && s.Tariff > *m.Tariff.Max+1e-9) {
		return false
	}
	if m.FIG != "" && compactFIG(m.FIG) != compactFIG(s.FIGNotation()) {
		return false
	}
	return true
}

// shapeOf is the skill's shape for matching: straight when its shape doesn't matter.
func shapeOf(s skills.TrampolineSkill) string {
	if !s.ShapeIsRelevant() {
		return "straight"
	}
	return strings.ToLower(s.Shape.String())
}

// compactFIG drops brackets and spaces so "(4 - o)" and "4-o" compare equal.
func compactFIG(f string) string {
	return figCompactor.Replace(f)
}

// figCompactor is compactFIG's replacer, made once: making one for each
// skill compared took most of the calculator page's time.
var figCompactor = strings.NewReplacer("(", "", ")", "", " ", "")

func inRange(r *Range, v int) bool {
	return r == nil || (r.Min == nil || v >= *r.Min) && (r.Max == nil || v <= *r.Max)
}

func within(min, max *float64, v float64) bool {
	return (min == nil || v >= *min-1e-9) && (max == nil || v <= *max+1e-9)
}

// Result is the outcome of one rule for a routine.
type Result struct {
	Rule        int    // index in Set.Rules
	Description string // the rule's label, or a generated description
	Passed      bool
	Detail      string // what was found, e.g. "found 0"
	// Short is a rule not met in a few words, for where there's no room for
	// Description and Detail ("9 elements, needs 10"), worked out from what
	// was counted, so it's true whatever the author's wording; "" where
	// only the author's or the generated words say it.
	Short    string
	Elements []int // 1-based: the matching elements (count), or the offending ones
	// Assigned is, for a separate rule, the element (1-based) meeting each
	// requirement, 0 where none can; these are the starred elements on a card.
	Assigned []int
}

// Evaluate checks every rule of the set against a validated routine and reports
// all results; it never stops at the first failure. A club's own skills to
// track (Track) aren't about a routine, so they have no result. Rules look at the routine
// as written (every element, counted or not), except difficulty, which is the
// counted total.
func Evaluate(set Set, rv skills.RoutineValidation) []Result {
	routine := make([]skills.TrampolineSkill, len(rv.Skills))
	for i, sv := range rv.Skills {
		routine[i] = sv.Skill
	}
	results := make([]Result, len(set.Rules))
	for i, rule := range set.Rules {
		res := Result{Rule: i, Description: Describe(rule)}
		switch rule.Type {
		case Count:
			for j, s := range routine {
				if rule.Match.Matches(s) {
					res.Elements = append(res.Elements, j+1)
				}
			}
			res.Passed = within(rule.Min, rule.Max, float64(len(res.Elements)))
			res.Detail = fmt.Sprintf("found %d", len(res.Elements))
		case Linked:
			// Pairs may overlap: three somersaults in a row are two linked pairs.
			var pairs []string
			longest, run := 1, 1
			for j := 1; j < len(routine); j++ {
				if rule.Match.Matches(routine[j-1]) && rule.Match.Matches(routine[j]) {
					run++
					longest = max(longest, run)
					pairs = append(pairs, fmt.Sprintf("%d–%d", j, j+1))
					if !slices.Contains(res.Elements, j) {
						res.Elements = append(res.Elements, j)
					}
					res.Elements = append(res.Elements, j+1)
				} else {
					run = 1
				}
			}
			tooLong := rule.Row > 0 && longest > rule.Row
			res.Passed = within(rule.Min, rule.Max, float64(len(pairs))) && !tooLong
			res.Detail = fmt.Sprintf("found %d %s", len(pairs), plural(len(pairs), "pair", "pairs"))
			if len(pairs) > 0 {
				res.Detail += " (" + strings.Join(pairs, ", ") + ")"
			}
			if tooLong {
				res.Detail += fmt.Sprintf(", %d in a row", longest)
			}
		case Every:
			for j, s := range routine {
				if !rule.Match.Matches(s) {
					res.Elements = append(res.Elements, j+1)
				}
			}
			res.Passed = len(res.Elements) == 0
			if !res.Passed {
				res.Detail = "not " + plural(len(res.Elements), "element", "elements") + " " + elementList(res.Elements)
			}
		case Elements:
			res.Passed = within(rule.Min, rule.Max, float64(len(routine)))
			res.Detail = fmt.Sprintf("has %d", len(routine))
			if !res.Passed {
				res.Short = fmt.Sprintf("%d %s, %s", len(routine), plural(len(routine), "element", "elements"), needs(rule.Min, rule.Max, float64(len(routine)), wholeNumber))
			}
		case Difficulty:
			all := rv.TotalTariff
			if rule.Whole {
				all = countedDifficulty(rv, true, math.Inf(1))
			}
			total := all
			if rule.Cap != nil {
				total = countedDifficulty(rv, rule.Whole, *rule.Cap)
			}
			res.Passed = within(rule.Min, rule.Max, total)
			res.Detail = fmt.Sprintf("is %.1f", total)
			if !res.Passed {
				res.Short = fmt.Sprintf("difficulty %.1f, %s", total, needs(rule.Min, rule.Max, total, tenths))
			}
			if rule.Cap != nil && total < all-1e-9 {
				res.Detail += fmt.Sprintf(" with the cap (%.1f without)", all)
			}
		case Position:
			p := rule.Position
			res.Passed = p <= len(routine) && rule.Match.Matches(routine[p-1])
			if !res.Passed {
				res.Elements = []int{p}
				if p > len(routine) {
					res.Detail = fmt.Sprintf("there is no element %d", p)
				}
			}
		case Sequence:
			for j := range max(len(routine), len(rule.Sequence)) {
				if j >= len(routine) || j >= len(rule.Sequence) || !rule.Sequence[j].Matches(routine[j]) {
					res.Elements = append(res.Elements, j+1)
				}
			}
			res.Passed = len(res.Elements) == 0
			if !res.Passed {
				// Name what was expected where the author labelled it.
				parts := make([]string, len(res.Elements))
				for k, e := range res.Elements {
					parts[k] = fmt.Sprint(e)
					if e <= len(rule.Sequence) && rule.Sequence[e-1].Label != "" {
						parts[k] += " (" + rule.Sequence[e-1].Label + ")"
					}
				}
				res.Detail = "differs at " + strings.Join(parts, ", ")
				res.Short = "set routine differs at " + plural(len(res.Elements), "element", "elements") + " " + elementList(res.Elements)
			}
		case Separate:
			res.Assigned = assign(rule.Each, rv)
			var missing []string
			var by []int
			for k, e := range res.Assigned {
				if e == 0 {
					missing = append(missing, describeRequirement(rule.Each[k]))
				} else {
					by = append(by, e)
				}
			}
			res.Passed = len(missing) == 0 || rule.Min != nil && float64(len(by)) >= *rule.Min
			switch {
			case len(missing) == 0:
				res.Detail = "by " + plural(len(by), "element", "elements") + " " + elementList(by)
			case rule.Min == nil:
				res.Detail = "missing: " + strings.Join(missing, "; ")
			case len(by) == 0:
				res.Detail = "found none"
			default:
				res.Detail = fmt.Sprintf("%d of the %d, by %s %s; not: %s", len(by), len(rule.Each), plural(len(by), "element", "elements"), elementList(by), strings.Join(missing, "; "))
			}
		case Includes:
			for _, option := range rule.Options {
				if at := find(option, routine); at > 0 {
					for k := range option {
						res.Elements = append(res.Elements, at+k)
					}
					break
				}
			}
			res.Passed = len(res.Elements) > 0
			if res.Passed {
				res.Detail = "by " + plural(len(res.Elements), "element", "elements") + " " + elementList(res.Elements)
			} else {
				res.Detail = "not found"
			}
		case Different:
			var repeats []string
			for j := range routine {
				for k := range j {
					if routine[j].Equal(&routine[k]) {
						res.Elements = append(res.Elements, j+1)
						repeats = append(repeats, fmt.Sprintf("element %d repeats element %d", j+1, k+1))
						break
					}
				}
			}
			res.Passed = len(res.Elements) == 0
			if !res.Passed {
				res.Detail = strings.Join(repeats, ", ")
				res.Short = plural(len(res.Elements), "element", "elements") + " " + elementList(res.Elements) + " " + plural(len(res.Elements), "repeats", "repeat")
			}
		}
		results[i] = res
	}
	// A rule that doesn't say which skill (a new Must include) isn't met
	// until it does, rather than met by anything.
	for i, res := range results {
		if rule := set.Rules[res.Rule]; needsMatch(rule.Type) && rule.Match != nil && rule.Match.Open() {
			results[i].Passed, results[i].Detail, results[i].Elements = false, "Choose which skill first", nil
		}
	}
	return slices.DeleteFunc(results, func(res Result) bool { return set.Rules[res.Rule].Type == Track })
}

// needsMatch says whether a rule type is about elements fitting a description
// that has to say something (a position's "any element" says there is one).
func needsMatch(t string) bool { return t == Count || t == Linked || t == Every }

// Open says whether a matcher fits any skill: nothing said about it but
// perhaps its wording, and no other skills.
func (m Matcher) Open() bool {
	return m.Rotation == nil && m.Direction == "" && m.Twist == nil && len(m.Shapes) == 0 && len(m.Takeoff) == 0 &&
		len(m.Landing) == 0 && m.Tariff == nil && m.FIG == "" && len(m.Or) == 0
}

// Vague lists the places a set doesn't say which skill, where it should: a
// rule, another skill that counts, a link's element, one of a separate
// rule's requirements. Each fits any skill, so it's met by anything (or, a
// ban, by nothing). The editor lists them with the problems to fix.
func Vague(s Set) []string {
	var out []string
	for i, r := range s.Rules {
		n := i + 1
		if needsMatch(r.Type) && r.Match != nil {
			if r.Match.Open() {
				out = append(out, fmt.Sprintf("rule %d doesn't say which skill", n))
			}
			for j, o := range r.Match.Or {
				if o.Open() {
					out = append(out, fmt.Sprintf("rule %d: other skill %d doesn't say which skill", n, j+1))
				}
			}
		}
		for o, option := range r.Options {
			for e, m := range option {
				if m.Open() {
					out = append(out, fmt.Sprintf("rule %d: option %d, element %d doesn't say which skill", n, o+1, e+1))
				}
			}
		}
		for e, m := range r.Each {
			if m.Open() {
				out = append(out, fmt.Sprintf("rule %d: requirement %d doesn't say which skill", n, e+1))
			}
		}
	}
	return out
}

// RequiredElements is the set of elements (1-based) that satisfy a requirement:
// those meeting a separate rule's requirements, those making up an includes
// rule's option, and those matching a rule requiring at least one such
// element, while it's met (six somersaults for "1 or 2 somersault skills"
// aren't ticked). The tariff sheet ticks them. Where a separate rule says what
// every element of the routine is, ticking them all would say nothing: the
// ones that score are ticked, if only some do.
func RequiredElements(set Set, results []Result, rv skills.RoutineValidation) map[int]bool {
	required := map[int]bool{}
	if rv.ScoredElements > 0 && slices.ContainsFunc(set.Rules, func(r Rule) bool { return r.Type == Separate && len(r.Each) >= skills.RoutineLength }) {
		for i, sv := range rv.Skills {
			if sv.Counted {
				required[i+1] = true
			}
		}
		return required
	}
	for _, res := range results {
		rule := set.Rules[res.Rule]
		if rule.Type == Count && rule.Min != nil && *rule.Min >= 1 && res.Passed {
			for _, e := range res.Elements {
				required[e] = true
			}
		}
		for _, e := range res.Assigned {
			if e > 0 {
				required[e] = true
			}
		}
		if rule.Type == Includes {
			for _, e := range res.Elements {
				required[e] = true
			}
		}
	}
	return required
}

// countedDifficulty is the counted difficulty with each element counting at
// most limit; whole adds those that would count but aren't among the elements
// that score.
func countedDifficulty(rv skills.RoutineValidation, whole bool, limit float64) float64 {
	total := 0.0
	for _, sv := range rv.Skills {
		if sv.Counted || whole && sv.Unscored {
			total += min(sv.Skill.Tariff, limit)
		}
	}
	return math.Round(total*10) / 10
}

// find is where (1-based) the elements of an option first appear one after
// another in the routine, or 0.
func find(option []Matcher, routine []skills.TrampolineSkill) int {
	for start := 0; start+len(option) <= len(routine); start++ {
		if matchesAt(option, routine, start) {
			return start + 1
		}
	}
	return 0
}

func matchesAt(option []Matcher, routine []skills.TrampolineSkill, start int) bool {
	for k, m := range option {
		if !m.Matches(routine[start+k]) {
			return false
		}
	}
	return true
}

// assign finds a different element for each requirement, as many as possible
// (a maximum bipartite matching, so an element that could meet two
// requirements is used where it's needed most). It returns, per requirement,
// the element (1-based) meeting it, or 0. Where only some elements score, one
// saying its element Scores is met only by those.
func assign(reqs []Matcher, rv skills.RoutineValidation) []int {
	return match(len(reqs), len(rv.Skills), func(req, e int) bool {
		return reqs[req].Matches(rv.Skills[e].Skill) && (!reqs[req].Scores || rv.ScoredElements == 0 || rv.Skills[e].Counted)
	})
}

// match is assign, with fits saying whether an element meets a requirement.
func match(reqs, elements int, fits func(req, e int) bool) []int {
	owner := make([]int, elements) // requirement index + 1 using each element, 0 if free
	var try func(req int, seen []bool) bool
	try = func(req int, seen []bool) bool {
		for e := range elements {
			if seen[e] || !fits(req, e) {
				continue
			}
			seen[e] = true
			if owner[e] == 0 || try(owner[e]-1, seen) {
				owner[e] = req + 1
				return true
			}
		}
		return false
	}
	for req := range reqs {
		try(req, make([]bool, elements))
	}
	assigned := make([]int, reqs)
	for e, o := range owner {
		if o > 0 {
			assigned[o-1] = e + 1
		}
	}
	return assigned
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func elementList(elements []int) string {
	parts := make([]string, len(elements))
	for i, e := range elements {
		parts[i] = fmt.Sprint(e)
	}
	return strings.Join(parts, ", ")
}

// SetRoutine is the routine a set's set-routine (sequence) rule describes, built
// as real skills, so a coach can load a compulsory routine instead of entering
// it. It reports false if the set has no set routine, or an element can't be
// built.
func SetRoutine(set Set) ([]skills.TrampolineSkill, bool) {
	for _, rule := range set.Rules {
		if rule.Type != Sequence {
			continue
		}
		routine := make([]skills.TrampolineSkill, len(rule.Sequence))
		for i, m := range rule.Sequence {
			s, ok := m.Example()
			if !ok {
				return nil, false
			}
			routine[i] = s
		}
		return routine, true
	}
	return nil, false
}

var shapesByName = map[string]skills.Shape{"straight": skills.Straight, "tuck": skills.Tuck, "pike": skills.Pike, "straddle": skills.Straddle}

// Example is the simplest skill the matcher matches: the least rotation and
// twist it allows, in its first shape and positions, in whichever direction
// and landing make it a real skill. It reports false if no skill matches.
func (m Matcher) Example() (skills.TrampolineSkill, bool) {
	bounds := func(r *Range, lo, hi int) (int, int) {
		if r != nil && r.Min != nil {
			lo = *r.Min
		}
		if r != nil && r.Max != nil {
			hi = min(hi, *r.Max)
		}
		return lo, hi
	}
	rotLo, rotHi := bounds(m.Rotation, 0, skills.MaxRotation)
	twLo, twHi := bounds(m.Twist, 0, 8)
	shapes := []skills.Shape{skills.Straight, skills.Tuck, skills.Pike, skills.Straddle}
	if len(m.Shapes) > 0 {
		shapes = shapes[:0]
		for _, name := range m.Shapes {
			shapes = append(shapes, shapesByName[name])
		}
	}
	takeoff := skills.Feet
	if len(m.Takeoff) > 0 {
		takeoff = positionsByName[m.Takeoff[0]]
	}
	for rot := rotLo; rot <= rotHi; rot++ {
		for tw := twLo; tw <= twHi; tw++ {
			for _, shape := range shapes {
				for _, backward := range []bool{false, true} {
					for _, seat := range []bool{false, true} {
						s := skills.TrampolineSkill{Rotation: rot, TakeoffPosition: takeoff, Shape: shape, Backward: backward, SeatLanding: seat}
						// The twist goes in the last phase (singles have only one),
						// unless exact FIG notation says how it's spread.
						s.TwistDistribution = make([]int, skills.CalculatePhases(rot))
						if phases, ok := figTwists(m.FIG); ok && len(phases) == len(s.TwistDistribution) {
							copy(s.TwistDistribution, phases)
						} else {
							s.TwistDistribution[len(s.TwistDistribution)-1] = tw
						}
						if s.LandingPosition() == skills.Invalid || !m.Matches(s) {
							continue
						}
						s.Name = skills.FindCommonSkillName(s)
						s.SetTariff()
						return s, true
					}
				}
			}
		}
	}
	return skills.TrampolineSkill{}, false
}

var positionsByName = map[string]skills.BodyPosition{"feet": skills.Feet, "front": skills.Front, "back": skills.Back, "seat": skills.Seat}

// figTwists reads the twist in each phase from FIG notation, e.g. "(8 2 - /)"
// is [2 0]. It reports false for notation without twists to read.
func figTwists(fig string) ([]int, bool) {
	fields := strings.Fields(strings.NewReplacer("(", " ", ")", " ").Replace(fig))
	if len(fields) < 2 {
		return nil, false
	}
	var out []int
	for _, f := range fields[1:] {
		switch {
		case f == "-":
			out = append(out, 0)
		case strings.ContainsAny(f, "o</v"):
			// the shape, last
		default:
			n, err := strconv.Atoi(f)
			if err != nil {
				return nil, false
			}
			out = append(out, n)
		}
	}
	return out, len(out) > 0
}

// MatcherFor is a matcher for exactly one skill, as a set routine element:
// its rotation, twist (by phase, through its FIG notation), direction, shape
// where it matters, and take-off and landing. It's labelled with the skill's
// name (the coach's label if it has one).
func MatcherFor(s skills.TrampolineSkill) Matcher {
	s.NormalizePhases()
	rotation, twist := s.Rotation, s.TotalTwist()
	m := Matcher{
		Label:    s.Name,
		Rotation: &Range{Min: &rotation, Max: &rotation},
		Twist:    &Range{Min: &twist, Max: &twist},
		Takeoff:  []string{strings.ToLower(s.TakeoffPosition.String())},
		Landing:  []string{strings.ToLower(s.LandingPosition().String())},
		FIG:      s.FIGNotation(),
	}
	if s.CustomName != "" {
		m.Label = s.CustomName
	}
	if m.Label == "" {
		m.Label = skills.FindCommonSkillName(s)
	}
	if s.Rotation > 0 {
		m.Direction = "forward"
		if s.Backward {
			m.Direction = "backward"
		}
	}
	if s.IsBasicJump() || s.ShapeIsRelevant() {
		m.Shapes = []string{shapeOf(s)}
	}
	return m
}

// SetRoutineFrom is a set routine of exactly these skills: requirements with a
// sequence rule of one matcher per skill (MatcherFor), scored like a set
// routine (no difficulty, repeats allowed).
func SetRoutineFrom(name string, routine []skills.TrampolineSkill) Set {
	sequence := make([]Matcher, len(routine))
	for i, s := range routine {
		sequence[i] = MatcherFor(s)
	}
	return Set{
		Format:         Format,
		Name:           name,
		Rules:          []Rule{{Type: Sequence, Sequence: sequence}},
		NoDifficulty:   true,
		RepeatsAllowed: true,
	}
}

// needs says what a count or total outside its bounds wants: "needs 10",
// "needs at least 1.0", "at most 3.0 allowed".
func needs(min, max *float64, got float64, format func(float64) string) string {
	switch {
	case min != nil && max != nil && *min == *max:
		return "needs " + format(*min)
	case min != nil && got < *min:
		return "needs at least " + format(*min)
	case max != nil:
		return "at most " + format(*max) + " allowed"
	}
	return "needs at least " + format(*min)
}
