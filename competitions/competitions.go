// Package competitions is competition card collection's domain (ADR 0004): a
// competition and the levels it offers, a gymnast's entry, and the checking of
// an entry exactly as the routine builder checks it. It knows nothing about
// HTTP, SQL or templates.
package competitions

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"tariffCalculator/requirements"
	"tariffCalculator/skills"
)

const (
	// MaxName is the longest name, of a competition, club or gymnast, in characters.
	MaxName = 80
	// MaxSkills is the most skills an exercise can hold. A routine has ten
	// elements; the builder lets a coach go over, and the check flags it.
	MaxSkills = 20
	// RetentionDays is how long a competition and its entries are kept after
	// the competition date, and a club after it was last used (ADR 0004
	// Decision 6).
	RetentionDays = 120
	// DateLayout is how a competition's date is written.
	DateLayout = "2006-01-02"
)

// Competition is what an organiser sets up: when it is, when entries close,
// whether individuals can enter, and the levels gymnasts enter.
type Competition struct {
	Name     string
	Date     string    // the competition's (first) day, as DateLayout
	Deadline time.Time // entries can be sent and changed until then
	// LiveAt is when entries open (roadmap 2026-10-07): zero while the
	// competition is private, being set up or paused.
	LiveAt time.Time
	// ChangesUntil and SignoffsUntil are when changes to entries already
	// made, and coaches' sign-offs, close: zero, or no later than the
	// deadline, for with it (roadmap 2026-10-08).
	ChangesUntil, SignoffsUntil time.Time
	Individuals                 bool // individuals can enter directly, not only through a club
	Levels                      []Level
	Video                       Video // whether gymnasts send video proof
	Signoff                     bool  // entries need a coach's sign-off (ADR 0004 Decision 11)
	// ApproveCoaches has only coaches the organiser approves sign off, and
	// CoachLevels is the lowest qualification level accepted, by discipline
	// (missing: DefaultCoachLevel) (ADR 0007 Decision 2).
	ApproveCoaches bool
	CoachLevels    map[string]int
	Split          Split // which events split men and women, by event name
	// The other disciplines' events (ADR 0005 Decision 1): synchro at levels
	// checked like trampoline's, and tumbling and DMT at levels the organiser
	// names, entered and timetabled but not checked.
	Synchro  []Level
	Tumbling []string
	DMT      []string
	// Officials are the panels each discipline needs and who may judge what
	// (ADR 0005 Decisions 5 and 13).
	Officials OfficialSettings
	// Fees are what it charges, if anything (roadmap 2026-10-08).
	Fees Fees
	// Limits are how many entries each event takes, by event name (missing
	// or 0: no limit); later entries wait (roadmap 2026-10-08).
	Limits map[string]int
	// Late are the changes that can be asked for after the deadline, with
	// their fees (roadmap 2026-10-08).
	Late LateChanges
}

// Level is a level a competition offers. A built-in is kept by reference; a
// coach's own level is copied in, with the requirements its options name,
// because references to a browser's saved items can't be resolved on the
// server (ADR 0004 Decision 5).
type Level struct {
	Ref    string                      `json:"ref,omitempty"`    // "builtin-level:<id>"
	Custom *requirements.Level         `json:"custom,omitempty"` // a coach's own level
	Sets   map[string]requirements.Set `json:"sets,omitempty"`   // the custom requirements its options name, by id
	// Own is the id the coach's own level has in the browser it was copied
	// from, if known, so a later copy of it is found even when renamed.
	Own string `json:"own,omitempty"`
	// With are levels paired with this one in a synchro event, e.g. BUCS L2
	// with BUCS L1 for "BUCS L1/L2": flighted and ranked together, each pair
	// doing one of them.
	With []Level `json:"with,omitempty"`
}

// Resolve is the level itself.
func (l Level) Resolve() (requirements.Level, error) {
	switch {
	case l.Ref != "" && l.Custom != nil:
		return requirements.Level{}, errors.New("a level is either built in or a copy, not both")
	case l.Custom != nil:
		return *l.Custom, l.Custom.Validate()
	case strings.HasPrefix(l.Ref, requirements.BuiltinLevelPrefix):
		return requirements.ResolveLevel(l.Ref)
	}
	return requirements.Level{}, errors.New("a level needs a built-in reference or a copy")
}

// Set is the requirements one of the level's options names: a built-in, or a
// copy kept with the level.
func (l Level) Set(ref string) (requirements.Set, error) {
	if strings.HasPrefix(ref, requirements.BuiltinPrefix) {
		return requirements.ResolveSet(ref)
	}
	set, ok := l.Sets[ref]
	if !ok {
		return requirements.Set{}, fmt.Errorf("the requirements %q aren't part of the competition", ref)
	}
	return set, set.Validate()
}

// validate reports what's wrong with a level: it must resolve, and every
// option of both exercises must name requirements that can be used.
func (l Level) validate() (requirements.Level, error) {
	level, err := l.Resolve()
	if err != nil {
		return level, err
	}
	var errs []error
	for n := 1; n <= 2; n++ {
		for _, ref := range level.Exercise(n).Options {
			if _, err := l.Set(ref); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", level.Name, err))
			}
		}
	}
	return level, errors.Join(errs...)
}

// Day is the competition's date, at midnight UTC.
func (c Competition) Day() (time.Time, error) {
	return time.Parse(DateLayout, c.Date)
}

// MaxYearsAhead is how far ahead a competition's first day can be when it's
// made or copied: a date far off would keep its people for as long.
const MaxYearsAhead = 2

// CheckDateAhead says whether a first day (written as DateLayout) is no more
// than that many years (MaxYearsAhead in the app) after now. A date that doesn't read is not its
// concern (Validate says so).
func CheckDateAhead(date string, now time.Time, years int) error {
	day, err := time.Parse(DateLayout, date)
	if err == nil && day.After(now.AddDate(years, 0, 0)) {
		return errors.New("the date is more than two years away: check the year")
	}
	return nil
}

// DeleteAfter is when the competition and its entries are deleted.
func (c Competition) DeleteAfter() time.Time {
	day, err := c.Day()
	if err != nil {
		return time.Time{}
	}
	return day.AddDate(0, 0, RetentionDays)
}

// Open says whether entries can be sent or changed at now: it's live and
// entries haven't closed.
func (c Competition) Open(now time.Time) bool {
	return c.Live(now) && now.Before(c.Deadline)
}

// ChangesClose is when changes to entries already made close.
func (c Competition) ChangesClose() time.Time {
	if c.ChangesUntil.After(c.Deadline) {
		return c.ChangesUntil
	}
	return c.Deadline
}

// SignoffsClose is when coaches' sign-offs close.
func (c Competition) SignoffsClose() time.Time {
	if c.SignoffsUntil.After(c.Deadline) {
		return c.SignoffsUntil
	}
	return c.Deadline
}

// ChangesOpen says whether entries already made can be changed, withdrawn
// or sent again at now.
func (c Competition) ChangesOpen(now time.Time) bool {
	return c.Live(now) && now.Before(c.ChangesClose())
}

// SignoffsOpen says whether coaches can sign off at now.
func (c Competition) SignoffsOpen(now time.Time) bool {
	return c.Live(now) && now.Before(c.SignoffsClose())
}

// Live says whether the competition has gone live at now, rather than being
// private (set up, or paused) or due to go live later.
func (c Competition) Live(now time.Time) bool {
	return !c.LiveAt.IsZero() && !now.Before(c.LiveAt)
}

// Validate reports everything wrong with a competition, one problem per line.
func (c Competition) Validate() error {
	var errs []error
	if err := CheckName("competition", c.Name); err != nil {
		errs = append(errs, err)
	}
	day, err := c.Day()
	if err != nil {
		errs = append(errs, fmt.Errorf("the date should be written as %s", DateLayout))
	}
	switch {
	case c.Deadline.IsZero():
		errs = append(errs, errors.New("entries need a deadline"))
	case err == nil && c.Deadline.After(day.AddDate(0, 0, 1)):
		errs = append(errs, errors.New("entries must close by the end of the competition date"))
	case !c.LiveAt.IsZero() && !c.LiveAt.Before(c.Deadline):
		errs = append(errs, errors.New("entries must open before they close"))
	}
	if err == nil {
		for _, t := range []time.Time{c.ChangesUntil, c.SignoffsUntil} {
			if t.After(day.AddDate(0, 0, 1)) {
				errs = append(errs, errors.New("changes and sign-offs must close by the end of the competition date"))
				break
			}
		}
	}
	if len(c.EventNames()) == 0 {
		errs = append(errs, errors.New("the competition needs at least one level"))
	}
	errs = append(errs, c.validateEvents()...)
	if err := c.Officials.Check(); err != nil {
		errs = append(errs, err)
	}
	if err := c.Video.validate(); err != nil {
		errs = append(errs, err)
	}
	if err := c.Split.validate(c.EventNames()); err != nil {
		errs = append(errs, err)
	}
	names := map[string]bool{}
	for _, l := range c.Levels {
		level, err := l.validate()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if names[level.Name] {
			errs = append(errs, fmt.Errorf("two levels are called %q", level.Name))
		}
		names[level.Name] = true
	}
	return errors.Join(errs...)
}

// Entry is one gymnast's entry: a level and a routine for each of its two
// exercises. A member keeps one with their club for each competition, and the
// competition keeps a copy of what the club sent.
type Entry struct {
	Gymnast    string      `json:"gymnast"`
	Discipline string      `json:"discipline,omitempty"` // "" for individual trampoline, or Synchro, Tumbling, DMT
	Level      string      `json:"level"`                // the name of one of the discipline's levels
	Category   string      `json:"category,omitempty"`   // Men or Women, where the event splits them
	Partner    *Partner    `json:"partner,omitempty"`    // the other gymnast, for synchro
	Choice     string      `json:"choice,omitempty"`     // for a synchro event of paired levels, the one the pair does
	Exercises  [2]Exercise `json:"exercises"`            // none for tumbling and DMT, which aren't checked
}

// Exercise is what a gymnast performs for one of a level's exercises.
type Exercise struct {
	// Option is which of the exercise's requirements: one of the level's
	// options for it. It can be left out when there's only one.
	Option string `json:"option,omitempty"`
	// Skills are the routine, stored as the browser stores them (ADR 0004
	// Decision 5). A set routine left empty is performed as prescribed.
	Skills []skills.TrampolineSkill `json:"skills,omitempty"`
	// There are no checks of the gymnast's own: a card is checked with the
	// checks its requirements set, so it can't turn one off (ADR 0004
	// Decision 5).

	// Video is a link to video of the exercise, where the competition asks
	// for it, and VideoNote what it shows, e.g. "Full-in at 0:42" (ADR 0004
	// Decision 10).
	Video     string `json:"video,omitempty"`
	VideoNote string `json:"video_note,omitempty"`
}

// ValidateEntry reports everything wrong with an entry for this competition,
// one problem per line. A routine that breaks the rules is still a valid
// entry: that's what checking it shows. Valid entries have their options
// filled in and their skills normalised.
func (c Competition) ValidateEntry(e *Entry) error {
	var errs []error
	e.Gymnast = strings.TrimSpace(e.Gymnast)
	if err := CheckName("gymnast", e.Gymnast); err != nil {
		errs = append(errs, err)
	}
	if !slices.Contains(c.Disciplines(), e.Discipline) {
		return errors.Join(append(errs, fmt.Errorf("the competition doesn't offer %s", DisciplineName(e.Discipline)))...)
	}
	if e.Discipline == Synchro {
		if err := e.Partner.check(); err != nil {
			errs = append(errs, err)
		}
	} else {
		e.Partner = nil
	}
	if !Checked(e.Discipline) {
		e.Exercises = [2]Exercise{}
		if !slices.Contains(c.levelNames(e.Discipline), e.Level) {
			errs = append(errs, fmt.Errorf("the competition doesn't offer %s at %q", DisciplineName(e.Discipline), e.Level))
		}
		c.checkCategory(e, &errs)
		return errors.Join(errs...)
	}
	if err := c.checkChoice(e); err != nil {
		return errors.Join(append(errs, err)...)
	}
	_, level, ok := c.EntryLevel(*e)
	if !ok {
		return errors.Join(append(errs, fmt.Errorf("the competition doesn't offer the level %q", e.Level))...)
	}
	c.checkCategory(e, &errs)
	only := e.Only(level)
	for i := range e.Exercises {
		ex := &e.Exercises[i]
		if only > 0 && i+1 != only {
			*ex = Exercise{} // synchro does one routine
			continue
		}
		name := ordinal(i + 1)
		options := level.Exercise(i + 1).Options
		switch {
		case ex.Option == "" && len(options) == 1:
			ex.Option = options[0]
		case ex.Option == "":
			errs = append(errs, fmt.Errorf("the %s exercise needs one of its options chosen", name))
		case !slices.Contains(options, ex.Option):
			errs = append(errs, fmt.Errorf("the %s exercise's option %q isn't one of the level's", name, ex.Option))
		}
		ex.Video, ex.VideoNote = strings.TrimSpace(ex.Video), strings.TrimSpace(ex.VideoNote)
		if ex.Video != "" {
			if err := CheckVideoLink(ex.Video); err != nil {
				errs = append(errs, fmt.Errorf("the %s exercise's video: %w", name, err))
			}
		}
		if n := utf8.RuneCountInString(ex.VideoNote); n > MaxVideoNote {
			errs = append(errs, fmt.Errorf("the %s exercise's video note is %d characters; the most is %d", name, n, MaxVideoNote))
		}
		if len(ex.Skills) > MaxSkills {
			errs = append(errs, fmt.Errorf("the %s exercise has %d skills; the most is %d", name, len(ex.Skills), MaxSkills))
			continue
		}
		for j := range ex.Skills {
			ex.Skills[j].NormalizePhases()
			if err := ex.Skills[j].Validate(); err != nil {
				errs = append(errs, fmt.Errorf("the %s exercise's skill %d: %w", name, j+1, err))
			}
		}
	}
	return errors.Join(errs...)
}

// Card is an entry checked exactly as the routine builder checks a level:
// both exercises together, so difficulty carried over from the first
// exercise can't be repeated in the second.
type Card struct {
	Level requirements.Level
	requirements.Pair
	Unchecked bool // tumbling or DMT: entered and timetabled, not checked
	Only      int  // synchro: the one exercise a pair does (1 or 2); 0 for both
}

// Check checks an entry. Names, tariffs and results are worked out afresh, so
// engine fixes apply to stored entries too (ADR 0004 Decision 5).
func (c Competition) Check(e Entry) (Card, error) {
	if !Checked(e.Discipline) {
		if !slices.Contains(c.levelNames(e.Discipline), e.Level) {
			return Card{}, fmt.Errorf("the competition doesn't offer %s at %q", DisciplineName(e.Discipline), e.Level)
		}
		return Card{Level: requirements.Level{Name: e.Level}, Unchecked: true}, nil
	}
	l, level, ok := c.EntryLevel(e)
	if !ok {
		return Card{}, fmt.Errorf("the competition doesn't offer the level %q", e.Level)
	}
	only := e.Only(level)
	var routines [2]requirements.Routine
	for i, ex := range e.Exercises {
		if only > 0 && i+1 != only {
			continue
		}
		r := requirements.Routine{Skills: ex.Skills}
		set, err := l.Set(ex.Option)
		if err != nil {
			r.SetName, r.SetErr = set.Name, err
		} else {
			r.Set = &set
			// A set routine left empty is performed as prescribed.
			if len(r.Skills) == 0 {
				r.Skills, _ = requirements.SetRoutine(set)
				namedAsSet(r.Skills, set)
			}
		}
		routines[i] = r
	}
	if only > 0 {
		card := Card{Level: level, Only: only}
		checked := requirements.Check(routines[only-1], nil)
		if only == 1 {
			card.First = checked
		} else {
			card.Second = checked
		}
		return card, nil
	}
	return Card{Level: level, Pair: requirements.CheckPair(routines[0], routines[1])}, nil
}

// Problems lists what a judge would query on the card, exercise by exercise:
// requirements that can't be used or aren't met, and what the validation
// flags on each element (bad transitions, interruptions, repeats).
func (c Card) Problems() []string { return long(c.ProblemList()) }

// ProblemList is Problems, each also in a few words.
func (c Card) ProblemList() []Problem {
	var out []Problem
	for i, ex := range []requirements.Checked{c.First, c.Second} {
		prefix := [...]string{"First exercise: ", "Second exercise: "}[i]
		switch {
		case c.Only > 0 && i+1 != c.Only:
			continue
		case c.Only > 0:
			prefix = "Routine: "
		}
		if ex.SetErr != nil {
			out = append(out, Problem{Long: prefix + ex.SetErr.Error(), Short: "requirements can't be used"})
		}
		for _, r := range ex.Results {
			if !r.Passed {
				out = append(out, Problem{Long: prefix + r.Description + foundWords(r.Detail), Short: r.Short})
			}
		}
		for _, note := range skills.RoutineNoteList(ex.Validation.Messages) {
			out = append(out, Problem{Long: prefix + note.Long, Short: note.Short, Alone: note.Alone})
		}
	}
	return out
}

// namedAsSet names a set routine performed as written by the set's own
// words for each element ("Seat landing"), so its card says the same as the
// set routine it's checked against.
func namedAsSet(routine []skills.TrampolineSkill, set requirements.Set) {
	for _, rule := range set.Rules {
		if rule.Type != requirements.Sequence {
			continue
		}
		for i := range routine {
			if i < len(rule.Sequence) && routine[i].CustomName == "" {
				routine[i].CustomName = strings.TrimSpace(rule.Sequence[i].Label)
			}
		}
		return
	}
}

// CheckName reports a missing or too-long name of a competition, club or
// gymnast; what says which.
func CheckName(what, name string) error {
	switch n := utf8.RuneCountInString(strings.TrimSpace(name)); {
	case n == 0:
		return fmt.Errorf("the %s needs a name", what)
	case n > MaxName:
		return fmt.Errorf("the %s's name is %d characters; the most is %d", what, n, MaxName)
	}
	return nil
}

func ordinal(n int) string {
	if n == 2 {
		return "second"
	}
	return "first"
}

// Categories are what a split level divides its gymnasts into.
var Categories = []string{"Men", "Women"}

// Split says which levels are split into men and women, so their flights
// never mix them. Smaller levels are often left together.
type Split struct {
	Mode   string   `json:"mode,omitempty"`   // SplitNone, SplitAll or SplitSome
	Levels []string `json:"levels,omitempty"` // with SplitSome: the levels split, by name
}

const (
	SplitNone = ""
	SplitAll  = "all"
	SplitSome = "some"
)

// Splits says whether a level is split into men and women.
func (s Split) Splits(level string) bool {
	switch s.Mode {
	case SplitAll:
		return true
	case SplitSome:
		return slices.Contains(s.Levels, level)
	}
	return false
}

// Any says whether any level is split.
func (s Split) Any() bool {
	return s.Mode == SplitAll || (s.Mode == SplitSome && len(s.Levels) > 0)
}

func (s Split) validate(levels []string) error {
	switch s.Mode {
	case SplitNone, SplitAll:
		return nil
	case SplitSome:
		for _, l := range s.Levels {
			if !slices.Contains(levels, l) {
				return fmt.Errorf("%s is ranked men and women separately, so it can't be taken away: untick it under Men and women first", l)
			}
		}
		return nil
	}
	return fmt.Errorf("unknown split %q", s.Mode)
}

// CoachLevel is the lowest coaching qualification level accepted in a
// discipline (trampoline's for synchro).
func (c Competition) CoachLevel(discipline string) int {
	if discipline == Synchro {
		discipline = Trampoline
	}
	if n, ok := c.CoachLevels[discipline]; ok {
		return n
	}
	return DefaultCoachLevel
}

// foundWords says what a rule not met found, after it: "Exactly 10
// elements (it has 11)", "Difficulty 1.0 to 1.5 (it's 0.6)"; "" for nothing
// to add.
func foundWords(detail string) string {
	switch {
	case detail == "":
		return ""
	case strings.HasPrefix(detail, "has "):
		return " (it " + detail + ")"
	case strings.HasPrefix(detail, "is "):
		return " (it's " + strings.TrimPrefix(detail, "is ") + ")"
	}
	return " (" + detail + ")"
}
