package backend

import (
	"bytes"
	"context"
	"flag"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/liturgy"
)

func TestServeDefaultsAndOverrides(t *testing.T) {
	var c renderFlags
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	c.register(fs)
	if err := fs.Parse(strings.Fields("-date 2026-11-12 -julian -service matins -reader -standalone -typikon -deacon -temple nicholas -psalmody sung -lang en -lang2 de -mode kliros")); err != nil {
		t.Fatal(err)
	}
	q, _ := url.ParseQuery("reader=false&julian=0&lang=cu&lang2=&service=vespers&typikon=false")
	r, err := c.webRequest(q)
	if err != nil || !r.Params.Priest || r.Params.Typikon || r.Service != "vespers" || r.Lang != "cu" || r.Lang2 != "" {
		t.Fatalf("%+v %v", r, err)
	}
	original, err := c.webRequest(nil)
	p := original.Params
	if err != nil || original.Date == r.Date || original.Service != "matins" || original.Lang != "en" || original.Lang2 != "de" || original.Mode != "kliros" || p.Priest || !p.Standalone || !p.Typikon || !p.Deacon || p.Temple != "nicholas" || p.Psalmody != "sung" {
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
	if err := fs.Parse(strings.Fields("-date 2026-11-12 -julian -service matins -mode kliros -lang en -lang2 de -temple nicholas -psalmody sung -reader -standalone -typikon -deacon")); err != nil {
		t.Fatal(err)
	}
	want, err := cli.request()
	if err != nil {
		t.Fatal(err)
	}
	var got liturgy.Request
	handler := serviceHandler(defaults, nil, func(_ context.Context, r liturgy.Request, _ io.Writer) (*liturgy.Plan, error) {
		got = r
		return nil, nil
	})
	req := httptest.NewRequest("GET", "/?date=2026-11-12&julian&service=matins&mode=kliros&lang=en&lang2=de&temple=nicholas&psalmody=sung&reader=1&standalone=true&typikon&deacon=1", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != 200 || !reflect.DeepEqual(got, want) {
		t.Fatalf("HTTP %d: got %+v, want %+v", w.Code, got, want)
	}
}

func TestTempleCatalog(t *testing.T) {
	temples := &liturgy.Temples{List: []*liturgy.Temple{{ID: "nicholas", Title: "Николая", Date: "12-06"}}}
	w := httptest.NewRecorder()
	serviceHandler(renderFlags{}, temples, nil).ServeHTTP(w, httptest.NewRequest("GET", "/temples", nil))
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
