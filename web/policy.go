package web

import (
	"net/http"
	"strings"
)

// Secret links are kept in the browser (localStorage), so a script put into
// any page could read them; every page is sent with a policy that keeps it
// to this site.

// pagePolicy is how the app's pages are shown: nothing loads from, or is
// sent to, anywhere but the app itself, and no other site frames them.
// Pictures may be data: too, or blob: (the picture of the screen shown
// before feedback is sent). The app's own scripts stay as they are: inline,
// and Alpine's need eval.
const pagePolicy = "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'"

// policyWriter gives an HTML page pagePolicy, unless its handler set a
// policy of its own. A response with no type yet is taken for a page: the
// templates don't set one.
type policyWriter struct {
	http.ResponseWriter
	decided bool
}

func (w *policyWriter) decide() {
	if w.decided {
		return
	}
	w.decided = true
	h := w.Header()
	if t := h.Get("Content-Type"); h.Get("Content-Security-Policy") == "" && (t == "" || strings.HasPrefix(t, "text/html")) {
		h.Set("Content-Security-Policy", pagePolicy)
	}
}

func (w *policyWriter) WriteHeader(status int) {
	// An interim response isn't the page; 204 and 304 have no page.
	if status >= http.StatusOK && status != http.StatusNoContent && status != http.StatusNotModified {
		w.decide()
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *policyWriter) Write(b []byte) (int, error) {
	w.decide()
	return w.ResponseWriter.Write(b)
}

// Flush sends what's written so far, as the writer underneath would.
func (w *policyWriter) Flush() {
	w.decide()
	http.NewResponseController(w.ResponseWriter).Flush()
}

// Unwrap lets http.ResponseController reach the writer underneath.
func (w *policyWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
