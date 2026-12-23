package web

import (
	"bytes"
	"cmp"
	"html"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"tariffCalculator/demo"
)

// The pictures in the guide (knowledge/guide/pictures), taken from the
// sandbox's made-up people. Take them again when a page in one has changed:
//
//	GUIDE_PICTURES=1 go test ./web -run TestGuidePictures
func TestGuidePictures(t *testing.T) {
	if os.Getenv("GUIDE_PICTURES") == "" {
		t.Skip("set GUIDE_PICTURES=1 to take the guide's pictures again")
	}
	s := newTestServer(t, inSandbox())
	s.p.sandbox.size = demo.Size{Clubs: 8, Voluntaries: 4, Tries: 10000}
	l, open, day := sandboxCopy(t, s)

	// Someone new to the club, who hasn't entered yet.
	join := regexp.MustCompile(`/clubs/join/[\w-]+`).FindString(do(t, s.h, http.MethodGet, l.CompSec.Link+"/members", nil).Body.String())
	member, _, _ := strings.Cut(redirected(t, s.h, join, url.Values{"name": {"Aoife Byrne"}}), "?")
	opens := regexp.MustCompile(`href="([^"]+)">Open Panel 1`).FindStringSubmatch(do(t, s.h, http.MethodGet, l.Marshal+"/day", nil).Body.String())
	if opens == nil {
		t.Fatal("no Panel 1 on the day")
	}
	area := html.UnescapeString(opens[1])

	ctx := browser(t)
	srv := browserServer(t, s.h)
	defer srv.Close()
	step(t, ctx, "a routine in the builder",
		chromedp.Navigate(srv.URL+"/privacy"),
		chromedp.Evaluate("localStorage.setItem('trampolineRoutines', `"+pictureRoutine+"`)", nil),
	)
	const phone, laptop = 390, 1100
	for _, pic := range []struct {
		name, path    string
		width, height int64
		before        string // run on the page first
	}{
		{"builder", "/", phone, 760, `document.querySelector('.builder-routine').scrollIntoView();`},
		{"enter", member + "/competitions/" + open.ID, phone, 560, ""},
		{"entered", l.Member.Link + "/competitions/" + open.ID, phone, 700, `document.querySelector('main details:not([open]) > summary')?.click();`},
		{"coach", l.Coach.Link, phone, 560, `[...document.querySelectorAll('a')].find((a) => a.textContent.startsWith('Sign off the')).closest('.box').scrollIntoView();`},
		{"club", l.CompSec.Link + "/competitions/" + open.ID, phone, 640, ""},
		{"organiser", l.Open.Organiser, laptop, 640, ""},
		{"timetable", l.Day.Organiser + "/timetable", laptop, 640, ""},
		{"day", area, phone, 720, `[...document.querySelectorAll('h2, h3')].find((h) => h.textContent.trim().startsWith('Panel 1')).scrollIntoView();`},
		{"screen", l.Screen, laptop, 620, ""},
		{"my-day", l.Member.Link + "/competitions/" + day.ID + "/day", phone, 640, ""},
	} {
		var shot []byte
		step(t, ctx, pic.name,
			chromedp.EmulateViewport(pic.width, pic.height, chromedp.EmulateScale(1.5)),
			chromedp.Navigate(srv.URL+pic.path),
			chromedp.Sleep(600*time.Millisecond),
			chromedp.Evaluate(tidyForPicture+pic.before, nil),
			chromedp.Sleep(300*time.Millisecond),
			chromedp.CaptureScreenshot(&shot),
		)
		savePicture(t, pic.name, shot)
	}
}

// pictureRoutine is the routine in the builder's picture: a voluntary for
// BUCS L3.
const pictureRoutine = `{"current":"r1","routines":[{"id":"r1","name":"My voluntary","requirements":"builtin:bucs-l3-second","skills":[
	{"rotation":4,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Tuck","backward":true},
	{"rotation":0,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Straddle"},
	{"rotation":4,"twist_distribution":[1],"takeoff_position":"Feet","shape":"Tuck"},
	{"rotation":0,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Tuck"},
	{"rotation":4,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Pike","backward":true},
	{"rotation":4,"twist_distribution":[1],"takeoff_position":"Feet","shape":"Pike"},
	{"rotation":0,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Pike"},
	{"rotation":4,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Straight","backward":true},
	{"rotation":0,"twist_distribution":[1],"takeoff_position":"Feet","shape":"Straight"},
	{"rotation":4,"twist_distribution":[0],"takeoff_position":"Feet","shape":"Pike"}]}]}`

// tidyForPicture leaves out what's only the sandbox's (its banner, the name
// of its competitions) and the Feedback tab.
const tidyForPicture = `(() => {
	document.head.insertAdjacentHTML('beforeend', '<style>.sandbox-banner, .site-feedback { display: none !important; }</style>');
	const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
	while (walk.nextNode()) { walk.currentNode.data = walk.currentNode.data.replace(/ISTO \(sandbox\): (entries open|on the day)/g, 'Student Open 2027'); }
})();`

// savePicture keeps a picture in its 256 commonest colours, a third of the
// size.
func savePicture(t *testing.T, name string, shot []byte) {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(shot))
	if err != nil {
		t.Fatal(err)
	}
	count := map[color.RGBA]int{}
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			count[color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)]++
		}
	}
	commonest := slices.SortedFunc(maps.Keys(count), func(a, b color.RGBA) int { return cmp.Compare(count[b], count[a]) })
	var colours color.Palette
	for _, c := range commonest[:min(len(commonest), 256)] {
		colours = append(colours, c)
	}
	small := image.NewPaletted(img.Bounds(), colours)
	draw.Draw(small, small.Bounds(), img, image.Point{}, draw.Src)
	var out bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&out, small); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("..", "knowledge", "guide", "pictures")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".png"), out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}
