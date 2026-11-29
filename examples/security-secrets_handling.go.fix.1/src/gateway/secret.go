package gateway

import (
	"log/slog"
)

const redacted = "[REDACTED]"

// Secret is a credential that must never be printed or logged.
type Secret string

// Reveal returns the raw value; call it only where the credential is used.
func (s Secret) Reveal() string { return string(s) }

func (s Secret) String() string { return redacted }

func (s Secret) GoString() string { return redacted }

func (s Secret) LogValue() slog.Value { return slog.StringValue(redacted) }
