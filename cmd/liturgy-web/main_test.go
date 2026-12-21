package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestWebsite(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/temples" {
			w.Write([]byte("[]"))
			return
		}
		if r.URL.RequestURI() != "/?service=matins&typikon" || r.Header.Get("Cookie") != "" {
			t.Errorf("unexpected request %s", r.URL)
		}
		w.Write([]byte("rendered"))
	}))
	defer backend.Close()
	u, _ := url.Parse(backend.URL)
	handler := website(u)
	check := func(path string, status int, body string) {
		t.Helper()
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Cookie", "session=test")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != status || !strings.Contains(w.Body.String(), body) || strings.Contains(w.Body.String(), u.Host) {
			t.Fatalf("%s: %d %q", path, w.Code, w.Body.String())
		}
	}
	check("/", 200, `src="/app.js?v=6"`)
	check("/", 200, `action="/render"`)
	check("/locale.js?v=6", 200, "uiLocale")
	check("/temples", 200, "[]")
	check("/fonts/HirmUcs8.woff", 200, "wOFF")
	check("/fonts/IrmUcs.woff", 200, "wOFF")
	check("/fonts/knijitsa.woff", 200, "wOFF")
	check("/app.js?v=6", 200, "document.cookie")
	check("/render?service=matins&typikon", 200, "rendered")
	backend.Close()
	check("/render", 502, "временно недоступен")
}
