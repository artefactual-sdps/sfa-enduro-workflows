// Package timeouts parses and resolves configurable activity timeouts.
//
// A timeout configuration value accepts:
//   - an empty string or zero to use the policy's default timeout,
//   - a negative value (e.g. "-1") to never time out (see Forever),
//   - a positive duration string parsable by time.ParseDuration (e.g. "90s",
//     "30m", "4h").
package timeouts

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Forever represents a long period of time (10 years).
const Forever = time.Hour * 24 * 365 * 10

// Parse parses a timeout configuration value. It returns zero for an empty or
// zero value, a negative duration for a negative value, and the parsed
// duration otherwise. Bare integers are only accepted when they are zero or
// negative, positive values require a time unit.
func Parse(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}

	if d, err := time.ParseDuration(s); err == nil {
		return d, nil
	}

	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		if n > 0 {
			return 0, fmt.Errorf("invalid value %q, missing time unit (e.g. \"s\", \"m\", \"h\")", s)
		}
		return time.Duration(n), nil
	}

	return 0, fmt.Errorf("invalid value %q, must be a duration (e.g. \"30m\", \"2h\") or a negative number", s)
}

// Resolve returns the default `def` value when `s` is empty or a zero value,
// Forever for a negative value, and the parsed duration otherwise. Invalid
// values, which should have been rejected by Validate, fall back to the
// default.
func Resolve(s string, def time.Duration) time.Duration {
	d, err := Parse(s)
	switch {
	case err != nil, d == 0:
		return def
	case d < 0:
		return Forever
	default:
		return d
	}
}

// Field is a named timeout configuration value.
type Field struct {
	Name  string
	Value string
}

// Validate returns an error for each field with an invalid value, prefixing
// the field name with prefix.
func Validate(prefix string, fields ...Field) error {
	var errs error
	for _, f := range fields {
		if _, err := Parse(f.Value); err != nil {
			errs = errors.Join(errs, fmt.Errorf("%s.%s: %v", prefix, f.Name, err))
		}
	}

	return errs
}
