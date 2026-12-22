package competitions

import (
	"cmp"
	"fmt"
	"unicode"
	"unicode/utf8"
)

// Entered is an entry as its problems are worked out: its card and its
// people by person key (the gymnast's, then a synchro partner's).
type Entered struct {
	Entry  Entry
	People []string
}

// Problem is one thing wrong with an entry: in full, and in a few words for
// where there's no room for that (the organiser's table). Short is "" where
// there are none, and Alone is Short as it reads with no other beside it (""
// for the same).
type Problem struct {
	Long, Short, Alone string
}

// long are the problems in full.
func long(problems []Problem) []string {
	var out []string
	for _, p := range problems {
		out = append(out, p.Long)
	}
	return out
}

// Summary is an entry's problems in a few words: the one there is, or two
// that both have short words ("9 elements, needs 10 · element 9 repeats"),
// else the first; more is how many aren't said. "" for no problems.
func Summary(problems []Problem) (words string, more int) {
	switch {
	case len(problems) == 0:
		return "", 0
	case len(problems) == 1:
		p := problems[0]
		words = cmp.Or(p.Alone, p.Short, p.Long)
	case len(problems) == 2 && problems[0].Short != "" && problems[1].Short != "" && problems[0].Short != problems[1].Short:
		words = problems[0].Short + " · " + problems[1].Short
	default:
		words, more = cmp.Or(problems[0].Short, problems[0].Long), len(problems)-1
	}
	r, n := utf8.DecodeRuneInString(words)
	return string(unicode.ToUpper(r)) + words[n:], more
}

// EntryProblems are what's wrong with an entry, worked out the same for every
// page that shows them (the organiser's, the club's and the coach's): a
// synchro pair's level against their individual trampoline levels among all
// (the competition's entries that count), then why its card can't be checked
// or the card's problems. A coach's sign-off still to come isn't one: it's
// waiting, not wrong, and each page says so by itself.
func (c Competition) EntryProblems(e Entered, all []Entered) []string {
	return long(c.EntryProblemList(e, all))
}

// EntryProblemList is EntryProblems, each also in a few words.
func (c Competition) EntryProblemList(e Entered, all []Entered) []Problem {
	var out []Problem
	if problem := c.pairLevel(e, all); problem.Long != "" {
		out = append(out, problem)
	}
	card, err := c.Check(e.Entry)
	if err != nil {
		return append(out, Problem{Long: err.Error(), Short: "level not offered"})
	}
	return append(out, card.ProblemList()...)
}

// PairLevel checks a synchro pair's level against their individual
// trampoline levels among all, by person key: the same level, or the easier
// of two a level apart; further apart, they usually can't pair. It's "" for
// anything else, or nothing to say.
func (c Competition) PairLevel(e Entered, all []Entered) string {
	return c.pairLevel(e, all).Long
}

// pairLevel is PairLevel, also in a few words.
func (c Competition) pairLevel(e Entered, all []Entered) Problem {
	if e.Entry.Discipline != Synchro || len(e.People) < 2 || e.Entry.Partner == nil {
		return Problem{}
	}
	var a, b string
	for _, o := range all {
		if o.Entry.Discipline != Trampoline || len(o.People) == 0 {
			continue
		}
		// The last entry of each person's counts, as before.
		switch o.People[0] {
		case e.People[0]:
			a = o.Entry.Level
		case e.People[1]:
			b = o.Entry.Level
		}
	}
	if a == "" || b == "" {
		return Problem{}
	}
	pair := fmt.Sprintf("%s (%s) and %s (%s)", e.Entry.Gymnast, a, e.Entry.Partner.Name, b)
	switch want, ok := c.SynchroLevel(a, b); {
	case !ok:
		return Problem{Long: pair + " compete more than a level apart individually, so usually can't pair in synchro", Short: "partners' levels too far apart"}
	case want != e.Entry.DoesLevel():
		return Problem{Long: fmt.Sprintf("%s compete individually, so as a pair they do %s in synchro, not %s", pair, want, e.Entry.DoesLevel()), Short: "pair should do " + want}
	}
	return Problem{}
}
