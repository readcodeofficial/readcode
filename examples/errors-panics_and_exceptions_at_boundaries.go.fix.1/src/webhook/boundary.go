package webhook

import (
	"fmt"
	"net/http"
)

// Recover turns a panic in any handler below it into a logged 500 response.
func Recover(next http.Handler, log Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() { recoverPanic(w, r, log) }()
		next.ServeHTTP(w, r)
	})
}

func recoverPanic(w http.ResponseWriter, r *http.Request, log Logger) {
	rec := recover()
	if rec == nil {
		return
	}
	if rec == http.ErrAbortHandler {
		panic(rec)
	}
	log.Errorf("panic serving %s %s: %v", r.Method, r.URL.Path, rec)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	fmt.Fprint(w, `{"error":"internal error"}`)
}
