package backend

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/liturgy"
)

func TestServeDefaultsAndOverrides(t *testing.T) {
	var c renderFlags
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	c.register(fs)
	if err := fs.Parse(strings.Fields("-date 2026-11-12 -julian -service matins -reader -standalone -typikon -litiya -deacon -temple nicholas -psalmody sung -lang en -lang2 de -mode kliros")); err != nil {
		t.Fatal(err)
	}
	q, _ := url.ParseQuery("reader=false&julian=0&lang=cu&lang2=&service=vespers&typikon=false&litiya=0")
	r, err := c.webRequest(q)
	if err != nil || !r.Params.Priest || r.Params.Typikon || r.Params.Litiya || r.Service != "vespers" || r.Lang != "cu" || r.Lang2 != "" {
		t.Fatalf("%+v %v", r, err)
	}
	original, err := c.webRequest(nil)
	p := original.Params
	if err != nil || original.Date == r.Date || original.Service != "matins" || original.Lang != "en" || original.Lang2 != "de" || original.Mode != "kliros" || p.Priest || !p.Standalone || !p.Typikon || !p.Litiya || !p.Deacon || p.Temple != "nicholas" || p.Psalmody != "sung" {
		t.Fatalf("%+v %v", original, err)
	}
	c.reader = false
	r, err = c.webRequest(url.Values{"reader": {""}})
	if err != nil || r.Params.Priest {
		t.Fatal("bare reader flag ignored")
	}
	if _, err = c.webRequest(url.Values{"reader": {"invalid"}}); err == nil {
		t.Fatal("accepted invalid boolean")
	}
}

func TestAccessLog(t *testing.T) {
	var buf bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&buf)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	handler := accessLog(mux)
	for uri, want := range map[string]string{"/?reader&lang=en": "200", "/missing": "404"} {
		buf.Reset()
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", uri, nil))
		if !strings.Contains(buf.String(), "GET \""+uri+"\" "+want+" ") {
			t.Fatal(buf.String())
		}
	}
}

func TestGenerationURLMatchesRender(t *testing.T) {
	var cli, defaults renderFlags
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	cli.register(fs)
	defaults.register(flag.NewFlagSet("serve", flag.ContinueOnError))
	if err := fs.Parse(strings.Fields("-date 2026-11-12 -julian -service matins -mode kliros -lang en -lang2 de -temple nicholas -psalmody sung -reader -standalone -typikon -litiya -deacon")); err != nil {
		t.Fatal(err)
	}
	want, err := cli.request()
	if err != nil {
		t.Fatal(err)
	}
	var got liturgy.Request
	handler := serviceHandler(defaults, nil, fakeRenderer{generate: func(r liturgy.Request) { got = r }})
	req := httptest.NewRequest("GET", "/?date=2026-11-12&julian&service=matins&mode=kliros&lang=en&lang2=de&temple=nicholas&psalmody=sung&reader=1&standalone=true&typikon&litiya&deacon=1", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != 200 || !reflect.DeepEqual(got, want) {
		t.Fatalf("HTTP %d: got %+v, want %+v", w.Code, got, want)
	}
}

func TestTempleCatalog(t *testing.T) {
	temples := &liturgy.Temples{List: []*liturgy.Temple{{ID: "nicholas", Title: "Николая", Date: "12-06"}}}
	w := httptest.NewRecorder()
	serviceHandler(renderFlags{}, temples, fakeRenderer{}).ServeHTTP(w, httptest.NewRequest("GET", "/temples", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"id":"nicholas"`) || !strings.Contains(w.Body.String(), `"date":"12-06"`) {
		t.Fatalf("catalog: %d %s", w.Code, w.Body.String())
	}
}

func TestListenAddress(t *testing.T) {
	for _, tc := range []struct{ addr, port, want string }{
		{"127.0.0.1:8080", "9090", "127.0.0.1:9090"},
		{"localhost:8081", "", "localhost:8081"},
		{"[::1]:8080", "65535", "[::1]:65535"},
		{":8080", "1", ":1"},
	} {
		got, err := listenAddress(tc.addr, tc.port)
		if err != nil || got != tc.want {
			t.Errorf("%+v: got %q, %v", tc, got, err)
		}
	}
	for _, port := range []string{"0", "-1", "65536", "abc"} {
		if _, err := listenAddress("127.0.0.1:8080", port); err == nil {
			t.Errorf("accepted port %q", port)
		}
	}
}

type fakeRenderer struct {
	invalid  error
	generate func(liturgy.Request)
}

func (f fakeRenderer) Validate(liturgy.Request) error { return f.invalid }

func (f fakeRenderer) Generate(_ context.Context, r liturgy.Request, w io.Writer) (*liturgy.Plan, error) {
	if f.generate != nil {
		f.generate(r)
	}
	io.WriteString(w, "ok")
	return nil, nil
}

func TestBadRequest(t *testing.T) {
	var defaults renderFlags
	defaults.register(flag.NewFlagSet("serve", flag.ContinueOnError))
	for name, tc := range map[string]struct {
		query   string
		invalid error
	}{
		"bad boolean": {query: "reader=maybe"},
		"bad date":    {query: "date=2026-13-40"},
		"rejected":    {query: "lang=xx", invalid: errors.New("unknown language \"xx\"")},
	} {
		called := false
		h := serviceHandler(defaults, nil, fakeRenderer{invalid: tc.invalid, generate: func(liturgy.Request) { called = true }})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/?"+tc.query, nil))
		if w.Code != http.StatusBadRequest || called {
			t.Errorf("%s: HTTP %d, generated %v", name, w.Code, called)
		}
		if tc.invalid != nil && !strings.Contains(w.Body.String(), "unknown language") {
			t.Errorf("%s: body %q does not explain the error", name, w.Body)
		}
	}
}

// After a signal the server finishes the request in progress before
// returning, so that the database pool is not closed under it.
func TestServeWaitsForRequests(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started, release := make(chan struct{}), make(chan struct{})
	finished := false
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		finished = true
		w.Write([]byte("done"))
	})}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- serveUntilDone(ctx, srv, ln, 5*time.Second) }()
	go func() {
		if resp, err := http.Get("http://" + ln.Addr().String() + "/"); err == nil {
			resp.Body.Close()
		}
	}()
	<-started
	cancel()
	select {
	case err := <-served:
		t.Fatalf("returned with a request in progress: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if err := <-served; err != nil || !finished {
		t.Fatalf("err %v, finished %v", err, finished)
	}
}

func TestLimitedGenerations(t *testing.T) {
	var mu sync.Mutex
	running, most := 0, 0
	g := limit(fakeRenderer{generate: func(liturgy.Request) {
		mu.Lock()
		running++
		most = max(most, running)
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		mu.Lock()
		running--
		mu.Unlock()
	}}, 2)
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() { _, _ = g.Generate(t.Context(), liturgy.Request{}, io.Discard) })
	}
	wg.Wait()
	if most != 2 {
		t.Fatalf("%d generations at once, want 2", most)
	}
	// A request whose client has gone does not wait for a slot.
	busy := limit(fakeRenderer{}, 1)
	busy.slots <- struct{}{}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := busy.Generate(ctx, liturgy.Request{}, io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
