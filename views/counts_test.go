package views

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// Every list's count says one of its thing: "1 entry", "0 of 1 person",
// whatever noun a page gives it.
func TestListCountOfOne(t *testing.T) {
	nouns := 0
	files, _ := filepath.Glob("../web/*.go")
	templates, _ := filepath.Glob("*.templ")
	for _, f := range append(files, templates...) {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`(?:Noun: |Tools\.Noun = .*?, )"([a-z]+)"`).FindAllStringSubmatch(string(src), -1) {
			nouns++
			if listOne(m[1]) == m[1] {
				t.Errorf("%s: a list of %q has no word for one: add it to listOnes", f, m[1])
			}
		}
	}
	if nouns < 10 {
		t.Errorf("found only %d lists", nouns)
	}
	for _, c := range []struct {
		t    ListTools
		want string
	}{
		{ListTools{Noun: "entries", Total: 1, Shown: 1}, "1 entry"},
		{ListTools{Noun: "people", Total: 1, Form: true}, "0 of 1 person"},
		{ListTools{Noun: "entries", Total: 2, Shown: 1, Form: true}, "1 of 2 entries"},
		{ListTools{Noun: "names", Total: 0}, "0 names"},
	} {
		if got := listCount(c.t); got != c.want {
			t.Errorf("%q, not %q", got, c.want)
		}
	}
}

// A day's room is what's left after its last flight, or how far past the
// day's end that runs, not a minus number.
func TestFreeWord(t *testing.T) {
	for minutes, want := range map[int]string{45: "45 min free after flights", 0: "0 min free after flights", 335: "5h 35m free after flights", -5: "5 min past the day's end", -65: "1h 05m past the day's end"} {
		if got := freeWord(minutes); got != want {
			t.Errorf("%d: %q, want %q", minutes, got, want)
		}
	}
}
