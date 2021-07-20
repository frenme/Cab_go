package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"taxi/platform"
)

func upstream(t *testing.T, name string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/readyz" {
			w.WriteHeader(http.StatusOK)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"from": name, "path": r.URL.Path, "query": r.URL.RawQuery, "id": r.Header.Get("X-Request-ID")})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newGateway(t *testing.T, rate float64, burst int) (http.Handler, map[string]*httptest.Server) {
	t.Helper()
	servers := map[string]*httptest.Server{}
	urls := map[string]string{}
	for _, name := range []string{"rides", "fleet", "billing", "care"} {
		servers[name] = upstream(t, name)
		urls[name] = servers[name].URL
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>cab</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	log := zap.NewNop()
	g, err := New(Config{Upstreams: urls, Page: dir, Rate: rate, Burst: burst}, log)
	if err != nil {
		t.Fatal(err)
	}
	rt := platform.NewRouter("gateway", log)
	g.Register(rt)
	return rt.Handler(), servers
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.RemoteAddr = "10.0.0.1:5000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRouting(t *testing.T) {
	h, _ := newGateway(t, 0, 0)
	cases := map[string]string{
		"/api/trips?rider=x":     "rides",
		"/api/trips/accept":      "rides",
		"/api/areas":             "rides",
		"/api/drivers/online":    "fleet",
		"/api/riders/block":      "fleet",
		"/api/shifts?driver=x":   "fleet",
		"/api/receipts?driver=x": "billing",
		"/api/payout":            "billing",
		"/api/complaints":        "care",
		"/api/lost/found":        "care",
	}
	for path, want := range cases {
		rec := get(h, path)
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["from"] != want {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
	rec := get(h, "/api/trips?rider=a%20b")
	if !strings.Contains(rec.Body.String(), `"query":"rider=a%20b"`) {
		t.Fatal(rec.Body.String())
	}
	if rec.Header().Get("X-Request-ID") == "" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(rec.Header())
	}
}

func TestInternalAndUnknownAreNotExposed(t *testing.T) {
	h, _ := newGateway(t, 0, 0)
	if rec := get(h, "/internal/trip?id=x"); rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "from") {
		t.Fatalf("internal route leaked: %d %s", rec.Code, rec.Body.String())
	}
	for _, path := range []string{"/api/unknown", "/api/tripsfoo", "/api/"} {
		rec := get(h, path)
		if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "not found") {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestStaticAndHeaders(t *testing.T) {
	h, _ := newGateway(t, 0, 0)
	rec := get(h, "/")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "cab") {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal(rec.Header())
	}
}

func TestRateLimit(t *testing.T) {
	h, _ := newGateway(t, 1, 3)
	codes := []int{}
	for n := 0; n < 5; n++ {
		codes = append(codes, get(h, "/api/areas").Code)
	}
	if codes[0] != 200 || codes[2] != 200 || codes[3] != http.StatusTooManyRequests || codes[4] != http.StatusTooManyRequests {
		t.Fatal(codes)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/areas", nil)
	req.RemoteAddr = "10.0.0.2:5000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatal("another client must have its own bucket", rec.Code)
	}
	if limited := get(h, "/api/areas"); limited.Header().Get("Retry-After") == "" {
		t.Fatal(limited.Header())
	}
}

func TestLimiterSweep(t *testing.T) {
	l := newLimiter(10, 10)
	now := time.Now()
	l.now = func() time.Time { return now }
	for n := 0; n < 10000; n++ {
		l.clients[platform.NewID()] = &entry{seen: now.Add(-time.Hour)}
	}
	l.allow("fresh")
	if len(l.clients) != 1 {
		t.Fatal(len(l.clients))
	}
}

func TestUpstreamDown(t *testing.T) {
	h, servers := newGateway(t, 0, 0)
	servers["rides"].Close()
	rec := get(h, "/api/areas")
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "rides is unavailable") {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if ready := get(h, "/readyz"); ready.Code != http.StatusServiceUnavailable {
		t.Fatal(ready.Code)
	}
	if live := get(h, "/healthz"); live.Code != 200 {
		t.Fatal(live.Code)
	}
}

func TestBadConfig(t *testing.T) {
	if _, err := New(Config{Upstreams: map[string]string{"rides": "http://x"}}, zap.NewNop()); err == nil {
		t.Fatal("missing upstreams must fail")
	}
	urls := map[string]string{"rides": "nope", "fleet": "http://f", "billing": "http://b", "care": "http://c"}
	if _, err := New(Config{Upstreams: urls}, zap.NewNop()); err == nil {
		t.Fatal("bad url must fail")
	}
}
