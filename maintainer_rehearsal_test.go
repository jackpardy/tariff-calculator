package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"tariffCalculator/competitions"
	"tariffCalculator/store"
)

// find marks a rehearsal copy and leaves its clubs out; new-admin-link, for the
// copy itself, says what it is and asks again, even with --yes.
func TestMaintainerRehearsalCopy(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	comp, _, err := st.CreateCompetition(ctx, competitions.Competition{
		Name: "Ceilí Open", Date: "2027-03-13", Deadline: time.Date(2027, 3, 6, 23, 59, 0, 0, time.UTC),
		Levels: []competitions.Level{{Ref: "builtin-level:bucs-l3"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	club, _, _ := st.CreateClub(ctx, "UCD")
	if err := st.AttachClub(ctx, club.ID, comp.ID); err != nil {
		t.Fatal(err)
	}
	copyComp, _, err := st.CopyCompetition(ctx, comp.ID, "Ceilí Open (rehearsal)", "2027-03-20", true)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := findCommand(ctx, st, []string{"ucd"}, &out); err != nil || strings.Count(out.String(), "club ") != 1 {
		t.Errorf("find lists the real club once: %v\n%s", err, out.String())
	}
	out.Reset()
	if err := findCommand(ctx, st, []string{"ceili"}, &out); err != nil || !strings.Contains(out.String(), "(rehearsal copy of Ceilí Open)") {
		t.Errorf("find marks the rehearsal copy: %v\n%s", err, out.String())
	}
	out.Reset()
	if err := newAdminLinkCommand(ctx, st, []string{"competition", copyComp.ID, "--yes"}, strings.NewReader("nope\n"), &out, "https://x"); err == nil ||
		!strings.Contains(out.String(), "a rehearsal copy of Ceilí Open") {
		t.Errorf("a rehearsal copy's link was replaced without asking again: %v\n%s", err, out.String())
	}
	out.Reset()
	if err := newAdminLinkCommand(ctx, st, []string{"competition", copyComp.ID, "--yes"}, strings.NewReader("Ceilí Open (rehearsal)\n"), &out, "https://x"); err != nil {
		t.Errorf("asked again and confirmed: %v", err)
	}
}
