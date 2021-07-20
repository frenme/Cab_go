package gateway

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type entry struct {
	bucket *rate.Limiter
	seen   time.Time
}

type limiter struct {
	mu      sync.Mutex
	rate    rate.Limit
	burst   int
	clients map[string]*entry
	now     func() time.Time
}

func newLimiter(perSecond float64, burst int) *limiter {
	return &limiter{
		rate:    rate.Limit(perSecond),
		burst:   burst,
		clients: map[string]*entry{},
		now:     time.Now,
	}
}

func (l *limiter) allow(ip string) bool {
	if l.rate <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	item, ok := l.clients[ip]
	if !ok {
		if len(l.clients) >= 10000 {
			l.sweep(now)
		}
		item = &entry{bucket: rate.NewLimiter(l.rate, l.burst)}
		l.clients[ip] = item
	}
	item.seen = now
	return item.bucket.AllowN(now, 1)
}

func (l *limiter) sweep(now time.Time) {
	for ip, item := range l.clients {
		if now.Sub(item.seen) > 5*time.Minute {
			delete(l.clients, ip)
		}
	}
}
