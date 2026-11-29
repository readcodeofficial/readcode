package httpmetrics

import (
	"net/http"
	"strconv"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Instrument records a request counter and a latency histogram for every
// request served by next. The clock is injected so tests can control time.
func Instrument(reg *Registry, now func() time.Time, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		route := r.URL.Path
		reg.Inc("http_requests_total", map[string]string{
			"method": r.Method,
			"route":  route,
			"status": strconv.Itoa(rec.status),
		})
		reg.Observe("http_request_duration_seconds", map[string]string{
			"route": route,
		}, now().Sub(start).Seconds())
	})
}
