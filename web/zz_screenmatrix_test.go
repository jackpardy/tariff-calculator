package web

// Temporary: not to be committed. Screenshots and sizes of the venue screen.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"tariffCalculator/static"
	"tariffCalculator/views"
)

func TestZZScreenMatrix(t *testing.T) {
	out := os.Getenv("SCREEN_OUT")
	if out == "" {
		t.Skip("no SCREEN_OUT")
	}
	mux := http.NewServeMux()
	mux.Handle(static.Prefix, static.Handler())
	mux.HandleFunc("/screen", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var n int
		fmt.Sscan(q.Get("n"), &n)
		p := fitPage(n, q.Get("notice") == "1", q.Get("kind"))
		p.Fit()
		views.Screen(p).Render(r.Context(), w)
	})
	srv := browserServer(t, mux)
	defer srv.Close()
	ctx := browser(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Minute)
	defer cancel()
	res := map[string]map[string]float64{}
	for _, size := range [][2]int64{{1920, 1080}, {1366, 768}, {3840, 2160}, {1080, 1920}} {
		for _, kind := range []string{"mixed", "running", "demo"} {
			for n := 1; n <= 7; n++ {
				for _, notice := range []string{"0", "1"} {
					key := fmt.Sprintf("%dx%d-%s-%d-n%s", size[0], size[1], kind, n, notice)
					var m map[string]float64
					var png []byte
					if err := chromedp.Run(ctx,
						chromedp.EmulateViewport(size[0], size[1]),
						chromedp.Navigate(fmt.Sprintf("%s/screen?n=%d&notice=%s&kind=%s", srv.URL, n, notice, kind)),
						chromedp.WaitVisible(".screen-main", chromedp.ByQuery),
						chromedp.Sleep(150*time.Millisecond),
						chromedp.Evaluate(measureScreen, &m),
						chromedp.CaptureScreenshot(&png),
					); err != nil {
						t.Fatal(key, err)
					}
					res[key] = m
					os.WriteFile(filepath.Join(out, key+".png"), png, 0o644)
				}
			}
		}
	}
	b, _ := json.MarshalIndent(res, "", " ")
	os.WriteFile(filepath.Join(out, "sizes.json"), b, 0o644)
}

// measureScreen: the smallest size of each kind of text, and what's wrong.
const measureScreen = `(() => {
  const out = {};
  const px = (e) => parseFloat(getComputedStyle(e).fontSize);
  for (const [k, sel] of Object.entries({area:'.screen-area', late:'.screen-late', label:'.screen-label', flight:'.screen-flight', sub:'.screen-sub', name:'.screen-names .screen-name', club:'.screen-names .screen-club', more:'.screen-more', no:'.screen-no', upname:'.screen-up-name', updetail:'.screen-up-detail', upnext:'.screen-up-next-name', title:'.screen-title', notice:'.screen-notice'})) {
    const es = [...document.querySelectorAll(sel)].filter((e) => e.getClientRects().length);
    if (es.length) { out[k] = Math.min(...es.map(px)); out['max_'+k] = Math.max(...es.map(px)); }
  }
  let over = 0, cutName = 0, cutUp = 0, shown = 0, clipped = 0;
  for (const part of document.querySelectorAll('.screen-part')) {
    if (part.scrollHeight > part.clientHeight + 1) over++;
    const pr = part.getBoundingClientRect();
    for (const e of part.querySelectorAll('.screen-name, .screen-up-name, .screen-up-next-name, .screen-flight, .screen-label, .screen-more, .screen-up-detail')) {
      if (!e.getClientRects().length) continue;
      const r = e.getBoundingClientRect();
      if (r.right > pr.right + 1 || r.bottom > pr.bottom + 1 || r.left < pr.left - 1) { clipped++; if (e.matches('.screen-name, .screen-up-next-name')) cutName++; }
    }
    shown += [...part.querySelectorAll('.screen-names li:not(.screen-more)')].filter((li) => li.getClientRects().length).length;
  }
  out.overflow = over; out.cutName = cutName; out.clipped = clipped; out.shown = shown;
  out.scrollW = document.documentElement.scrollWidth; out.scrollH = document.documentElement.scrollHeight;
  return out;
})()`
