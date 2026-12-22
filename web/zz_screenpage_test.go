package web

import (
	"fmt"

	"tariffCalculator/views"
)

// fitPage is a venue screen of n areas, for trying how it fits.
func fitPage(n int, notice bool, kind string) views.ScreenPage {
	long := []string{"Siobhán McLoughlin", "Diarmuid Fitzgerald", "Aoife Carroll", "Siobhán McLoughlin & Gráinne Fitzgerald", "Pádraig McLoughlin & Diarmuid Fitzgerald", "Jack Brown"}
	demo := []string{"Jack Brown", "Adam O'Neill", "Luke Lynch", "Colm Walsh", "Aaron Campbell", "Sinéad McLoughlin", "Darragh Callaghan", "Aisling Callaghan"}
	clubs := []string{"Trinity", "Mary Immaculate", "UCD", "TUS Athlone", "Strathclyde"}
	names := long
	if kind == "demo" {
		names = demo
	}
	gymnasts := func(k int) []views.FlightGymnast {
		var out []views.FlightGymnast
		for i := range k {
			out = append(out, views.FlightGymnast{No: i + 1, Name: names[i%len(names)], Club: clubs[i%len(clubs)]})
		}
		return out
	}
	p := views.ScreenPage{Competition: "ISTO 2027 (demo)", Day: "Friday", Time: "10:42", At: 1, Zone: "Europe/Dublin", Published: true}
	if notice {
		p.Notices = []string{"Lunch is extended by 15 minutes on every panel. Afternoon flights start at 14:00."}
	}
	areas := []string{"Panel 1", "Track 1", "DMT 1", "Panel 2", "Panel 3", "Panel 4", "Panel 5"}
	for i := range n {
		a := views.ScreenArea{Name: areas[i], Colour: i, Next: fmt.Sprintf("Tumbling Intermediate Women · flight %d of 5", i+1), NextWarmUp: "09:30", NextCompeting: "09:43", NextGymnasts: gymnasts(12), Late: "Running 15 min late", Behind: true}
		running := kind == "running" || i%2 == 1
		if running {
			a.Now, a.Stage, a.NowTimes = "BUCS L7 Women · flight 1 of 5", "Competing", "Warm-up 09:30 · competing 09:40 · finishes about 10:30"
			a.Gymnasts = gymnasts(12)
			if i%4 != 3 {
				on := gymnasts(4)
				up := func(no int, name, club, routine string) views.ScreenUpGymnast {
					return views.ScreenUpGymnast{FlightGymnast: views.FlightGymnast{No: no, Name: name, Club: club}, Routine: routine}
				}
				a.Up = &views.ScreenUp{On: up(4, on[3].Name, "Mary Immaculate", "Voluntary"), Next: []views.ScreenUpGymnast{up(5, on[1].Name, "UCD", "Voluntary"), up(6, on[0].Name, "TUS Athlone", "Set")}}
			}
		}
		p.Areas = append(p.Areas, a)
	}
	return p
}
