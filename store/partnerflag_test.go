package store

import (
	"errors"
	"testing"
	"time"

	"tariffCalculator/competitions"
)

// flagged is a competition after its close where A's pair entry is flagged
// because partner B was removed.
func flagged(t *testing.T) (*Store, Competition, Member, Entry) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s, c, club, a, b, _ := clubWithEntries(t, &now)
	_, err := s.db.ExecContext(ctx, `UPDATE entries SET partner_member = $1 WHERE member_id = $2`, b.ID, a.ID)
	must(t, err)
	now = c.Deadline.Add(time.Hour)
	must(t, s.RemoveMember(ctx, club.ID, b.ID, "Club admin"))
	must(t, s.SetLate(ctx, c.ID, competitions.LateChanges{Rules: map[string]competitions.LateRule{competitions.LateRoutines: {On: true}}}))
	aE := byGymnast(t, s, c.ID)["A"]
	if aE.PartnerGone == nil {
		t.Fatal("A's pair isn't flagged")
	}
	return s, c, a, aE
}

// A late change of partner, accepted, ends the flag and the old partner's link.
func TestAcceptedPartnerChangeClearsFlag(t *testing.T) {
	s, c, a, aE := flagged(t)
	ch := aE.Entry
	ch.Partner = &competitions.Partner{Name: "New Partner"}
	ch.Exercises[0].Option = "builtin:bucs-l3-option-2"
	r, err := s.RequestLateChange(ctx, c.ID, aE.ID, ch, "A", "", Sender{Role: RoleMember, Name: "A", ID: "member:" + a.ID}, false)
	must(t, err)
	_, err = s.AcceptLateChange(ctx, c.ID, r.ID, "", "Organiser", 0)
	must(t, err)
	got := byGymnast(t, s, c.ID)["A"]
	if got.PartnerGone != nil {
		t.Errorf("flag after the partner changed: %+v", got.PartnerGone)
	}
	mine, err := s.MemberEntries(ctx, a.ID)
	must(t, err)
	for _, e := range mine {
		if e.PartnerGone != nil {
			t.Errorf("the member's own copy is still flagged: %+v", e.PartnerGone)
		}
	}
}

// The organiser can mark a flag dealt with.
func TestPartnerDealtWith(t *testing.T) {
	s, c, a, aE := flagged(t)
	must(t, s.PartnerDealtWith(ctx, c.ID, aE.ID))
	if got := byGymnast(t, s, c.ID)["A"]; got.PartnerGone != nil {
		t.Errorf("still flagged: %+v", got.PartnerGone)
	}
	mine, _ := s.MemberEntries(ctx, a.ID)
	for _, e := range mine {
		if e.PartnerGone != nil {
			t.Errorf("the member's copy is still flagged")
		}
	}
	if err := s.PartnerDealtWith(ctx, c.ID, aE.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("clearing twice: %v", err)
	}
}
