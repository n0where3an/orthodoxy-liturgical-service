package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/cli"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/db"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/liturgy"
)

type commonFlags struct {
	date, service, data string
	julian, reader      bool
	standalone, typikon bool
	litiya              bool
	deacon              bool
	temple              string
	psalmody            string
}

func (c *commonFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&c.date, "date", time.Now().Format("2006-01-02"), "date YYYY-MM-DD (civil unless -julian)")
	fs.BoolVar(&c.julian, "julian", false, "-date is a Julian (old style) date")
	fs.StringVar(&c.service, "service", "ninth_hour", "service: liturgy, matins, vespers, compline, midnight_office, first_hour, third_hour, sixth_hour, ninth_hour, typika, mark_chapters, mark_chapters_all")
	fs.StringVar(&c.data, "data", cli.DataPath("data"), "data directory (templates, rules, i18n)")
	fs.BoolVar(&c.reader, "reader", false, "reader's order, without a priest")
	fs.BoolVar(&c.standalone, "standalone", false, "serve the hour on its own: usual beginning and dismissal")
	fs.BoolVar(&c.typikon, "typikon", false, "follow the Typikon where parish practice differs")
	fs.BoolVar(&c.litiya, "litiya", false, "sing the litiya where the Menaion leaves it to the superior's choice (the service becomes a vigil)")
	fs.BoolVar(&c.deacon, "deacon", false, "served with a deacon")
	fs.StringVar(&c.temple, "temple", "", "dedication of the church: an id from 'liturgy-admin temples', or me.MM.DD")
	fs.StringVar(&c.psalmody, "psalmody", "short", "psalm verses before the stichera where the beginning is sung: short, sung, read")
}

func (c *commonFlags) params() liturgy.Params {
	return liturgy.Params{Priest: !c.reader, Standalone: c.standalone, Typikon: c.typikon, Litiya: c.litiya, Deacon: c.deacon, Temple: c.temple,
		Psalmody: c.psalmody}
}

func parseDate(s string, julian bool) (calendar.JDate, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return calendar.JDate{}, fmt.Errorf("bad date %q: %w", s, err)
	}
	if julian {
		return calendar.NewJDate(t.Year(), t.Month(), t.Day())
	}
	return calendar.FromCivil(t.Year(), t.Month(), t.Day())
}

func newGenerator(ctx context.Context, dataDir string) (*liturgy.Generator, func(), error) {
	pool, err := db.Open(ctx)
	if err != nil {
		return nil, nil, err
	}
	rules, err := liturgy.LoadRules(dataDir)
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	feasts, err := liturgy.LoadFeasts(dataDir)
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	temples, err := liturgy.LoadTemples(dataDir)
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	katavasia, err := liturgy.LoadKatavasia(dataDir)
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	st := &corpus.Store{Pool: pool}
	return &liturgy.Generator{
		DataDir: dataDir,
		Planner: &liturgy.Planner{Rules: rules, Feasts: feasts, Temples: temples, Katavasia: katavasia, Menaion: st},
		Texts:   st,
	}, pool.Close, nil
}

func Plan(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("plan", flag.ExitOnError)
	var c commonFlags
	c.register(fs)
	fs.Parse(args)
	d, err := parseDate(c.date, c.julian)
	if err != nil {
		return err
	}
	g, closeFn, err := newGenerator(ctx, c.data)
	if err != nil {
		return err
	}
	defer closeFn()
	plan, err := g.Planner.Plan(ctx, d, c.service, c.params())
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(plan)
}

type renderFlags struct {
	commonFlags
	mode, lang, lang2 string
}

func (c *renderFlags) register(fs *flag.FlagSet) {
	c.commonFlags.register(fs)
	fs.StringVar(&c.mode, "mode", "laity", "display mode: laity | kliros | seminarian")
	fs.StringVar(&c.lang, "lang", "cu", "language (cu, cu-civil, en, de)")
	fs.StringVar(&c.lang2, "lang2", "", "second language for parallel output")
}

func (c renderFlags) request() (liturgy.Request, error) {
	d, err := parseDate(c.date, c.julian)
	if err != nil {
		return liturgy.Request{}, err
	}
	return liturgy.Request{Date: d, Service: c.service, Lang: c.lang, Lang2: c.lang2, Mode: c.mode, Params: c.params()}, nil
}

func Render(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("render", flag.ExitOnError)
	var c renderFlags
	c.register(fs)
	out := fs.String("o", "", "output file (default stdout)")
	fs.Parse(args)
	req, err := c.request()
	if err != nil {
		return err
	}
	g, closeFn, err := newGenerator(ctx, c.data)
	if err != nil {
		return err
	}
	defer closeFn()
	if err := g.Validate(req); err != nil {
		return err
	}
	var buf bytes.Buffer
	_, err = g.Generate(ctx, req, &buf)
	if err != nil {
		return err
	}
	if *out == "" {
		_, err = os.Stdout.Write(buf.Bytes())
		return err
	}
	return os.WriteFile(*out, buf.Bytes(), 0o644)
}

func (c renderFlags) webRequest(q url.Values) (liturgy.Request, error) {
	for name, target := range map[string]*string{
		"date": &c.date, "service": &c.service, "lang": &c.lang, "lang2": &c.lang2,
		"mode": &c.mode, "temple": &c.temple, "psalmody": &c.psalmody,
	} {
		if q.Has(name) {
			*target = q.Get(name)
		}
	}
	if c.date == "" {
		c.date = time.Now().Format("2006-01-02")
	}
	if c.service == "" {
		c.service = "ninth_hour"
	}
	if c.lang == "" {
		c.lang = "cu"
	}
	for name, target := range map[string]*bool{
		"julian": &c.julian, "reader": &c.reader, "standalone": &c.standalone, "typikon": &c.typikon, "litiya": &c.litiya, "deacon": &c.deacon,
	} {
		if !q.Has(name) {
			continue
		}
		value := q.Get(name)
		if value == "" {
			*target = true
			continue
		}
		enabled, err := strconv.ParseBool(value)
		if err != nil {
			return liturgy.Request{}, fmt.Errorf("invalid boolean parameter %s", name)
		}
		*target = enabled
	}
	return c.request()
}

type loggedResponse struct {
	http.ResponseWriter
	status int
}

func (w *loggedResponse) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *loggedResponse) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		response := &loggedResponse{ResponseWriter: w}
		next.ServeHTTP(response, r)
		status := response.status
		if status == 0 {
			status = http.StatusOK
		}
		log.Printf("%s %s %q %d %s", r.RemoteAddr, r.Method, r.URL.RequestURI(), status, time.Since(start))
	})
}

// renderer is the part of liturgy.Generator the handler uses.
type renderer interface {
	Validate(liturgy.Request) error
	Generate(context.Context, liturgy.Request, io.Writer) (*liturgy.Plan, error)
}

// limited lets at most cap(slots) generations run at once; the others wait
// until a slot is free or their client goes away.
type limited struct {
	renderer
	slots chan struct{}
}

func limit(g renderer, n int) limited {
	return limited{renderer: g, slots: make(chan struct{}, n)}
}

func (l limited) Generate(ctx context.Context, r liturgy.Request, w io.Writer) (*liturgy.Plan, error) {
	select {
	case l.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-l.slots }()
	return l.renderer.Generate(ctx, r, w)
}

func serviceHandler(defaults renderFlags, temples *liturgy.Temples, g renderer) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /temples", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(temples.List)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		req, err := defaults.webRequest(r.URL.Query())
		if err == nil {
			err = g.Validate(req)
		}
		if err != nil {
			writeGenerationError(w, &liturgy.InputError{Err: err})
			return
		}
		var buf bytes.Buffer
		_, err = g.Generate(r.Context(), req, &buf)
		if err != nil {
			writeGenerationError(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(buf.Bytes())
	})
	return accessLog(mux)
}

func listenAddress(addr string, port string) (string, error) {
	if port == "" {
		return addr, nil
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return "", fmt.Errorf("-port must be between 1 and 65535")
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("-addr: %w", err)
	}
	return net.JoinHostPort(host, strconv.Itoa(n)), nil
}

func Serve(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	address := fs.String("addr", "127.0.0.1:8080", "listen address (host:port)")
	port := fs.String("port", "", "listen port (1–65535), overrides the port in -addr")
	jobs := fs.Int("jobs", runtime.NumCPU(), "services generated at once; further requests wait")
	var defaults renderFlags
	defaults.register(fs)
	// Resolve today's date on each request, even after midnight.
	defaults.date = ""
	fs.Lookup("date").DefValue = ""
	fs.Parse(args)
	addr, err := listenAddress(*address, *port)
	if err != nil {
		return err
	}
	if *jobs < 1 {
		return fmt.Errorf("-jobs must be at least 1")
	}
	g, closeFn, err := newGenerator(ctx, defaults.data)
	if err != nil {
		return err
	}
	defer closeFn()

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: serviceHandler(defaults, g.Planner.Temples, limit(g, *jobs)), ReadHeaderTimeout: 10 * time.Second}
	log.Printf("listening on http://%s/", ln.Addr())
	return serveUntilDone(ctx, srv, ln, shutdownTimeout)
}

// shutdownTimeout bounds how long requests in progress may finish after a signal.
const shutdownTimeout = 30 * time.Second

// serveUntilDone serves until ctx is cancelled, then returns only after the
// requests in progress have finished (or timeout passed), so that the
// caller may close what they use (the database pool).
func serveUntilDone(ctx context.Context, srv *http.Server, ln net.Listener, timeout time.Duration) error {
	shutdown := make(chan error, 1)
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		shutdown <- srv.Shutdown(sctx)
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	if err := <-shutdown; err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

func writeGenerationError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "Не удалось сформировать страницу. Попробуйте позже."
	var unsupported *liturgy.UnsupportedError
	var connection *pgconn.ConnectError
	var input *liturgy.InputError
	if errors.As(err, &input) {
		status = http.StatusBadRequest
		message = input.Error()
	} else if errors.As(err, &unsupported) {
		status = http.StatusNotImplemented
		message = unsupported.Error()
	} else {
		log.Printf("GET /: generation failed: %v", err)
		if errors.As(err, &connection) {
			status = http.StatusServiceUnavailable
			message = "Сервис временно недоступен. Попробуйте позже."
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprintf(w, "<!doctype html><meta charset=utf-8><title>Ошибка</title><p>%s</p>", html.EscapeString(message))
}
