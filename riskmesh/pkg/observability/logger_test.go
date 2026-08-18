package observability

import (
	"context"
	"testing"
)

func TestRequestIDContext(t *testing.T) {
	ctx := WithRequestID(context.Background(), "req-123")
	if got := RequestID(ctx); got != "req-123" {
		t.Fatalf("request id=%q", got)
	}
	if got := RequestID(context.Background()); got != "" {
		t.Fatalf("missing request id=%q", got)
	}
}

func TestNewLoggerAcceptsAllLevels(t *testing.T) {
	for _, level := range []string{"DEBUG", "WARN", "WARNING", "ERROR", "INFO", "unknown"} {
		if logger := NewLogger("unit", level); logger == nil {
			t.Fatalf("logger is nil for level %q", level)
		}
	}
}
