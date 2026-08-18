package tsdb

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// InfluxWriter is intentionally a small HTTP adapter. It keeps time-series
// writes out of Connector and Risk hot paths; callers should batch and invoke it
// from an asynchronous sink.
type InfluxWriter struct {
	baseURL  string
	database string
	token    string
	client   *http.Client
}

func NewInfluxWriter(baseURL, database, token string) *InfluxWriter {
	return &InfluxWriter{baseURL: strings.TrimRight(baseURL, "/"), database: database, token: token, client: &http.Client{Timeout: 10 * time.Second}}
}

func (w *InfluxWriter) Ping(ctx context.Context) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, w.baseURL+"/health", nil)
	if err != nil {
		return err
	}
	response, err := w.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode/100 != 2 {
		return fmt.Errorf("influx health returned %s", response.Status)
	}
	return nil
}

func (w *InfluxWriter) WriteLineProtocol(ctx context.Context, lineProtocol string) error {
	requestURL := w.baseURL + "/api/v3/write_lp?db=" + url.QueryEscape(w.database) + "&precision=nanosecond"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL, strings.NewReader(lineProtocol))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "text/plain; charset=utf-8")
	if w.token != "" {
		request.Header.Set("Authorization", "Bearer "+w.token)
	}
	response, err := w.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode/100 != 2 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4<<10))
		return fmt.Errorf("influx write returned %s: %s", response.Status, strings.TrimSpace(string(body)))
	}
	return nil
}
