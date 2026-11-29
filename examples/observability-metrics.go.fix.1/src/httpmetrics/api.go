package httpmetrics

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Clock struct {
	mu sync.Mutex
	t  time.Time
}

func NewClock() *Clock { return &Clock{t: time.Unix(1_700_000_000, 0)} }

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func NewAPI(reg *Registry, clock *Clock) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch id := r.PathValue("id"); id {
		case "999":
			clock.Advance(250 * time.Millisecond)
		case "500":
			http.Error(w, "database unavailable", http.StatusInternalServerError)
			return
		default:
			clock.Advance(20 * time.Millisecond)
		}
		fmt.Fprintf(w, "order %s", r.PathValue("id"))
	})
	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		clock.Advance(40 * time.Millisecond)
		w.WriteHeader(http.StatusCreated)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
	return Instrument(reg, clock.Now, mux)
}
