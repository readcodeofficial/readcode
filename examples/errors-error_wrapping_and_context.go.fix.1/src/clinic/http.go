package clinic

import (
	"errors"
	"net/http"
	"time"
)

// NewHandler exposes the service over HTTP:
//
//	DELETE /bookings/{id}
//	POST   /bookings/{id}/reschedule?start=<RFC 3339>
func NewHandler(s *Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /bookings/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Cancel(r.PathValue("id")); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /bookings/{id}/reschedule", func(w http.ResponseWriter, r *http.Request) {
		start, err := time.Parse(time.RFC3339, r.URL.Query().Get("start"))
		if err != nil {
			http.Error(w, "start must be an RFC 3339 time", http.StatusBadRequest)
			return
		}
		if err := s.Reschedule(r.PathValue("id"), start); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrTooLate):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, ErrBadTime):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}
