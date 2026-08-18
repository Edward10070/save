package tsdb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInfluxWriterPingAndWriteErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			if r.Method != http.MethodGet {
				t.Errorf("health method=%s", r.Method)
			}
			w.WriteHeader(http.StatusNoContent)
		case "/api/v3/write_lp":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("bad line protocol"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	writer := NewInfluxWriter(server.URL+"/", "risk db", "")
	if err := writer.Ping(context.Background()); err != nil {
		t.Fatalf("ping: %v", err)
	}
	err := writer.WriteLineProtocol(context.Background(), "bad")
	if err == nil || !strings.Contains(err.Error(), "bad line protocol") || !strings.Contains(err.Error(), "influx write returned") {
		t.Fatalf("write error=%v", err)
	}
}

func TestInfluxWriterPingError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }))
	defer server.Close()
	if err := NewInfluxWriter(server.URL, "db", "").Ping(context.Background()); err == nil || !strings.Contains(err.Error(), "influx health returned") {
		t.Fatalf("ping error=%v", err)
	}
}
