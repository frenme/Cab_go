package platform

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestNewID(t *testing.T) {
	seen := map[string]bool{}
	for n := 0; n < 2000; n++ {
		id := NewID()
		if len(id) != 8 || strings.ContainsAny(id, "lo01 ") {
			t.Fatal(id)
		}
		if seen[id] {
			t.Fatal("duplicate", id)
		}
		seen[id] = true
	}
}

func TestLine(t *testing.T) {
	if text, err := Line("  Ada 1 ", 1, 8, "bad"); err != nil || text != "Ada 1" {
		t.Fatal(text, err)
	}
	for _, raw := range []string{"", "  ", "toolongname", "a!b"} {
		if _, err := Line(raw, 1, 8, "bad"); err == nil || err.Error() != "bad" {
			t.Fatalf("%q: %v", raw, err)
		}
	}
	if text, err := Line("", 0, 8, "bad"); err != nil || text != "" {
		t.Fatal(text, err)
	}
}

func TestEnv(t *testing.T) {
	os.Setenv("PLATFORM_X", "5s")
	defer os.Unsetenv("PLATFORM_X")
	if value, err := EnvDuration("PLATFORM_X", time.Second); err != nil || value != 5*time.Second {
		t.Fatal(value, err)
	}
	os.Setenv("PLATFORM_X", "soon")
	if _, err := EnvDuration("PLATFORM_X", time.Second); err == nil {
		t.Fatal("bad duration must fail")
	}
	if _, err := RequiredEnv("PLATFORM_MISSING"); err == nil {
		t.Fatal("missing must fail")
	}
	if value, err := EnvInt("PLATFORM_MISSING", 7); err != nil || value != 7 {
		t.Fatal(value, err)
	}
}

func TestDescribe(t *testing.T) {
	if status, msg := Describe(Conflict("taken")); status != 409 || msg != "taken" {
		t.Fatal(status, msg)
	}
	if status, msg := Describe(context.Canceled); status != 500 || msg != "internal error" {
		t.Fatal(status, msg)
	}
}

func router() *Router {
	rt := NewRouter("test", zap.NewNop())
	rt.GET("/api/item", func(w http.ResponseWriter, r *http.Request) error {
		JSON(w, 200, map[string]string{"ok": "yes"})
		return nil
	})
	rt.POST("/api/item", func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			Name string `json:"name"`
		}
		if err := Decode(w, r, &body); err != nil {
			return err
		}
		if body.Name == "boom" {
			panic("boom")
		}
		if body.Name == "" {
			return Bad("bad name")
		}
		if body.Name == "db" {
			return context.DeadlineExceeded
		}
		JSON(w, 200, body)
		return nil
	})
	return rt
}

func call(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRouter(t *testing.T) {
	h := router().Handler()
	if rec := call(h, "GET", "/api/item", ""); rec.Code != 200 || rec.Header().Get("X-Request-ID") == "" {
		t.Fatal(rec.Code, rec.Header())
	}
	rec := call(h, "DELETE", "/api/item", "")
	if rec.Code != 405 || rec.Header().Get("Allow") != "GET, POST" || !strings.Contains(rec.Body.String(), "bad method") {
		t.Fatal(rec.Code, rec.Header(), rec.Body.String())
	}
	if rec = call(h, "GET", "/nope", ""); rec.Code != 404 || !strings.Contains(rec.Body.String(), `"error":"not found"`) {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if rec = call(h, "POST", "/api/item", `{"name":""}`); rec.Code != 400 || !strings.Contains(rec.Body.String(), "bad name") {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if rec = call(h, "POST", "/api/item", `{broken`); rec.Code != 400 || !strings.Contains(rec.Body.String(), "bad json") {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if rec = call(h, "POST", "/api/item", `{"name":"db"}`); rec.Code != 500 || strings.Contains(rec.Body.String(), "deadline") {
		t.Fatal("internal details must not leak", rec.Code, rec.Body.String())
	}
	if rec = call(h, "POST", "/api/item", `{"name":"boom"}`); rec.Code != 500 || !strings.Contains(rec.Body.String(), "internal error") {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestRequestIDIsKept(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/item", nil)
	req.Header.Set("X-Request-ID", "abc123")
	rec := httptest.NewRecorder()
	router().Handler().ServeHTTP(rec, req)
	if rec.Header().Get("X-Request-ID") != "abc123" {
		t.Fatal(rec.Header())
	}
}

func TestHealthAndMetrics(t *testing.T) {
	rt := router()
	var healthy int32 = 1
	rt.Ready(func(ctx context.Context) error {
		if atomic.LoadInt32(&healthy) == 0 {
			return Unavailable("down")
		}
		return nil
	})
	h := rt.Handler()
	if rec := call(h, "GET", "/healthz", ""); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	if rec := call(h, "GET", "/readyz", ""); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	atomic.StoreInt32(&healthy, 0)
	if rec := call(h, "GET", "/readyz", ""); rec.Code != 503 {
		t.Fatal(rec.Code)
	}
	call(h, "GET", "/api/item", "")
	rec := call(h, "GET", "/metrics", "")
	if !strings.Contains(rec.Body.String(), `http_requests_total{code="200",method="GET",route="/api/item",service="test"} 1`) {
		t.Fatal(rec.Body.String())
	}
}
