package backend

import (
	"bytes"
	"context"
	"errors"
	"log"
	"net"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestGenerationErrorPrivacy(t *testing.T) {
	var logs bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&logs)
	const details = "user=liturgy database=liturgy"
	cfg, err := pgconn.ParseConfig("host=127.0.0.1 user=liturgy dbname=liturgy sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	cfg.DialFunc = func(context.Context, string, string) (net.Conn, error) { return nil, errors.New("connection refused") }
	_, connectErr := pgconn.ConnectConfig(t.Context(), cfg)
	for status, err := range map[int]error{
		500: errors.New(details),
		503: connectErr,
	} {
		logs.Reset()
		w := httptest.NewRecorder()
		writeGenerationError(w, err)
		if w.Code != status || strings.Contains(w.Body.String(), "liturgy") || !strings.Contains(logs.String(), details) {
			t.Errorf("expected %d, got %d body=%q log=%q", status, w.Code, w.Body, logs.String())
		}
	}
}
