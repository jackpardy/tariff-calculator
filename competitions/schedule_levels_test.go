package competitions

import (
	"slices"
	"testing"
)

func TestScheduleFollowsLevels(t *testing.T) {
	s := Schedule{
		Setup:    Setup{Rules: []Rule{{Kind: RuleRole, Event: "Club novice"}}},
		Flights:  []ScheduledFlight{{Flight: Flight{Event: "Club novice"}}, {Flight: Flight{Event: "BUCS L5"}}, {Flight: Flight{Event: "BUCS L5"}}},
		Unplaced: []ScheduledFlight{{Flight: Flight{Event: "Club novice"}}},
	}
	s.FollowLevels(LevelChange{Renamed: [][2]string{{"Club novice", "Club starter"}}})
	if s.Flights[0].Event != "Club starter" || s.Unplaced[0].Event != "Club starter" || s.Setup.Rules[0].Event != "Club starter" || s.Flights[1].Event != "BUCS L5" {
		t.Errorf("a rename follows into flights, unplaced flights and rules: %+v", s)
	}
	if got := s.NotOffered(); got != nil {
		t.Errorf("until told what's offered, everything is: %v", got)
	}
	s.SetOffered([]string{"Club starter"})
	want := []string{"2 flights are for BUCS L5, which is no longer offered: move or remove its entries, then plan again"}
	if got := s.NotOffered(); !slices.Equal(got, want) {
		t.Errorf("flights of a level taken away: %v", got)
	}
	if got := s.NotOfferedNote(); got != " The timetable has 2 flights for BUCS L5: move or remove the entries, then plan again." {
		t.Errorf("the notice's note: %q", got)
	}
}
