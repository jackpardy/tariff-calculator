package store

import (
	"testing"
	"time"

	"tariffCalculator/competitions"
)

// SendOwn sends one member's entry for one discipline, and their own offer,
// and nothing else of theirs or of anyone else's.
func TestSendOwnSendsOnlyThatEntry(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s, c, club, a, b, _ := clubWithEntries(t, &now)
	// A and B are sent; change both, and give B an offer.
	ch := entry("A")
	ch.Exercises[0].Option = "builtin:bucs-l3-option-2"
	must(t, s.SaveMemberEntry(ctx, a.ID, c.ID, ch))
	chb := entry("B")
	chb.Exercises[0].Option = "builtin:bucs-l3-option-2"
	must(t, s.SaveMemberEntry(ctx, b.ID, c.ID, chb))
	must(t, s.SaveMemberOffer(ctx, b.ID, c.ID, competitions.Offer{Recorder: true}))
	// Not a second discipline of A's, whose change stays.
	res, err := s.SendOwn(ctx, club.ID, c.ID, a.ID, competitions.Trampoline)
	must(t, err)
	if len(res.Sent) != 1 || res.Sent[0].MemberID != a.ID {
		t.Fatalf("sent: %+v", res.Sent)
	}
	got := byGymnast(t, s, c.ID)
	if got["A"].Entry.Exercises[0].Option != "builtin:bucs-l3-option-2" {
		t.Error("A's own change wasn't sent")
	}
	if got["B"].Entry.Exercises[0].Option == "builtin:bucs-l3-option-2" {
		t.Error("B's change was sent by A's own send")
	}
	if offers, _ := s.Officials(ctx, c.ID); len(offers) != 0 {
		t.Errorf("B's offer went with A's own send: %+v", offers)
	}
	// B's own send takes B's offer.
	_, err = s.SendOwn(ctx, club.ID, c.ID, b.ID, competitions.Trampoline)
	must(t, err)
	if offers, _ := s.Officials(ctx, c.ID); len(offers) != 1 {
		t.Errorf("B's own offer after B's own send: %+v", offers)
	}
}
