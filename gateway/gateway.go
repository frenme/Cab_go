package gateway

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"

	"taxi/platform"
)

type Config struct {
	Upstreams map[string]string
	Page      string
	Rate      float64
	Burst     int
}

type route struct {
	prefix  string
	service string
}

var routes = []route{
	{"/api/areas", "rides"},
	{"/api/fare", "rides"},
	{"/api/board", "rides"},
	{"/api/desk", "rides"},
	{"/api/trips", "rides"},
	{"/api/book", "rides"},
	{"/api/ratings", "rides"},
	{"/api/score", "rides"},
	{"/api/riders", "fleet"},
	{"/api/drivers", "fleet"},
	{"/api/shifts", "fleet"},
	{"/api/promos", "billing"},
	{"/api/receipts", "billing"},
	{"/api/payout", "billing"},
	{"/api/complaints", "care"},
	{"/api/lost", "care"},
}

type Gateway struct {
	log     *zap.Logger
	proxies map[string]*httputil.ReverseProxy
	bases   map[string]string
	limit   *limiter
	page    string
}

func New(cfg Config, log *zap.Logger) (*Gateway, error) {
	g := &Gateway{
		log:     log,
		proxies: map[string]*httputil.ReverseProxy{},
		bases:   cfg.Upstreams,
		limit:   newLimiter(cfg.Rate, cfg.Burst),
		page:    cfg.Page,
	}
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 3 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConnsPerHost:   32,
		IdleConnTimeout:       60 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
	}
	for _, item := range routes {
		if _, ok := cfg.Upstreams[item.service]; !ok {
			return nil, fmt.Errorf("no upstream for %s", item.service)
		}
	}
	for name, raw := range cfg.Upstreams {
		target, err := url.Parse(raw)
		if err != nil || target.Host == "" {
			return nil, fmt.Errorf("bad upstream %s: %q", name, raw)
		}
		proxy := httputil.NewSingleHostReverseProxy(target)
		proxy.Transport = transport
		proxy.ErrorHandler = g.failed(name)
		g.proxies[name] = proxy
	}
	return g, nil
}

func (g *Gateway) failed(service string) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		g.log.Warn("upstream failed", zap.String("upstream", service), zap.String("request_id", platform.RequestID(r.Context())), zap.Error(err))
		status := http.StatusBadGateway
		if r.Context().Err() == context.DeadlineExceeded {
			status = http.StatusGatewayTimeout
		}
		platform.ErrorJSON(w, status, service+" is unavailable")
	}
}

func (g *Gateway) Register(rt *platform.Router) {
	rt.Mount("/api/", rt.Observe("/api", http.HandlerFunc(g.api)))
	rt.Fallback(secure(http.FileServer(http.Dir(g.page))))
	rt.Ready(g.ready)
}

func (g *Gateway) api(w http.ResponseWriter, r *http.Request) {
	service := lookup(r.URL.Path)
	if service == "" {
		platform.ErrorJSON(w, http.StatusNotFound, "not found")
		return
	}
	if !g.limit.allow(platform.ClientIP(r)) {
		w.Header().Set("Retry-After", "1")
		platform.ErrorJSON(w, http.StatusTooManyRequests, "slow down")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	g.proxies[service].ServeHTTP(w, r)
}

func lookup(path string) string {
	for _, item := range routes {
		if path == item.prefix || strings.HasPrefix(path, item.prefix+"/") {
			return item.service
		}
	}
	return ""
}

func (g *Gateway) ready(ctx context.Context) error {
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	for name, base := range g.bases {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+"/readyz", nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("%s: status %d", name, resp.StatusCode)
		}
	}
	return nil
}

func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}
