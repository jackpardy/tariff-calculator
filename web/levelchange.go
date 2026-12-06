package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"tariffCalculator/competitions"
	"tariffCalculator/requirements"
	"tariffCalculator/store"
	"tariffCalculator/views"
)

// Changing the trampoline levels from Settings (roadmap 2026-11-30): the
// built-ins ticked, the own levels the competition holds kept or replaced by
// the browser's latest copy, and the browser's other own levels added.
// Entries stay where they are and are checked against the levels as they now
// are; coaches' sign-offs and the organiser's checks are kept.

// levelsForm is the competition's trampoline levels as the form shows them.
func levelsForm(c competitions.Competition) views.LevelsForm {
	f := views.LevelsForm{Groups: requirements.BuiltinGroups(), Builtin: map[string]bool{}}
	for _, l := range c.Levels {
		if l.Custom == nil {
			f.Builtin[l.Ref] = true
			continue
		}
		copied, _ := json.Marshal(struct {
			Level requirements.Level          `json:"level"`
			Sets  map[string]requirements.Set `json:"sets,omitempty"`
		}{*l.Custom, l.Sets})
		f.Own = append(f.Own, views.HeldLevel{Name: l.Custom.Name, ID: l.Own, Copy: string(copied)})
	}
	return f
}

// setLevels changes the trampoline levels: each built-in ticked (level),
// each own level the competition holds that's kept (keep: its name), and the
// browser's own levels ticked (custom, postedOwnLevels), each new or
// replacing the competition's copy it names (from). Entries in a level taken
// away stay, flagged; entries at a replaced level are checked against the
// new copy.
func (p *competitionPages) setLevels(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		badRequest(w, err)
		return
	}
	var levels []competitions.Level
	for _, ref := range r.Form["level"] {
		levels = append(levels, competitions.Level{Ref: ref})
	}
	own, ok := postedOwnLevels(r)
	if !ok {
		noteRefused(w)
		backToSettings(w, r, "Trampoline levels weren't changed: one of your own levels couldn't be read.")
		return
	}
	held := map[string]bool{}
	for _, l := range c.Levels {
		if l.Custom != nil {
			held[l.Custom.Name] = true
		}
	}
	replaced := map[string]competitions.Level{}
	for _, o := range own {
		if o.from != "" && held[o.from] {
			replaced[o.from] = o.level
		} else {
			levels = append(levels, o.level)
		}
	}
	for _, l := range c.Levels {
		if l.Custom == nil {
			continue
		}
		if _, gone := replaced[l.Custom.Name]; !gone && slices.Contains(r.Form["keep"], l.Custom.Name) {
			levels = append(levels, l)
		}
	}
	changed, ch, err := c.Competition.WithLevels(levels, replaced)
	if err == nil {
		err = changed.Validate()
	}
	if err != nil {
		noteRefused(w)
		backToSettings(w, r, "Trampoline levels weren't changed: "+strings.Join(sentences(err), " "))
		return
	}
	if was, _ := json.Marshal(c.Levels); len(ch.Renamed) == 0 && len(ch.Gone) == 0 {
		if now, _ := json.Marshal(changed.Levels); string(now) == string(was) {
			backToSettings(w, r, "Nothing changed.")
			return
		}
	}
	entries, err := p.entriesOf(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	if err := p.st.SetLevels(r.Context(), c.ID, changed, ch.Renamed); err != nil {
		failed(w, r, err)
		return
	}
	// The timetable names levels too, the draft's and the published copy's: it
	// follows a rename (its flights, and the setup's rules and times) and the
	// setup lets go of a level taken away. Flights already drafted for one are
	// flagged.
	if len(ch.Renamed) > 0 || len(ch.Gone) > 0 {
		if err := p.st.FollowLevels(r.Context(), c.ID, ch); err != nil {
			failed(w, r, err)
			return
		}
	}
	// A level renamed that judges' offers name: ask once saved whether to
	// carry them over (levelcarry.go).
	carry, err := p.noteRenames(r.Context(), c, changed, ch.Renamed)
	if err != nil {
		failed(w, r, err)
		return
	}
	rechecked := recheckedNotice(entries, c.Competition, changed, replaced)
	entries, moved := movedEntries(entries, trampolineRenames(ch))
	notice := "Trampoline levels changed." + moved + notOffered(entries, changed) + timetableNotOffered(c, changed, ch) + rechecked
	if carry {
		seeOther(w, r, settingsPath(r.PathValue("token"))+"?carry=1#carry", notice)
		return
	}
	backToSettings(w, r, notice)
}

// recheckedNotice says how many live entries at a replaced level show
// problems now, against the new copy (at its new name, if renamed), and how
// many did before ("" for no entries at one).
func recheckedNotice(entries []store.Entry, was, now competitions.Competition, replaced map[string]competitions.Level) string {
	n, before, after := 0, 0, 0
	for _, e := range live(entries) {
		l, ok := replaced[e.Entry.Level]
		if e.Entry.Discipline != competitions.Trampoline || !ok {
			continue
		}
		n++
		if showsProblems(was, e.Entry) {
			before++
		}
		moved := e.Entry
		moved.Level = l.Custom.Name
		if showsProblems(now, moved) {
			after++
		}
	}
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(" %s at a level with a new copy: %d now %s problems (%d before). Coaches' sign-offs and your checks are kept.",
		views.Count(n, "entry is", "entries are"), after, map[bool]string{true: "shows", false: "show"}[after == 1], before)
}

// movedEntries are the entries as renames moved them: those at a renamed
// level at its new name (Store.SetLevels, Store.SetEvents), with what the
// notice says of each rename, by event name, and the live entries it moved.
func movedEntries(entries []store.Entry, renames []competitions.LevelRename) ([]store.Entry, string) {
	out := slices.Clone(entries)
	var said string
	for _, r := range renames {
		n := 0
		for i, e := range out {
			if e.Entry.Discipline != r.Discipline || e.Entry.Level != r.From {
				continue
			}
			out[i].Entry.Level = r.To
			if !e.Withdrawn && e.Waiting == 0 {
				n++
			}
		}
		from, to := competitions.EventName(r.Discipline, r.From), competitions.EventName(r.Discipline, r.To)
		switch n {
		case 0:
			said += fmt.Sprintf(" %s is now %s.", from, to)
		case 1:
			said += fmt.Sprintf(" %s is now %s: its entry moved with it.", from, to)
		default:
			said += fmt.Sprintf(" %s is now %s: its %d entries moved with it.", from, to, n)
		}
	}
	return out, said
}

// trampolineRenames are a change's renames as trampoline levels.
func trampolineRenames(ch competitions.LevelChange) []competitions.LevelRename {
	var out []competitions.LevelRename
	for _, r := range ch.Renamed {
		out = append(out, competitions.LevelRename{Discipline: competitions.Trampoline, From: r[0], To: r[1]})
	}
	return out
}

// showsProblems says whether an entry shows a problem when checked against
// the competition's levels.
func showsProblems(c competitions.Competition, e competitions.Entry) bool {
	card, err := c.Check(e)
	return err != nil || len(card.Problems()) > 0
}

// timetableNotOffered says how many flights the planned timetable has for
// events the change left out ("" for none).
func timetableNotOffered(c store.Competition, changed competitions.Competition, ch competitions.LevelChange) string {
	if c.Timetable == nil {
		return ""
	}
	t := *c.Timetable
	t.Flights, t.Unplaced = slices.Clone(t.Flights), slices.Clone(t.Unplaced)
	t.FollowLevels(ch)
	t.SetOffered(changed.EventNames())
	return t.NotOfferedNote()
}
