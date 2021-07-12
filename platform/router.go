package platform

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

type Handler func(w http.ResponseWriter, r *http.Request) error

type Router struct {
	service string
	log     *zap.Logger
	mux     *http.ServeMux
	routes  map[string]map[string]Handler
	reg     *prometheus.Registry
	count   *prometheus.CounterVec
	timing  *prometheus.HistogramVec
	checks  []func(context.Context) error
	missing http.Handler
}

func NewRouter(service string, log *zap.Logger) *Router {
	reg := prometheus.NewRegistry()
	reg.MustRegister(prometheus.NewGoCollector(), prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))
	rt := &Router{
		service: service,
		log:     log,
		mux:     http.NewServeMux(),
		routes:  map[string]map[string]Handler{},
		reg:     reg,
		count: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Handled HTTP requests",
		}, []string{"service", "route", "method", "code"}),
		timing: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5},
		}, []string{"service", "route", "method"}),
	}
	reg.MustRegister(rt.count, rt.timing)
	rt.missing = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ErrorJSON(w, http.StatusNotFound, "not found")
	})
	rt.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		rt.missing.ServeHTTP(w, r)
	})
	rt.mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	rt.GET("/healthz", func(w http.ResponseWriter, r *http.Request) error {
		JSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return nil
	})
	rt.GET("/readyz", rt.ready)
	return rt
}

func (rt *Router) Registry() *prometheus.Registry {
	return rt.reg
}

func (rt *Router) Ready(check func(context.Context) error) {
	rt.checks = append(rt.checks, check)
}

func (rt *Router) ready(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	for _, check := range rt.checks {
		if err := check(ctx); err != nil {
			rt.log.Warn("not ready", zap.Error(err))
			return Unavailable("not ready")
		}
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ready"})
	return nil
}

func (rt *Router) GET(pattern string, h Handler) {
	rt.add(http.MethodGet, pattern, h)
}

func (rt *Router) POST(pattern string, h Handler) {
	rt.add(http.MethodPost, pattern, h)
}

func (rt *Router) Mount(pattern string, h http.Handler) {
	rt.mux.Handle(pattern, h)
}

func (rt *Router) Fallback(h http.Handler) {
	rt.missing = h
}

func (rt *Router) Observe(route string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}
		h.ServeHTTP(rec, r)
		rt.count.WithLabelValues(rt.service, route, r.Method, strconv.Itoa(rec.status)).Inc()
		rt.timing.WithLabelValues(rt.service, route, r.Method).Observe(time.Since(started).Seconds())
	})
}

func (rt *Router) add(method, pattern string, h Handler) {
	methods, seen := rt.routes[pattern]
	if !seen {
		methods = map[string]Handler{}
		rt.routes[pattern] = methods
		rt.mux.HandleFunc(pattern, rt.serve(pattern, methods))
	}
	methods[method] = h
}

func (rt *Router) serve(pattern string, methods map[string]Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}
		h, ok := methods[r.Method]
		switch {
		case !ok:
			allowed := make([]string, 0, len(methods))
			for method := range methods {
				allowed = append(allowed, method)
			}
			sort.Strings(allowed)
			rec.Header().Set("Allow", strings.Join(allowed, ", "))
			ErrorJSON(rec, http.StatusMethodNotAllowed, "bad method")
		default:
			if err := h(rec, r); err != nil {
				status, msg := Describe(err)
				if status >= http.StatusInternalServerError {
					rt.log.Error("handler failed", zap.String("route", pattern), zap.String("request_id", RequestID(r.Context())), zap.Error(err))
				}
				ErrorJSON(rec, status, msg)
			}
		}
		rt.count.WithLabelValues(rt.service, pattern, r.Method, strconv.Itoa(rec.status)).Inc()
		rt.timing.WithLabelValues(rt.service, pattern, r.Method).Observe(time.Since(started).Seconds())
	}
}

func (rt *Router) Handler() http.Handler {
	return WithRequestIDHeader(AccessLog(rt.log, Recover(rt.log, rt.mux)))
}
