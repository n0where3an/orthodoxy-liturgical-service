// Command liturgy-web serves the selection form and requests HTML from the backend.
package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

//go:embed static
var assets embed.FS

func website(backend *url.URL) http.Handler {
	mux := http.NewServeMux()
	files, err := fs.Sub(assets, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /", http.FileServer(http.FS(files)))
	proxy := &httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			if p.In.URL.Path == "/render" {
				p.Out.URL.Path = "/"
			}
			p.Out.URL.RawPath = ""
			p.SetURL(backend)
			p.Out.Header.Del("Cookie")
			p.Out.Header.Del("Authorization")
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("render: %v", err)
			http.Error(w, "Сервис временно недоступен. Попробуйте позже.", http.StatusBadGateway)
		},
	}
	mux.Handle("GET /render", proxy)
	mux.Handle("GET /temples", proxy)
	return mux
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8081", "website listen address")
	target := flag.String("backend", "http://127.0.0.1:8080", "renderer base URL")
	flag.Parse()
	u, err := url.Parse(*target)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		log.Fatal("invalid backend URL")
	}
	server := http.Server{Addr: *addr, Handler: website(u), ReadHeaderTimeout: 10 * time.Second}
	log.Printf("listening on http://%s/", *addr)
	log.Fatal(server.ListenAndServe())
}
