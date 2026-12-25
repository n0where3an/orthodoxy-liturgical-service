package admin

import (
	"net"
	"strings"
	"testing"
)

// A database that is down is reported before the sources are read (here
// they do not exist, which would be the error otherwise).
func TestImportChecksDatabaseFirst(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close() // nobody listens there now
	t.Setenv("DATABASE_URL", "postgres://x@"+addr+"/x?sslmode=disable")
	err = Import(t.Context(), []string{"-orthlib", t.TempDir(), "-manifest", "no-such-file.yaml"})
	if err == nil || !strings.Contains(err.Error(), "database is not available") {
		t.Errorf("error %v", err)
	}
}
