package tsdb

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInfluxWriterWritesLineProtocol(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/write_lp" || r.URL.Query().Get("db") != "nexus_risk_hot" {
			t.Fatalf("unexpected write request: %s", r.URL.String())
		}
		if r.Header.Get("Authorization") != "Bearer token" {
			t.Fatalf("missing authorization header")
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != "risk_signal score=42.0 1780000000000000000" {
			t.Fatalf("unexpected line protocol: %s", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	writer := NewInfluxWriter(server.URL, "nexus_risk_hot", "token")
	if err := writer.WriteLineProtocol(t.Context(), "risk_signal score=42.0 1780000000000000000"); err != nil {
		t.Fatalf("write line protocol: %v", err)
	}
}
