package web

import (
	"context"
	"slices"
	"strings"
	"testing"

	"tariffCalculator/competitions"
	"tariffCalculator/store"
)

// An entry let in over the limit takes no place (markWaiting), so the late
// page counts it as none: with the event's only place held by one let in,
// the event has room.
func TestLateChecksIgnoreLetIn(t *testing.T) {
	ls := lateCompetition(t)
	ctx := context.Background()
	st, p := ls.s.st, ls.s.p
	c, err := st.CompetitionByAdmin(ctx, strings.TrimPrefix(ls.admin, "/competitions/admin/"))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := st.Entries(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	ivy := entryOf(t, entries, "Ivy")
	f, err := p.liveRota(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	toL4 := ivy.Entry
	toL4.Level, toL4.Exercises[0].Option, toL4.Exercises[1].Option = "BUCS L4", "builtin:bucs-l4-option-1", "builtin:bucs-l4-second"
	level := store.LateRequest{Kind: competitions.LateLevel, Entry: toL4}
	for i := range entries {
		if entries[i].Entry.Event() == "BUCS L4" {
			entries[i].LetIn = true
			entries[i].Waiting = 0
		}
	}
	got := p.lateChecks(ctx, c, level, ivy, entries, f)
	if !slices.Contains(got, "BUCS L4 has room: 0 of 1 places taken.") {
		t.Errorf("a let-in entry took a place: %q", got)
	}
}
