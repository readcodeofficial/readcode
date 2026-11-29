package config

import (
	"fmt"
	"strconv"
)

// applyEnv overlays HOOKS_* settings from env, which the caller builds from
// os.Environ (or a test) so Load never touches process state.
func applyEnv(c *Config, env map[string]string) error {
	if v := env["HOOKS_ENDPOINT"]; v != "" {
		c.Endpoint = v
	}
	ints := []struct {
		key string
		dst *int
	}{
		{"HOOKS_TIMEOUT_SECONDS", &c.TimeoutSeconds},
		{"HOOKS_MAX_RETRIES", &c.MaxRetries},
		{"HOOKS_BATCH_SIZE", &c.BatchSize},
	}
	for _, f := range ints {
		v, ok := env[f.key]
		if !ok || v == "" {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("%s: %q is not a number", f.key, v)
		}
		*f.dst = n
	}
	if v, ok := env["HOOKS_SIGN"]; ok && v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("HOOKS_SIGN: %q is not a boolean", v)
		}
		c.SignPayloads = b
	}
	return nil
}
