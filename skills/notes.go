package skills

import (
	"fmt"
	"strings"
)

// ElementNotes are what the validation flags on element i (from 0) as
// plain sentences, for gymnasts and comp secs to read: "10th Must Land
// Feet" is "Element 10 must land on feet." msg is the element's message in
// RoutineValidation.Messages, its labels joined by " / " as the calculator
// shows them; "" has no notes.
func ElementNotes(i int, msg string) []string {
	if msg == "" {
		return nil
	}
	var out []string
	for _, label := range strings.Split(msg, " / ") {
		out = append(out, fmt.Sprintf("Element %d %s.", i+1, elementNote(i, label)))
	}
	return out
}

// ElementNote is element i's notes as one line for the element's own row,
// where its number shows already: "Must land on feet."
func ElementNote(i int, msg string) string {
	var out []string
	for _, label := range strings.Split(msg, " / ") {
		if label != "" {
			note := elementNote(i, label)
			out = append(out, strings.ToUpper(note[:1])+note[1:]+".")
		}
	}
	return strings.Join(out, " ")
}

// elementNote is a validation label as the rest of a sentence about the
// element.
func elementNote(i int, label string) string {
	if from, ok := strings.CutPrefix(label, "Bad Transition: "); ok {
		landed, takeoff, _ := strings.Cut(from, " -> ")
		return fmt.Sprintf("takes off from %s, but element %d lands on %s", positionWord(takeoff), i, positionWord(landed))
	}
	switch label {
	case "Duplicate (Counts Once)":
		return "is repeated later, so its difficulty counts once"
	case "Duplicate", AllowedRepeat:
		return "repeats an earlier element, so its difficulty doesn't count again"
	case "Can't Repeat: Scored In 1st Exercise":
		return "scored difficulty in the first exercise, so it doesn't count again"
	case "Must Start From Feet":
		return "must take off from feet"
	case "Straight Jump Interrupts Routine":
		return "is a straight jump, which ends the routine there"
	case "Straight Jump":
		return "is a straight jump"
	case "Invalid Landing Interrupts Routine":
		return "lands in a position that isn't allowed, which ends the routine there"
	case "Invalid Landing":
		return "lands in a position that isn't allowed"
	case "After Interruption (No Tariff)":
		return "comes after the routine ended, so its difficulty doesn't count"
	case "10th Must Land Feet":
		return "must land on feet"
	case "Skill >10 (No Tariff)":
		return "is past the tenth, so its difficulty doesn't count"
	}
	return strings.ToLower(label)
}

// OnlyNote says a validation label tells something worth knowing that isn't
// a problem: the first of a repeated element, which counts, and a repeat
// where they're allowed.
func OnlyNote(label string) bool {
	return label == "Duplicate (Counts Once)" || label == AllowedRepeat
}

// OnlyNotes says it of a whole message, its labels joined by " / ".
func OnlyNotes(message string) bool {
	for _, label := range strings.Split(message, " / ") {
		if !OnlyNote(label) {
			return false
		}
	}
	return true
}

// positionWord is a body position's name, as a sentence says it.
func positionWord(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// Note is one of a routine's notes: its sentence, and it in a few words for
// where there's no room for that (a table's column). Alone is those words as
// a sentence, for a note with no others beside it ("" for Short).
type Note struct {
	Long, Short, Alone string
}

// elementShort is a validation label's note in a few words, and as they read
// on their own.
func elementShort(i int, label string) (short, alone string) {
	n := i + 1
	if strings.HasPrefix(label, "Bad Transition: ") {
		return fmt.Sprintf("element %d doesn't follow %d", n, i), ""
	}
	switch label {
	case "Duplicate":
		return fmt.Sprintf("element %d repeats", n), fmt.Sprintf("element %d repeats an earlier one", n)
	case "Can't Repeat: Scored In 1st Exercise":
		return fmt.Sprintf("element %d scored in the first", n), fmt.Sprintf("element %d already scored in the first exercise", n)
	case "Must Start From Feet":
		return fmt.Sprintf("element %d must take off from feet", n), ""
	case "Straight Jump Interrupts Routine":
		return fmt.Sprintf("straight jump at element %d", n), ""
	case "Straight Jump":
		return fmt.Sprintf("element %d is a straight jump", n), ""
	case "Invalid Landing Interrupts Routine", "Invalid Landing":
		return fmt.Sprintf("element %d lands wrongly", n), ""
	case "10th Must Land Feet":
		return fmt.Sprintf("element %d must land on feet", n), ""
	case "Skill >10 (No Tariff)":
		return fmt.Sprintf("element %d is past the tenth", n), ""
	}
	return "", ""
}

// RoutineNotes are the notes on a whole routine (messages: each element's,
// as RoutineValidation.Messages has them), for a list of its problems: each
// element's as ElementNotes has them, except that what follows from one
// cause isn't said over and over. Once the routine has ended early (a
// straight jump, a landing that isn't allowed), the elements after it are
// one sentence ("Elements 3 to 11 come after the routine ended…") and
// nothing else is said about them: not that they repeat an element, are
// past the tenth or must land on feet, nor that an earlier element counts
// once for being repeated only after the end. The elements past the tenth
// are one sentence too.
func RoutineNotes(messages []string) []string {
	var out []string
	for _, n := range RoutineNoteList(messages) {
		out = append(out, n.Long)
	}
	return out
}

// RoutineNoteList are RoutineNotes, each also in a few words.
func RoutineNoteList(messages []string) []Note {
	labels := make([][]string, len(messages))
	ended := len(messages) // the first element after the end, if the routine ended early
	for i, msg := range messages {
		if msg != "" {
			labels[i] = strings.Split(msg, " / ")
		}
		for _, label := range labels[i] {
			if (label == "Straight Jump Interrupts Routine" || label == "Invalid Landing Interrupts Routine") && i+1 < ended {
				ended = i + 1
			}
		}
	}
	var past []int
	var out []Note
	for i := range min(ended, len(labels)) {
		var kept []string
		for _, label := range labels[i] {
			switch {
			case label == "Skill >10 (No Tariff)":
				past = append(past, i)
			case OnlyNote(label):
				// The first of a repeat counts: not a problem. The later one
				// says it repeats (or, repeated only after the end, nothing
				// does), unless repeats are allowed.
			default:
				kept = append(kept, label)
			}
		}
		if len(kept) > 0 {
			for k, long := range ElementNotes(i, strings.Join(kept, " / ")) {
				short, alone := elementShort(i, kept[k])
				out = append(out, Note{long, short, alone})
			}
		}
	}
	if ended < len(messages) {
		var after []int
		for i := ended; i < len(messages); i++ {
			after = append(after, i)
		}
		n := Note{Long: groupedNote(after, "After Interruption (No Tariff)", "come after the routine ended, so their difficulty doesn't count")}
		if len(after) == 1 {
			n.Short = fmt.Sprintf("element %d comes after the end", after[0]+1)
		} else {
			n.Short = "elements " + elementsPhrase(after) + " after the end"
		}
		out = append(out, n)
	}
	if len(past) > 0 {
		n := Note{Long: groupedNote(past, "Skill >10 (No Tariff)", "are past the tenth, so their difficulty doesn't count")}
		if len(past) == 1 {
			n.Short, n.Alone = elementShort(past[0], "Skill >10 (No Tariff)")
		} else {
			n.Short = "elements " + elementsPhrase(past) + " are past the tenth"
		}
		out = append(out, n)
	}
	return out
}

// groupedNote is one sentence about several elements (from 0) flagged the
// same: label's note for one, or plural for more ("Elements 3 to 11 …").
func groupedNote(elements []int, label, plural string) string {
	if len(elements) == 1 {
		return fmt.Sprintf("Element %d %s.", elements[0]+1, elementNote(elements[0], label))
	}
	return "Elements " + elementsPhrase(elements) + " " + plural + "."
}

// elementsPhrase names elements (from 0, in order) as a sentence does: runs
// as "3 to 11", the rest listed, "3, 5 and 7".
func elementsPhrase(elements []int) string {
	var parts []string
	for i := 0; i < len(elements); {
		j := i
		for j+1 < len(elements) && elements[j+1] == elements[j]+1 {
			j++
		}
		switch {
		case j-i >= 2:
			parts = append(parts, fmt.Sprintf("%d to %d", elements[i]+1, elements[j]+1))
		case j > i:
			parts = append(parts, fmt.Sprint(elements[i]+1), fmt.Sprint(elements[j]+1))
		default:
			parts = append(parts, fmt.Sprint(elements[i]+1))
		}
		i = j + 1
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}
