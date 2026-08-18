package app

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"
)

func TestRunHTTPShutsDownWhenContextIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := &http.Server{Addr: "127.0.0.1:0"}
	result := make(chan error, 1)
	go func() {
		result <- RunHTTP(ctx, server, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("run http: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("RunHTTP did not return after cancellation")
	}
}
