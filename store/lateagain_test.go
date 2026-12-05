package store

import (
	"testing"
	"time"

	"tariffCalculator/competitions"
)

// Asking for a removed coach's sign-offs again reaches the late requests they
// signed: the request waits for another sign-off, and accepting it doesn't
// bring the removed coach's sign-off back.
func TestSignoffAgainReachesLateRequests(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s, c, club, a, _, ann := clubWithEntries(t, &now)
	now = c.Deadline.Add(time.Hour)
	must(t, s.SetLate(ctx, c.ID, competitions.LateChanges{Rules: map[string]competitions.LateRule{competitions.LateRoutines: {On: true}}}))
	aE := byGymnast(t, s, c.ID)["A"]
	ch := aE.Entry
	ch.Exercises[0].Option = "builtin:bucs-l3-option-2"
	r, err := s.RequestLateChange(ctx, c.ID, aE.ID, ch, "A", "", Sender{Role: RoleMember, Name: "A", ID: "member:" + a.ID}, false)
	must(t, err)
	must(t, s.SignLateRequest(ctx, c.ID, r.ID, ann.Name, ann.ID, ""))
	must(t, s.RemoveCoach(ctx, club.ID, ann.ID, "Club admin"))
	_, err = s.AskSignoffAgain(ctx, c.ID, ann.ID, "Coach left")
	must(t, err)
	got, err := s.LateRequest(ctx, c.ID, r.ID)
	must(t, err)
	if got.SignedOff() || got.SignedCoach != "" || got.SignNote != SignoffAgainPrefix+"Coach left" {
		t.Errorf("the request still carries the removed coach's sign-off: %+v", got)
	}
	_, err = s.AcceptLateChange(ctx, c.ID, r.ID, "", "Organiser", 0)
	must(t, err)
	e := byGymnast(t, s, c.ID)["A"]
	if e.SignedOff() || e.SignedBy != "" || e.SignoffAgain != "Coach left" {
		t.Errorf("after accepting: signedOff=%v by=%q again=%q", e.SignedOff(), e.SignedBy, e.SignoffAgain)
	}
}
