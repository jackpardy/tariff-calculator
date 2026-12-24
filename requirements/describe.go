package requirements

import (
	"fmt"
	"strconv"
	"strings"
)

// Describe is the rule in plain English: its label if the author gave one,
// otherwise generated from the rule, e.g. "At least 1 element: backward, at
// least 1 somersault".
func Describe(r Rule) string {
	if strings.TrimSpace(r.Label) != "" {
		return r.Label
	}
	switch r.Type {
	case Track:
		return "One of the club's own skills"
	case Count:
		// A skill to include, named or picked, is just its name: "Barani",
		// "A back somersault", not "At least 1 element: Barani".
		if r.Min != nil && *r.Min == 1 && r.Max == nil && named(*r.Match) {
			return Capitalise(DescribeMatcher(*r.Match))
		}
		return countPhrase(r.Min, r.Max) + ": " + DescribeMatcher(*r.Match)
	case Linked:
		row := fmt.Sprintf("at most %d in a row", r.Row)
		switch {
		case r.Row > 0 && r.Min == nil && r.Max == nil:
			return Capitalise(row) + ": " + DescribeMatcher(*r.Match)
		case r.Row > 0:
			return linkedPhrase(r.Min, r.Max) + ", " + row + ": " + DescribeMatcher(*r.Match)
		}
		return linkedPhrase(r.Min, r.Max) + ", one straight after another: " + DescribeMatcher(*r.Match)
	case Every:
		return "Every element: " + DescribeMatcher(*r.Match)
	case Elements:
		return capitalise(bounds(r.Min, r.Max, wholeNumber, "elements"))
	case Difficulty:
		of := "Difficulty "
		if r.Whole {
			of = "Difficulty of the whole routine "
		}
		switch {
		case r.Cap == nil:
			return of + bounds(r.Min, r.Max, tenths, "")
		case r.Min == nil && r.Max == nil:
			return "Each element's difficulty counts at most " + tenths(*r.Cap)
		}
		return of + bounds(r.Min, r.Max, tenths, "") + ", each element counting at most " + tenths(*r.Cap)
	case Position:
		return fmt.Sprintf("Element %d: %s", r.Position, DescribeMatcher(*r.Match))
	case Sequence:
		labels := make([]string, len(r.Sequence))
		for i, m := range r.Sequence {
			if labels[i] = strings.TrimSpace(m.Label); labels[i] == "" {
				return fmt.Sprintf("Set routine of %d elements", len(r.Sequence))
			}
		}
		return "Set routine: " + strings.Join(labels, ", ")
	case Separate:
		parts := make([]string, len(r.Each))
		for i, m := range r.Each {
			parts[i] = describeRequirement(m)
		}
		if r.Min != nil && *r.Min < float64(len(r.Each)) {
			return fmt.Sprintf("At least %s of these, each by a different element: %s", wholeNumber(*r.Min), strings.Join(parts, "; "))
		}
		return "Each by a different element: " + strings.Join(parts, "; ")
	case Different:
		return "No element repeated"
	case Includes:
		options := make([]string, len(r.Options))
		for i, option := range r.Options {
			steps := make([]string, len(option))
			for j, m := range option {
				steps[j] = DescribeMatcher(m)
			}
			options[i] = strings.Join(steps, ", then ")
		}
		if len(options) == 1 {
			return "Includes " + options[0]
		}
		return "Includes one of: " + strings.Join(options, "; or ")
	}
	return r.Type
}

// DescribeMatcher is the matcher's label if it has one; the kind of skill
// or the skill it picks, if it's one the editor offers ("a barani (front
// with a half twist)", "Rudi"); otherwise its conditions, e.g. "backward, in
// tuck or pike".
func DescribeMatcher(m Matcher) string {
	if strings.TrimSpace(m.Label) != "" {
		return m.Label
	}
	// "a front somersault, no twist, or a barani": each alternative in turn.
	if len(m.Or) > 0 {
		parts := []string{describeOne(Matcher{Label: m.Label, Rotation: m.Rotation, Direction: m.Direction, Twist: m.Twist, Shapes: m.Shapes, Takeoff: m.Takeoff, Landing: m.Landing, Tariff: m.Tariff, FIG: m.FIG})}
		for _, o := range m.Or {
			parts = append(parts, describeOne(o))
		}
		return strings.Join(parts, ", or ")
	}
	return describeOne(m)
}

// describeRequirement is one of a separate rule's requirements in words, and
// that its element is one that scores where it says so.
func describeRequirement(m Matcher) string {
	if m.Scores && strings.TrimSpace(m.Label) == "" {
		return DescribeMatcher(m) + ", one that scores"
	}
	return DescribeMatcher(m)
}

// describeOne is one matcher in words, leaving its alternatives aside.
func describeOne(m Matcher) string {
	if strings.TrimSpace(m.Label) != "" {
		return m.Label
	}
	if id := PickOf(m); id != "" {
		p, _ := PickByID(id)
		if p.Group == KindsGroup {
			return strings.ToLower(p.Label[:1]) + p.Label[1:]
		}
		return p.Label
	}
	var parts []string
	if m.FIG != "" {
		parts = append(parts, "FIG "+m.FIG)
	}
	if m.Direction != "" {
		parts = append(parts, m.Direction)
	}
	if m.Rotation != nil {
		parts = append(parts, rangePhrase(m.Rotation, somersaults, "somersault", 4))
	}
	if m.Twist != nil {
		if m.Twist.Max != nil && *m.Twist.Max == 0 && m.Twist.Min == nil {
			parts = append(parts, "no twist")
		} else {
			parts = append(parts, rangePhrase(m.Twist, twists, "twist", 2))
		}
	}
	if len(m.Shapes) > 0 {
		parts = append(parts, "in "+orList(m.Shapes))
	}
	if len(m.Takeoff) > 0 {
		parts = append(parts, "from "+orList(m.Takeoff))
	}
	if len(m.Landing) > 0 {
		parts = append(parts, "landing on "+orList(m.Landing))
	}
	if m.Tariff != nil {
		parts = append(parts, "tariff "+bounds(m.Tariff.Min, m.Tariff.Max, tenths, ""))
	}
	if len(parts) == 0 {
		return "any element"
	}
	return strings.Join(parts, ", ")
}

func countPhrase(min, max *float64) string {
	switch {
	case max != nil && *max == 0:
		return "No elements"
	case min != nil && max != nil && *min == *max:
		return fmt.Sprintf("Exactly %s", elementsWord(*min))
	case min != nil && max != nil:
		return fmt.Sprintf("%s to %s", wholeNumber(*min), elementsWord(*max))
	case min != nil:
		return "At least " + elementsWord(*min)
	default:
		return "At most " + elementsWord(*max)
	}
}

// linkedPhrase is how many linked pairs a linked rule allows, e.g. "At most 1
// linked pair".
func linkedPhrase(min, max *float64) string {
	pairs := func(n float64) string { return wholeNumber(n) + " " + plural(int(n), "linked pair", "linked pairs") }
	switch {
	case max != nil && *max == 0:
		return "No linked pairs"
	case min != nil && max != nil && *min == *max:
		return "Exactly " + pairs(*min)
	case min != nil && max != nil:
		return wholeNumber(*min) + " to " + pairs(*max)
	case min != nil:
		return "At least " + pairs(*min)
	default:
		return "At most " + pairs(*max)
	}
}

func elementsWord(n float64) string {
	return wholeNumber(n) + " " + plural(int(n), "element", "elements")
}

// bounds phrases a min/max pair, e.g. "at least 3.0", "2 to 4 elements".
func bounds(min, max *float64, format func(float64) string, unit string) string {
	suffix := ""
	if unit != "" {
		suffix = " " + unit
	}
	switch {
	case min != nil && max != nil && *min == *max:
		return "exactly " + format(*min) + suffix
	case min != nil && max != nil:
		return format(*min) + " to " + format(*max) + suffix
	case min != nil:
		return "at least " + format(*min) + suffix
	case max != nil:
		return "at most " + format(*max) + suffix
	}
	return "any"
}

// rangePhrase phrases a whole-number range read through format (e.g. quarters
// as somersaults), e.g. "at least 1¼ somersaults". one is the value that reads
// as one unit (4 quarters, 2 half twists); anything more, or 0, is plural.
func rangePhrase(r *Range, format func(int) string, unit string, one int) string {
	word := func(v int) string {
		if v == 0 || v > one {
			return format(v) + " " + unit + "s"
		}
		return format(v) + " " + unit
	}
	switch {
	case r.Min != nil && r.Max != nil && *r.Min == *r.Max:
		return word(*r.Min)
	case r.Min != nil && r.Max != nil:
		return format(*r.Min) + " to " + word(*r.Max)
	case r.Min != nil:
		return "at least " + word(*r.Min)
	case r.Max != nil:
		return "at most " + word(*r.Max)
	}
	return "any " + unit
}

// somersaults reads quarter somersaults, e.g. 5 -> "1¼".
func somersaults(q int) string { return quarters(q) }

// twists reads half twists, e.g. 3 -> "1½".
func twists(h int) string { return quarters(h * 2) }

func quarters(n int) string {
	if n == 0 {
		return "0"
	}
	whole, frac := n/4, []string{"", "¼", "½", "¾"}[n%4]
	if whole == 0 {
		return frac
	}
	return strconv.Itoa(whole) + frac
}

func wholeNumber(v float64) string { return strconv.Itoa(int(v)) }
func tenths(v float64) string      { return strconv.FormatFloat(v, 'f', 1, 64) }

func orList(items []string) string {
	if len(items) <= 1 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " or " + items[len(items)-1]
}

func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// Capitalise is a description with its first letter in capitals, to start
// a line ("any single somersault" heading a level's line).
func Capitalise(s string) string { return capitalise(s) }

// named says whether a matcher has a name to go by: its wording, or a skill
// or kind of skill picked, and so each of its other skills.
func named(m Matcher) bool {
	one := func(m Matcher) bool {
		return strings.TrimSpace(m.Label) != "" || PickOf(Matcher{Label: m.Label, Rotation: m.Rotation, Direction: m.Direction, Twist: m.Twist, Shapes: m.Shapes, Takeoff: m.Takeoff, Landing: m.Landing, Tariff: m.Tariff, FIG: m.FIG}) != ""
	}
	if !one(m) {
		return false
	}
	for _, o := range m.Or {
		if !one(o) {
			return false
		}
	}
	return true
}
