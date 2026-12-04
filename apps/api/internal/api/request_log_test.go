package api

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRequestLogOmitsQueryString(t *testing.T) {
	e := newEnv(t)
	var buf bytes.Buffer
	accessLog.SetOutput(&buf)
	t.Cleanup(func() { accessLog.SetOutput(os.Stdout) })

	e.call(t, "GET", "/api/v1/clients?query=Mustermann&status=active", "", nil)

	out := buf.String()
	if !strings.Contains(out, "/api/v1/clients") {
		t.Fatalf("request path missing from the log: %q", out)
	}
	if strings.Contains(out, "Mustermann") || strings.Contains(out, "query=") {
		t.Fatalf("query string leaked into the log: %q", out)
	}
}
