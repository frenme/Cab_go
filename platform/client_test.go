package platform

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestClientRetriesReads(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) < 3 {
			http.Error(w, "flaky", 500)
			return
		}
		json.NewEncoder(w).Encode(map[string]int{"n": 7})
	}))
	defer srv.Close()
	client := NewClient(srv.URL, time.Second)
	client.pause = time.Millisecond
	var out struct {
		N int `json:"n"`
	}
	if err := client.Get(context.Background(), "/x", &out); err != nil || out.N != 7 || hits != 3 {
		t.Fatal(out, hits, err)
	}
}

func TestClientDoesNotRetryWrites(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		http.Error(w, "down", 500)
	}))
	defer srv.Close()
	client := NewClient(srv.URL, time.Second)
	err := client.Post(context.Background(), "/x", map[string]int{"a": 1}, nil)
	if status, _ := Describe(err); status != 503 || hits != 1 {
		t.Fatal(err, hits)
	}
}

func TestClientPassesBusinessErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Request-ID") != "trace-1" {
			t.Error("request id was not forwarded")
		}
		ErrorJSON(w, 409, "taken")
	}))
	defer srv.Close()
	ctx := WithRequestID(context.Background(), "trace-1")
	err := NewClient(srv.URL, time.Second).Get(ctx, "/x", nil)
	if status, msg := Describe(err); status != 409 || msg != "taken" {
		t.Fatal(status, msg)
	}
}

func TestClientDown(t *testing.T) {
	client := NewClient("http://127.0.0.1:1", 200*time.Millisecond)
	client.pause = time.Millisecond
	err := client.Get(context.Background(), "/x", nil)
	if status, _ := Describe(err); status != 503 {
		t.Fatal(err)
	}
}
