package dsn

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const ReadOnly = "readonly"

// Additional options for establishing a database connection. Option keys are
// case-insensitive: Get, Set, Delete, and the typed getters match keys regardless of
// case. The typed getters return ErrOptionNotFound if the option is not set and
// ErrInvalidOption, joined with the parse error, if its value cannot be parsed.
type Options map[string]string

// Returns true iff the readonly option is set and is true.
func (o Options) ReadOnly() bool {
	ro, err := o.Bool(ReadOnly)
	return err == nil && ro
}

// Set sets the option to the value, formatted as a string, replacing any option whose
// key differs only in case. Set allocates the map if it is nil.
func (o *Options) Set(key string, value any) {
	if *o == nil {
		*o = make(Options)
	}
	o.Delete(key)
	(*o)[key] = formatOption(value)
}

// Get returns the value of the option with the given key, ignoring case. If several
// keys differ only in case, an exact match is preferred.
func (o Options) Get(key string) (v string, ok bool) {
	if v, ok = o[key]; ok {
		return v, ok
	}

	for k, v := range o {
		if strings.EqualFold(k, key) {
			return v, true
		}
	}
	return "", false
}

// Delete removes every option whose key matches the given key, ignoring case.
func (o Options) Delete(key string) {
	for k := range o {
		if strings.EqualFold(k, key) {
			delete(o, k)
		}
	}
}

// Bool returns the option parsed with strconv.ParseBool.
func (o Options) Bool(key string) (bool, error) {
	return parseOption(o, key, strconv.ParseBool)
}

// Int returns the option parsed as a base 10 int.
func (o Options) Int(key string) (int, error) {
	return parseOption(o, key, strconv.Atoi)
}

// Uint returns the option parsed as a base 10 uint.
func (o Options) Uint(key string) (uint, error) {
	return parseOption(o, key, func(s string) (uint, error) {
		v, err := strconv.ParseUint(s, 10, strconv.IntSize)
		return uint(v), err
	})
}

// Int64 returns the option parsed as a base 10 int64.
func (o Options) Int64(key string) (int64, error) {
	return parseOption(o, key, func(s string) (int64, error) {
		return strconv.ParseInt(s, 10, 64)
	})
}

// Float64 returns the option parsed as a float64.
func (o Options) Float64(key string) (float64, error) {
	return parseOption(o, key, func(s string) (float64, error) {
		return strconv.ParseFloat(s, 64)
	})
}

// Duration returns the option parsed with time.ParseDuration.
func (o Options) Duration(key string) (time.Duration, error) {
	return parseOption(o, key, time.ParseDuration)
}

// Returns true if both options have the same keys, ignoring case, and the same values.
func (o Options) equal(other Options) bool {
	if len(o) != len(other) {
		return false
	}

	for key, val := range o {
		if v, ok := other.Get(key); !ok || v != val {
			return false
		}
	}
	return true
}

func parseOption[T any](o Options, key string, parse func(string) (T, error)) (v T, err error) {
	s, ok := o.Get(key)
	if !ok {
		return v, ErrOptionNotFound
	}

	if v, err = parse(s); err != nil {
		var zero T
		return zero, errors.Join(ErrInvalidOption, err)
	}
	return v, nil
}

func formatOption(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case time.Duration:
		return v.String()
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}
