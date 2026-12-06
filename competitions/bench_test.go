package competitions

import (
	"testing"
	"time"
)

func benchFixture() (Competition, Setup, []SchedEntry, []RotaPerson, *Staffing) {
	c := Competition{
		Name:     "Benchmark Open",
		Date:     "2027-04-02",
		Deadline: time.Date(2027, 3, 20, 23, 59, 0, 0, time.UTC),
		Levels: []Level{
			{Ref: "builtin-level:bucs-l7"},
			{Ref: "builtin-level:bucs-l6"},
			{Ref: "builtin-level:bucs-l5"},
			{Ref: "builtin-level:bucs-l4"},
			{Ref: "builtin-level:bucs-l3"},
			{Ref: "builtin-level:bucs-l2"},
		},
		Synchro:  []Level{{Ref: "builtin-level:bucs-l6"}, {Ref: "builtin-level:bucs-l4"}},
		Tumbling: []string{"Novice", "Intermediate"},
		DMT:      []string{"Novice"},
		Officials: OfficialSettings{Panels: map[string]Panel{
			Trampoline: {Chair: 1, Difficulty: 1, HD: 1, Execution: 4, Recorder: 1, Marshal: 1},
			Synchro:    {Chair: 1, Difficulty: 1, Sync: 1, Execution: 4, Recorder: 1, Marshal: 1},
			Tumbling:   {Chair: 1, Execution: 2, Recorder: 1, Marshal: 1},
			DMT:        {Chair: 1, Execution: 2, Recorder: 1, Marshal: 1},
		}},
	}
	setup := Setup{
		Days: []Day{
			{Name: "Saturday", Start: "09:00", End: "18:00"},
			{Name: "Sunday", Start: "09:00", End: "17:00"},
		},
		Areas: []Area{
			{Name: "Panel 1", Discipline: Trampoline},
			{Name: "Panel 2", Discipline: Trampoline},
			{Name: "Panel 3", Discipline: Trampoline},
			{Name: "Track", Discipline: Tumbling},
			{Name: "DMT", Discipline: DMT},
		},
		Blocks: []Block{
			{Name: "Lunch", Day: 0, Minutes: 45, From: "12:00", To: "14:00"},
			{Name: "Lunch", Day: 1, Minutes: 45, From: "12:00", To: "14:00"},
		},
		Rest: 20,
		Rules: []Rule{
			{Kind: RuleBefore, Must: true, Event: "BUCS L7", Event2: "BUCS L6"},
			{Kind: RuleApart, Must: false, Event: "BUCS L4", Event2: "BUCS L3"},
			{Kind: RuleDay, Must: true, Event: "Synchro BUCS L6", Day: 1},
		},
	}
	sc := Scenario{
		Name: "Bench",
		Entries: map[string]int{
			"BUCS L7": 40, "BUCS L6": 45, "BUCS L5": 35, "BUCS L4": 30, "BUCS L3": 25, "BUCS L2": 15,
			"Synchro BUCS L6": 12, "Synchro BUCS L4": 10,
			"Tumbling Novice": 24, "Tumbling Intermediate": 16,
			"DMT Novice": 18,
		},
		Gymnasts: 180, Clubs: 10,
		Judges:    map[string]int{Trampoline: 36, Synchro: 16, Tumbling: 10, DMT: 8},
		Chairs:    map[string]int{Trampoline: 10, Synchro: 4, Tumbling: 3, DMT: 3},
		Competing: 25, Helpers: 14,
	}
	entries, officials := c.standIns(sc, setup)
	// Add representative person rules (hours, role, off) to exercise rota rule checks.
	for i := 0; i < len(officials) && i < 12; i++ {
		switch i % 3 {
		case 0:
			setup.Rules = append(setup.Rules, Rule{Kind: RuleHours, Must: true, Person: officials[i].Key, Day: i % 2, From: "10:00", To: "16:00"})
		case 1:
			setup.Rules = append(setup.Rules, Rule{Kind: RuleOff, Must: i < 6, Person: officials[i].Key, Event: "BUCS L5"})
		case 2:
			setup.Rules = append(setup.Rules, Rule{Kind: RuleRole, Must: false, Person: officials[i].Key, Role: RoleChair, Event: "BUCS L2"})
		}
	}
	staff := &Staffing{Need: map[string]int{}, Judges: map[string][]string{}}
	for _, d := range c.Disciplines() {
		staff.Need[d] = c.Officials.Panel(d).Judges()
	}
	for _, o := range officials {
		for ev, ok := range o.Judge {
			if ok {
				staff.Judges[ev] = append(staff.Judges[ev], o.Key)
			}
		}
	}
	return c, setup, entries, officials, staff
}

func BenchmarkPlanStaffed(b *testing.B) {
	c, setup, entries, _, staff := benchFixture()
	events, _ := c.eventDisciplines()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		PlanStaffed(entries, events, setup, staff, 1)
	}
}

func BenchmarkRota(b *testing.B) {
	c, setup, entries, officials, staff := benchFixture()
	events, _ := c.eventDisciplines()
	base := PlanStaffed(entries, events, setup, staff, 1)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		s := base
		s.Flights = append([]ScheduledFlight(nil), base.Flights...)
		s.Blocks = append([]ScheduledBlock(nil), base.Blocks...)
		s.Rota(entries, officials, c.Officials, 1)
	}
}
