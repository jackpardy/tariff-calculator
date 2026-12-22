package store

import (
	"errors"
	"testing"
	"time"
)

// The store itself turns down a tap older than the mark it would change, so
// two phones at the same moment can't leave the older one standing.
func TestMarksKeepTheLaterTap(t *testing.T) {
	now := time.Date(2027, 3, 13, 10, 0, 0, 0, time.UTC)
	s := open(t, &now)
	c, _, err := s.CreateCompetition(ctx, competition())
	must(t, err)
	earlier, later := now.Add(-10*time.Minute), now.Add(-time.Minute)
	turnedDown := func(what string, err error) {
		t.Helper()
		var l *LaterMarkError
		if !errors.As(err, &l) || !l.At.Equal(later) {
			t.Errorf("%s: %v", what, err)
		}
	}

	must(t, s.SetCheckinAt(ctx, c.ID, "e1", Scratched, "Chair", later))
	turnedDown("an older Here", s.SetCheckinAt(ctx, c.ID, "e1", CheckedIn, "Marshal", earlier))
	turnedDown("an older Clear", s.SetCheckinAt(ctx, c.ID, "e1", "", "Marshal", earlier))
	got, err := s.Checkins(ctx, c.ID)
	must(t, err)
	if got["e1"].Status != Scratched || got["e1"].Who != "Chair" {
		t.Errorf("the later mark stands: %+v", got["e1"])
	}
	// Made now, as the timetable clears marks, is never turned down.
	must(t, s.SetCheckin(ctx, c.ID, "e1", "", "Organiser"))

	must(t, s.SetOfficialCheckinAt(ctx, c.ID, "p1", []string{"f2"}, OfficialHere, "Chair", later))
	turnedDown("an older mark on an official", s.SetOfficialCheckinAt(ctx, c.ID, "p1", []string{"f2"}, OfficialMissing, "Marshal", earlier))
	// With another flight to mark, that one is, and the later one keeps its own.
	must(t, s.SetOfficialCheckinAt(ctx, c.ID, "p1", []string{"f1", "f2"}, OfficialMissing, "Marshal", earlier))
	officials, err := s.OfficialCheckins(ctx, c.ID)
	must(t, err)
	if officials["f1"]["p1"].Status != OfficialMissing || officials["f2"]["p1"].Status != OfficialHere {
		t.Errorf("officials: %+v", officials)
	}

	// Flights are the other way about: the earliest Started and Finished win.
	for _, what := range []string{"start", "warm-up", "finish"} {
		must(t, s.MarkFlightAt(ctx, c.ID, "f1", what, "Chair", earlier))
		if err := s.MarkFlightAt(ctx, c.ID, "f1", what, "Marshal", later); !errors.Is(err, ErrMarkedEarlier) {
			t.Errorf("a later %s: %v", what, err)
		}
		must(t, s.MarkFlightAt(ctx, c.ID, "f1", what, "Desk", earlier.Add(-time.Minute)))
	}
	times, err := s.FlightTimes(ctx, c.ID)
	must(t, err)
	first := earlier.Add(-time.Minute)
	if f := times["f1"]; !f.Started.Equal(first) || !f.WarmUpOver.Equal(first) || !f.Finished.Equal(first) || f.Who != "Desk" {
		t.Errorf("the earliest stand: %+v", f)
	}
}
