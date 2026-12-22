package web

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

// rowPlace is where a check-in row and its buttons are on the screen.
type rowPlace struct {
	Height float64
	Here   []float64 // left, top, width, height
	Out    []float64 // Scratched or Missing
}

func (a rowPlace) same(b rowPlace) bool {
	return a.Height == b.Height && slices.Equal(a.Here, b.Here) && slices.Equal(a.Out, b.Out)
}

// inRow selects something in the check-in row of the gymnast named.
func inRow(name, what string) string {
	return fmt.Sprintf(`.comp-mark-row[data-name=%q] %s`, name, what)
}

// js finds an element by its selector, in the page.
func js(selector string) string {
	return fmt.Sprintf(`document.querySelector(%q)`, selector)
}

// rowAt reads the place of the check-in row of the gymnast named.
func rowAt(name string, at *rowPlace) chromedp.Action {
	return chromedp.Evaluate(fmt.Sprintf(`(() => {
		const row = %s;
		const rect = (v) => { const r = row.querySelector('button[value="' + v + '"]').getBoundingClientRect(); return [r.left, r.top, r.width, r.height].map(Math.round); };
		return { Height: Math.round(row.getBoundingClientRect().height), Here: rect('here'), Out: rect('scratched') };
	})()`, js(inRow(name, ""))), at)
}

// tapTwice taps the same spot twice in quick succession, as a thumb does.
func tapTwice(at rowPlace) []chromedp.Action {
	x, y := at.Here[0]+at.Here[2]/2, at.Here[1]+at.Here[3]/2
	return []chromedp.Action{chromedp.MouseClickXY(x, y), chromedp.MouseClickXY(x, y)}
}

// A second tap on Here leaves the gymnast here (it once scratched them, as
// the buttons changed places), on a phone, with a signal and without; and
// each row keeps its height and its two buttons their places in every state.
func TestSecondTapOnHereInABrowser(t *testing.T) {
	ctx := browser(t)
	h, clock := competitionServerAt(t, dayBefore)
	admin := created(t, h, newCompetition())
	const long = "Alexandra-Marguerite O'Shaughnessy-Fitzgerald"
	publishedWith(t, h, admin, "Ann", "Bea", long)
	clock.set(onTheDay(10, 0)) // the warm-up has begun: Notify is offered too
	srv := browserServer(t, h)
	defer srv.Close()
	day := admin + "/day?day=0"
	state := func(name string) string { return panelOne(t, h, day).Flights[0].Gymnasts[name] }
	minute := 0
	sent := poll(`!document.querySelector('[data-tap-waiting]')`)

	for _, width := range []int64{320, 375} {
		for _, name := range []string{"Ann", long} {
			var before, after rowPlace
			var wide bool
			step(t, ctx, "opening the page",
				chromedp.EmulateViewport(width, 667),
				chromedp.Navigate(srv.URL+day+"&area=Panel+1"),
				chromedp.WaitVisible(`#day-areas`, chromedp.ByQuery),
				chromedp.Evaluate(js(inRow(name, ""))+`.scrollIntoView({block: 'center'})`, nil),
				chromedp.Evaluate(`document.documentElement.scrollWidth > window.innerWidth`, &wide),
				rowAt(name, &before),
			)
			if wide {
				t.Errorf("%d px: the page scrolls sideways", width)
			}
			step(t, ctx, "tapping Here twice", tapTwice(before)...)
			step(t, ctx, "waiting for the taps to be sent", poll(js(inRow(name, `button[value="here"][aria-pressed="true"]`))+` !== null`), sent, rowAt(name, &after))
			if got := state(name); got != "here" {
				t.Errorf("%d px: %s is %q after two taps on Here", width, name, got)
			}
			if !after.same(before) {
				t.Errorf("%d px: %s's row or buttons moved: %+v then %+v", width, name, before, after)
			}
			// Straight from Here to Scratched is one tap, and back. (The latest
			// tap wins, so the stopped clock moves on between them.)
			for _, v := range []string{"scratched", "here"} {
				minute++
				clock.set(onTheDay(10, minute))
				var now rowPlace
				step(t, ctx, "tapping "+v,
					chromedp.Click(inRow(name, `button[value="`+v+`"]`), chromedp.ByQuery),
					poll(js(inRow(name, `button[value="`+v+`"]`))+`.type === 'button'`), sent,
					rowAt(name, &now),
				)
				if got := state(name); got != v || !now.same(before) {
					t.Errorf("%d px: %s is %q, want %q, and its row the same: %+v then %+v", width, name, got, v, before, now)
				}
			}
			var none rowPlace
			minute++
			clock.set(onTheDay(10, minute))
			step(t, ctx, "tapping Undo",
				chromedp.Click(inRow(name, `.comp-mark-undo`), chromedp.ByQuery),
				poll(js(inRow(name, `.comp-mark-undo`))+`.hidden`), sent,
				rowAt(name, &none),
			)
			if got := state(name); got != "" || !none.same(before) {
				t.Errorf("%d px: %s is %q after Undo, its row the same: %+v then %+v", width, name, got, before, none)
			}
		}
	}

	// Without a signal: the row is drawn in the same places before the server
	// has it, one tap is kept, and nothing jumps when it's sent.
	var before, waiting, after rowPlace
	var kept int
	step(t, ctx, "opening the page and losing the signal",
		chromedp.EmulateViewport(375, 667),
		chromedp.Navigate(srv.URL+day+"&area=Panel+1"),
		chromedp.WaitVisible(`#day-areas`, chromedp.ByQuery),
		chromedp.Evaluate(js(inRow("Bea", ""))+`.scrollIntoView({block: 'center'})`, nil),
		rowAt("Bea", &before),
		network.Enable(),
		network.EmulateNetworkConditions(true, 0, -1, -1),
	)
	step(t, ctx, "tapping Here twice without signal", tapTwice(before)...)
	step(t, ctx, "reading the row waiting",
		chromedp.WaitVisible(`#day-taps`, chromedp.ByQuery),
		rowAt("Bea", &waiting),
		chromedp.Evaluate(`JSON.parse(localStorage.getItem('trampolineTaps') || '[]').length`, &kept),
	)
	if kept != 1 || !waiting.same(before) {
		t.Errorf("one tap kept (%d), drawn in place: %+v then %+v", kept, before, waiting)
	}
	step(t, ctx, "the signal coming back",
		network.EmulateNetworkConditions(false, 0, -1, -1),
		chromedp.WaitNotVisible(`#day-taps`, chromedp.ByQuery),
		sent,
		rowAt("Bea", &after),
	)
	if state("Bea") != "here" || !after.same(before) {
		t.Errorf("sent, and nothing moved: %q, %+v then %+v", state("Bea"), before, after)
	}
	if rec := do(t, h, http.MethodGet, admin+"/history", nil); !historyHas(t, h, admin, "Organiser", "Checked in: Bea (BUCS L3)") {
		t.Errorf("Bea's check-in is in the history: %d", rec.Code)
	}
}
