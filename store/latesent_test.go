package store

import (
	"errors"
	"testing"
	"time"

	"tariffCalculator/competitions"
)

// A member's held request never replaces one already sent to the organiser:
// the sent one stays, with its sign-off, until the comp sec replaces it.
func TestHeldLateDoesNotReplaceSent(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s, c, _, a, _, ann := clubWithEntries(t, &now)
	now = c.Deadline.Add(time.Hour)
	must(t, s.SetLate(ctx, c.ID, competitions.LateChanges{Rules: map[string]competitions.LateRule{competitions.LateRoutines: {On: true}}}))
	aE := byGymnast(t, s, c.ID)["A"]
	ch := entry("A")
	ch.Exercises[0].Option = "builtin:bucs-l3-option-2"
	club := Sender{Role: RoleClub, Name: "UCD"}
	r, err := s.RequestLateChange(ctx, c.ID, aE.ID, ch, "UCD", "", club, false)
	must(t, err)
	must(t, s.SignLateRequest(ctx, c.ID, r.ID, ann.Name, ann.ID, ""))
	_, err = s.RequestLateChange(ctx, c.ID, aE.ID, ch, "A", "again", Sender{Role: RoleMember, Name: "A", ID: "member:" + a.ID}, true)
	if !errors.Is(err, ErrLateSent) {
		t.Fatalf("a held ask over a sent one: %v", err)
	}
	got, err := s.LateRequest(ctx, c.ID, r.ID)
	must(t, err)
	if got.Status != LateWaiting || !got.SignedOff() {
		t.Errorf("the sent request changed: %+v", got)
	}
	// The comp sec's (not held) replaces it.
	if _, err := s.RequestLateChange(ctx, c.ID, aE.ID, ch, "UCD", "", club, false); err != nil {
		t.Errorf("the comp sec replacing it: %v", err)
	}
}
