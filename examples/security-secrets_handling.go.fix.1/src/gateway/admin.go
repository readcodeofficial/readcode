package gateway

import (
	"encoding/json"
	"net/http"
)

// DebugConfigHandler lets on-call engineers see the live gateway settings.
func DebugConfigHandler(c Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.Encode(c)
	})
}
