package web

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"tariffCalculator/static"
	"tariffCalculator/views"
)

// hallScreen is a venue screen of n areas with long names and synchro pairs,
// every other one with a flight on and who's up.
func hallScreen(n int) views.ScreenPage {
	names := []string{"Siobhán McLoughlin", "Diarmuid Fitzgerald", "Aoife Carroll", "Siobhán McLoughlin & Gráinne Fitzgerald", "Jack Brown"}
	gymnasts := func() []views.FlightGymnast {
		out := make([]views.FlightGymnast, 12)
		for i := range out {
			out[i] = views.FlightGymnast{No: i + 1, Name: names[i%len(names)], Club: "Mary Immaculate"}
		}
		return out
	}
	p := views.ScreenPage{Competition: "ISTO", Published: true, At: 1, Zone: "Europe/Dublin", Time: "01:00"}
	for i := range n {
		a := views.ScreenArea{Name: fmt.Sprintf("Panel %d", i+1), Colour: i, Next: "Tumbling Intermediate Women · flight 1 of 5", NextWarmUp: "09:30", NextCompeting: "09:43", NextGymnasts: gymnasts()}
		if i%2 == 1 {
			a.Now, a.Stage, a.NowTimes, a.Gymnasts = "BUCS L7 Women · flight 1 of 5", "Competing", "Warm-up 09:00 · competing 09:10", gymnasts()
			up := func(g views.FlightGymnast) views.ScreenUpGymnast {
				return views.ScreenUpGymnast{FlightGymnast: g, Routine: "Set"}
			}
			if i == 1 {
				a.Up = &views.ScreenUp{On: up(a.Gymnasts[3]), Next: []views.ScreenUpGymnast{up(a.Gymnasts[4]), up(a.Gymnasts[5])}}
			}
		}
		p.Areas = append(p.Areas, a)
	}
	return p
}

// A synchro pair's name breaks only between the two, and reads as before.
func TestScreenPairNames(t *testing.T) {
	p := hallScreen(1)
	p.Fit()
	var b bytes.Buffer
	if err := views.Screen(p).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	name := textOf(byClass(parsePage(t, b.String()), "screen-name")[3])
	if name != "Siobhán McLoughlin & Gráinne Fitzgerald" || !strings.Contains(b.String(), `<span class="screen-half">Gráinne Fitzgerald</span>`) {
		t.Errorf("the pair's name: %q", name)
	}
}

// The venue screen fits its areas, at a TV's sizes and stood on its end: no
// name is cut off, nothing runs out of its card, a card with nothing on is all
// what's next, with its names bigger than those beside Now, and Now has a little more of the
// card than Next.
func TestScreenFitsInABrowser(t *testing.T) {
	ctx := browser(t)
	mux := http.NewServeMux()
	mux.Handle(static.Prefix, static.Handler())
	mux.HandleFunc("/screen", func(w http.ResponseWriter, r *http.Request) {
		var n int
		fmt.Sscan(r.URL.Query().Get("n"), &n)
		p := hallScreen(n)
		p.Fit()
		views.Screen(p).Render(r.Context(), w)
	})
	srv := browserServer(t, mux)
	defer srv.Close()

	// What's wrong with the screen, then the biggest names in a card all
	// Next and beside Now, and Now's height (or width) against Next's.
	const look = `(() => {
		const bad = [];
		const shown = (s) => [...document.querySelectorAll(s)].filter((e) => e.getClientRects().length);
		for (const part of shown('.screen-part')) {
			if (part.scrollHeight > part.clientHeight + 1) bad.push('a part overflows: ' + part.textContent.trim().slice(0, 30));
		}
		for (const e of shown('.screen-name, .screen-up-name, .screen-up-next-name')) {
			const part = e.closest('.screen-part').getBoundingClientRect();
			if (e.scrollWidth > e.clientWidth + 1 || e.getBoundingClientRect().right > part.right + 1) bad.push('cut: ' + e.textContent.trim());
		}
		const size = (s) => Math.max(0, ...shown(s).map((e) => parseFloat(getComputedStyle(e).fontSize)));
		const card = document.querySelectorAll('.screen-card')[1];
		let share = 0;
		if (card) {
			const [now, next] = card.querySelectorAll('.screen-part');
			const a = now.getBoundingClientRect(), b = next.getBoundingClientRect();
			share = getComputedStyle(card).display === 'grid' ? a.width / b.width : a.height / b.height;
		}
		return { bad: bad.join('; '), whole: size('.is-empty + .screen-next .screen-name'), beside: size('.screen-part:not(.is-empty) + .screen-next .screen-name'),
			share, empty: shown('.screen-part.is-empty').length,
			columns: getComputedStyle(document.querySelector('.screen-grid')).gridTemplateColumns.split(' ').length };
	})()`
	type found struct {
		Bad                  string
		Whole, Beside, Share float64
		Empty, Columns       int
	}
	for _, c := range []struct {
		width, height int64
		areas         int
		columns       int
	}{{1920, 1080, 2, 2}, {1920, 1080, 4, 4}, {1366, 768, 3, 3}, {1920, 1080, 7, 4}, {1080, 1920, 4, 2}, {1080, 1920, 3, 1}} {
		at := fmt.Sprintf("%d areas at %d×%d", c.areas, c.width, c.height)
		var f found
		step(t, ctx, at,
			chromedp.EmulateViewport(c.width, c.height),
			chromedp.Navigate(fmt.Sprintf("%s/screen?n=%d", srv.URL, c.areas)),
			poll(`document.readyState === 'complete' && !!document.querySelector('.screen-part[style], .screen-card[style], .screen-grid')`),
			chromedp.Evaluate(look, &f),
		)
		if f.Bad != "" {
			t.Errorf("%s: %s", at, f.Bad)
		}
		if f.Empty != 0 {
			t.Errorf("%s: an empty Now is shown", at)
		}
		if f.Columns != c.columns {
			t.Errorf("%s: %d across, want %d", at, f.Columns, c.columns)
		}
		if f.Beside > 0 && f.Whole <= f.Beside {
			t.Errorf("%s: names in a card all Next are %.0fpx, beside Now %.0fpx", at, f.Whole, f.Beside)
		}
		if c.areas <= 4 && c.areas > 1 && (f.Share < 1.1 || f.Share > 2) {
			t.Errorf("%s: Now is %.2f of Next, want about 1.25", at, f.Share)
		}
	}
}

// Past the names a card is sure of, the screen shows as many more as there's
// room for, at the size already chosen: nothing that was shown goes or
// shrinks, and "+N more" counts what's still left out.
func TestScreenFillsTheRoomInABrowser(t *testing.T) {
	ctx := browser(t)
	mux := http.NewServeMux()
	mux.Handle(static.Prefix, static.Handler())
	mux.HandleFunc("/screen", func(w http.ResponseWriter, r *http.Request) {
		var n int
		fmt.Sscan(r.URL.Query().Get("n"), &n)
		p := hallScreen(n)
		p.Fit()
		if r.URL.Query().Has("bare") { // without the spare names
			for i := range p.Areas {
				p.Areas[i].Spare, p.Areas[i].NextSpare = nil, nil
			}
		}
		views.Screen(p).Render(r.Context(), w)
	})
	srv := browserServer(t, mux)
	defer srv.Close()

	// Each list's names shown (their running numbers), how many "+N more"
	// says are left, and the sizes of all the text shown.
	const look = `(() => {
		const seen = (e) => e.getClientRects().length > 0;
		return {
			lists: [...document.querySelectorAll('.screen-names')].filter(seen).map((list) => {
				const more = [...list.querySelectorAll('.screen-more')].filter(seen)[0];
				return {
					shown: [...list.querySelectorAll('li:not(.screen-more)')].filter(seen).map((li) => Number(li.querySelector('.screen-no').textContent)),
					left: more ? Number(more.textContent.match(/\d+/)[0]) : 0,
				};
			}),
			sizes: [...document.querySelectorAll('.screen-main *')].filter((e) => seen(e) && !e.closest('li') && e.textContent.trim()).map((e) => e.className + ' ' + getComputedStyle(e).fontSize)
				.concat([...document.querySelectorAll('.screen-part')].map((p) => [...p.querySelectorAll('li:not(.screen-more) .screen-name')].filter(seen).map((e) => getComputedStyle(e).fontSize)[0] || '')),
			over: [...document.querySelectorAll('.screen-part')].filter((p) => seen(p) && p.scrollHeight > p.clientHeight + 1).length,
		};
	})()`
	type list struct {
		Shown []int
		Left  int
	}
	type found struct {
		Lists []list
		Sizes []string
		Over  int
	}
	const fitted = `document.readyState === 'complete' && !!document.querySelector('.screen-card[style]')`
	// counted checks every list's names are the first of its twelve, and the
	// rest are counted.
	counted := func(at string, f found) {
		if f.Over > 0 {
			t.Errorf("%s: %d parts overflow", at, f.Over)
		}
		for i, l := range f.Lists {
			for j, no := range l.Shown {
				if no != j+1 {
					t.Errorf("%s: list %d shows %v, out of order", at, i, l.Shown)
					break
				}
			}
			if len(l.Shown)+l.Left != 12 {
				t.Errorf("%s: list %d shows %d and says %d more, of 12", at, i, len(l.Shown), l.Left)
			}
		}
	}
	look1 := func(at string, width, height int64, url string) found {
		var f found
		step(t, ctx, at, chromedp.EmulateViewport(width, height), chromedp.Navigate(srv.URL+url), poll(fitted), chromedp.Evaluate(look, &f))
		counted(at, f)
		return f
	}

	// Four areas on a TV: a card that's all Next has room for all twelve.
	with := look1("4 areas", 1920, 1080, "/screen?n=4")
	bare := look1("4 areas, no spare names", 1920, 1080, "/screen?n=4&bare=1")
	if l := with.Lists[0]; len(l.Shown) != 12 || l.Left != 0 {
		t.Errorf("a card all Next shows %d and says %d more, want all 12", len(l.Shown), l.Left)
	}
	if fmt.Sprint(with.Sizes) != fmt.Sprint(bare.Sizes) {
		t.Errorf("the text's sizes changed:\n%v\nwithout the spare names:\n%v", with.Sizes, bare.Sizes)
	}
	for i := range bare.Lists {
		if len(with.Lists[i].Shown) < len(bare.Lists[i].Shown) {
			t.Errorf("list %d shows %d, fewer than the %d it did", i, len(with.Lists[i].Shown), len(bare.Lists[i].Shown))
		}
	}

	// Seven on a small one: not all fit, and the count is what's left. Then
	// the same page on a bigger screen and back, fitting afresh each time.
	small := look1("7 areas", 1366, 768, "/screen?n=7")
	smallBare := look1("7 areas, no spare names", 1366, 768, "/screen?n=7&bare=1")
	if l := small.Lists[0]; l.Left == 0 {
		t.Errorf("a card without room shows all %d", len(l.Shown))
	}
	if fmt.Sprint(small.Sizes) != fmt.Sprint(smallBare.Sizes) {
		t.Errorf("the text's sizes changed:\n%v\nwithout the spare names:\n%v", small.Sizes, smallBare.Sizes)
	}
	look1("7 areas again", 1366, 768, "/screen?n=7")
	for _, size := range [][2]int64{{1920, 1080}, {1366, 768}} {
		var f found
		at := fmt.Sprintf("7 areas, resized to %d×%d", size[0], size[1])
		step(t, ctx, at, chromedp.EmulateViewport(size[0], size[1]), chromedp.Sleep(500*time.Millisecond), chromedp.Evaluate(look, &f))
		counted(at, f)
		if size[0] == 1366 && fmt.Sprint(f.Lists) != fmt.Sprint(small.Lists) {
			t.Errorf("%s: %v, where it began with %v", at, f.Lists, small.Lists)
		}
	}
}
