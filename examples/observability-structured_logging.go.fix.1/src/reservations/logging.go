package reservations

import (
	"io"
	"log/slog"
)

// NewLogger builds the JSON logger used by the booking service. Payment card
// fields are masked and timestamps are left to the log shipper.
func NewLogger(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.TimeKey:
				return slog.Attr{}
			case "card_number":
				return slog.String("card_number", "****")
			}
			return a
		},
	}))
}
