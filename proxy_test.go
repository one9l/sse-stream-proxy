package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestProxyCountsDispatchedEvents(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "event: tick\ndata: one\n\n")
		_, _ = fmt.Fprint(w, ": keepalive\n\n")
		_, _ = fmt.Fprint(w, "data: two\n\n")
	}))
	defer upstream.Close()
	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	recorder := NewRecorder()
	proxy := NewProxy(target, recorder, time.Second)
	front := httptest.NewServer(proxy)
	defer front.Close()
	resp, err := http.Get(front.URL + "/stream")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "data: two") {
		t.Fatalf("response missing second event: %q", body)
	}
	stats := recorder.Snapshot()
	if stats.Completed != 1 {
		t.Fatalf("completed = %d, want 1", stats.Completed)
	}
	if stats.Events != 2 {
		t.Fatalf("events = %d, want 2", stats.Events)
	}
	if stats.Active != 0 {
		t.Fatalf("active = %d, want 0", stats.Active)
	}
}

func TestJoinPath(t *testing.T) {
	cases := []struct {
		base    string
		request string
		want    string
	}{
		{"/api", "/stream", "/api/stream"},
		{"/api/", "/stream", "/api/stream"},
		{"", "/stream", "/stream"},
	}
	for _, tc := range cases {
		if got := joinPath(tc.base, tc.request); got != tc.want {
			t.Fatalf("joinPath(%q, %q) = %q, want %q", tc.base, tc.request, got, tc.want)
		}
	}
}

func TestProxyRejectsPost(t *testing.T) {
	target, err := url.Parse("http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	recorder := NewRecorder()
	proxy := NewProxy(target, recorder, time.Second)
	req := httptest.NewRequest(http.MethodPost, "/stream", nil)
	rec := httptest.NewRecorder()
	proxy.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
