package store

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"tariffCalculator/competitions"
)

// A late entry asked for, then the club removes the member: the request is
// withdrawn by the club, its copy goes, and accepting it is refused.
func TestLateEntryWithdrawnWhenMemberRemoved(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s, c, club, _, _, _ := clubWithEntries(t, &now)
	cm, _, _ := s.Join(ctx, club.ID, "C")
	must(t, s.SaveMemberEntry(ctx, cm.ID, c.ID, entry("C")))
	now = c.Deadline.Add(time.Hour)
	must(t, s.SetLate(ctx, c.ID, competitions.LateChanges{Rules: map[string]competitions.LateRule{competitions.LateNew: {Fee: 700}}}))
	from := Sender{Role: RoleMember, Name: "C", ID: "member:" + cm.ID}
	r, err := s.AskToEnterLate(ctx, c.ID, cm.ID, competitions.Trampoline, nil, "C", "", from, false)
	must(t, err)
	must(t, s.RemoveMember(ctx, club.ID, cm.ID, "Club admin"))

	got, err := s.LateRequest(ctx, c.ID, r.ID)
	must(t, err)
	if got.Status != LateWithdrawn || got.Fee != 0 || !strings.Contains(got.Reason, "UCD removed C") || got.DecidedBy != "UCD (Club admin)" || got.Open() {
		t.Errorf("request after removal: %+v", got)
	}
	if _, err := s.CompetitionEntry(ctx, c.ID, r.EntryID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the asked copy is still there: %v", err)
	}
	if _, err := s.AcceptLateChange(ctx, c.ID, r.ID, "", "Organiser", 700); err == nil {
		t.Error("a withdrawn request was accepted")
	}
	// The record survives the clean-up of requests about entries that are gone.
	must(t, s.tx(ctx, func(tx *sql.Tx) error { return dropEntryRows(ctx, tx, c.ID) }))
	if got, err = s.LateRequest(ctx, c.ID, r.ID); err != nil || got.Status != LateWithdrawn {
		t.Errorf("withdrawn request after clean-up: %+v %v", got, err)
	}
	if got.Thread != "" {
		k, err := s.Concern(ctx, c.ID, got.Thread)
		if err != nil || k.Open() {
			t.Errorf("thread: %+v %v", k, err)
		}
	}
}

// A request waiting for the club to send is dropped, and the next send sends nothing of it.
func TestHeldLateDroppedWhenMemberTakenOut(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s, c, club, _, _, _ := clubWithEntries(t, &now)
	cm, _, _ := s.Join(ctx, club.ID, "C")
	must(t, s.SaveMemberEntry(ctx, cm.ID, c.ID, entry("C")))
	now = c.Deadline.Add(time.Hour)
	must(t, s.SetChangesAndSignoffs(ctx, c.ID, c.Deadline.Add(72*time.Hour), time.Time{}))
	must(t, s.SetLate(ctx, c.ID, competitions.LateChanges{Rules: map[string]competitions.LateRule{competitions.LateNew: {}}}))
	from := Sender{Role: RoleMember, Name: "C", ID: "member:" + cm.ID}
	_, err := s.AskToEnterLate(ctx, c.ID, cm.ID, competitions.Trampoline, nil, "C", "", from, true)
	must(t, err)
	must(t, s.TakeOut(ctx, club.ID, cm.ID, c.ID, true, false, "Club admin"))
	if n, _ := s.SendLateRequests(ctx, club.ID, c.ID); n != 0 {
		t.Errorf("sent %d dropped requests", n)
	}
	if list, _ := s.LateRequests(ctx, c.ID); len(list) != 0 {
		t.Errorf("requests left: %+v", list)
	}
}

// A change asked, the member then removed (or taken out): withdrawn, not accepted, no fee.
func TestLateChangeWithdrawnWhenRemoved(t *testing.T) {
	for _, takeOut := range []bool{false, true} {
		now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
		s, c, club, a, _, _ := clubWithEntries(t, &now)
		now = c.Deadline.Add(time.Hour)
		must(t, s.SetLate(ctx, c.ID, competitions.LateChanges{Rules: map[string]competitions.LateRule{competitions.LateRoutines: {On: true, Fee: 500}}}))
		aE := byGymnast(t, s, c.ID)["A"]
		ch := entry("A")
		ch.Exercises[0].Option = "builtin:bucs-l3-option-2"
		r, err := s.RequestLateChange(ctx, c.ID, aE.ID, ch, "A", "", Sender{Role: RoleMember, Name: "A", ID: "member:" + a.ID}, false)
		must(t, err)
		if takeOut {
			must(t, s.SetChangesAndSignoffs(ctx, c.ID, c.Deadline.Add(72*time.Hour), time.Time{}))
			must(t, s.TakeOut(ctx, club.ID, a.ID, c.ID, true, false, "Club admin"))
		} else {
			must(t, s.RemoveMember(ctx, club.ID, a.ID, "Club admin"))
		}
		got, err := s.LateRequest(ctx, c.ID, r.ID)
		must(t, err)
		if got.Status != LateWithdrawn {
			t.Errorf("takeOut=%v: status %q", takeOut, got.Status)
		}
		if _, err := s.AcceptLateChange(ctx, c.ID, r.ID, "", "Organiser", 500); err == nil {
			t.Errorf("takeOut=%v: accepted a withdrawn request", takeOut)
		}
		if e, _ := s.CompetitionEntry(ctx, c.ID, aE.ID); !e.ClubRemoved() {
			t.Errorf("takeOut=%v: entry not marked removed by the club", takeOut)
		}
	}
}

// A request still open when the organiser has removed the entry can't be accepted.
func TestAcceptRefusedForRemovedEntry(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	s, c, _, a, _, _ := clubWithEntries(t, &now)
	now = c.Deadline.Add(time.Hour)
	must(t, s.SetLate(ctx, c.ID, competitions.LateChanges{Rules: map[string]competitions.LateRule{competitions.LateRoutines: {On: true}}}))
	aE := byGymnast(t, s, c.ID)["A"]
	ch := entry("A")
	ch.Exercises[0].Option = "builtin:bucs-l3-option-2"
	r, err := s.RequestLateChange(ctx, c.ID, aE.ID, ch, "A", "", Sender{Role: RoleMember, Name: "A", ID: "member:" + a.ID}, false)
	must(t, err)
	_, err = s.RemoveEntries(ctx, c.ID, []string{aE.ID}, Removed, "gone", ToBoth)
	must(t, err)
	if _, err := s.AcceptLateChange(ctx, c.ID, r.ID, "", "Organiser", 0); !errors.Is(err, ErrLateGone) {
		t.Errorf("accepting a removed entry's request: %v", err)
	}
}
