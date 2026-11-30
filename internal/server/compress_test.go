package server

import (
	"net/http"
	"testing"
)

// TestPagesAreCompressed checks that the day page is sent with brotli.
func TestPagesAreCompressed(t *testing.T) {
	ts, _ := newTestServer(t)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL+"/", nil)
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set("Accept-Encoding", "gzip, deflate, br")

	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}

	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Encoding") != "br" {
		t.Errorf("got %d %v", resp.StatusCode, resp.Header)
	}
}
