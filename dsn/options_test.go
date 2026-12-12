package dsn_test

import (
	"math"
	"strconv"
	"testing"
	"time"

	"go.rtnl.ai/x/assert"
	"go.rtnl.ai/x/dsn"
)

func TestOptions(t *testing.T) {
	t.Run("ReadOnly", func(t *testing.T) {
		testCases := []struct {
			opts   dsn.Options
			assert assert.BoolAssertion
		}{
			{dsn.Options{"readonly": "true"}, assert.True},
			{dsn.Options{"readonly": "false"}, assert.False},
			{dsn.Options{"readonly": "1"}, assert.True},
			{dsn.Options{"readonly": "0"}, assert.False},
			{dsn.Options{"readonly": "true", "foo": "bar"}, assert.True},
			{dsn.Options{"readonly": "invalid"}, assert.False},
			{dsn.Options{"readonly": ""}, assert.False},
			{dsn.Options{"foo": "true"}, assert.False},
			{dsn.Options{"ReadOnly": "true"}, assert.True},
			{nil, assert.False},
		}

		for i, tc := range testCases {
			tc.assert(t, tc.opts.ReadOnly(), "test case %d: wrong ReadOnly result for %v", i, tc.opts)
		}
	})

	t.Run("Get", func(t *testing.T) {
		testCases := []struct {
			opts     dsn.Options
			key      string
			expected string
			ok       bool
		}{
			{dsn.Options{"foo": "bar"}, "foo", "bar", true},
			{dsn.Options{"foo": "bar"}, "Foo", "bar", true},
			{dsn.Options{"foo": "bar"}, "FOO", "bar", true},
			{dsn.Options{"foo": "bar"}, "bar", "", false},
			{dsn.Options{"FOO": "bar"}, "foo", "bar", true},
			{dsn.Options{"FOO": "bar"}, "Foo", "bar", true},
			{dsn.Options{"FOO": "bar"}, "FOO", "bar", true},
			{dsn.Options{"FOO": "bar"}, "bar", "", false},
			{dsn.Options{"Foo": "bar"}, "foo", "bar", true},
			{dsn.Options{"Foo": "bar"}, "Foo", "bar", true},
			{dsn.Options{"Foo": "bar"}, "FOO", "bar", true},
			{dsn.Options{"Foo": "bar"}, "fOO", "bar", true},
			{dsn.Options{"Foo": "bar"}, "bar", "", false},
			{dsn.Options{"foo": "lower", "Foo": "mixed"}, "Foo", "mixed", true},
			{dsn.Options{"foo": "lower", "Foo": "mixed"}, "foo", "lower", true},
			{dsn.Options{"foo": ""}, "foo", "", true},
			{nil, "foo", "", false},
		}

		for i, tc := range testCases {
			actual, ok := tc.opts.Get(tc.key)
			assert.Equal(t, tc.expected, actual, "test case %d: wrong value for key %q", i, tc.key)
			assert.Equal(t, tc.ok, ok, "test case %d: wrong ok for key %q", i, tc.key)
		}
	})

	t.Run("Set", func(t *testing.T) {
		testCases := []struct {
			name     string
			value    any
			expected string
		}{
			{"String", "bar", "bar"},
			{"Bool", true, "true"},
			{"Int", -42, "-42"},
			{"Int64", int64(math.MaxInt64), "9223372036854775807"},
			{"Float64", 3.25, "3.25"},
			{"Duration", 90 * time.Second, "1m30s"},
			{"Stringer", time.March, "March"},
			{"Default", uint8(7), "7"},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				opts := dsn.Options{}
				opts.Set("foo", tc.value)
				assert.Equal(t, dsn.Options{"foo": tc.expected}, opts, "Set should format the value as a string")
			})
		}
	})

	t.Run("SetNil", func(t *testing.T) {
		var opts dsn.Options
		opts.Set("foo", "bar")
		assert.Equal(t, dsn.Options{"foo": "bar"}, opts, "Set should allocate nil Options instead of panicking")
	})

	t.Run("SetReplacesCase", func(t *testing.T) {
		opts := dsn.Options{"FOO": "old", "Foo": "older", "bar": "baz"}
		opts.Set("foo", "new")
		assert.Equal(t, dsn.Options{"foo": "new", "bar": "baz"}, opts, "Set should replace every key that differs only in case")
	})

	t.Run("Delete", func(t *testing.T) {
		testCases := []struct {
			opts     dsn.Options
			key      string
			expected dsn.Options
		}{
			{dsn.Options{"foo": "1", "bar": "2"}, "foo", dsn.Options{"bar": "2"}},
			{dsn.Options{"FOO": "1", "bar": "2"}, "foo", dsn.Options{"bar": "2"}},
			{dsn.Options{"foo": "1", "Foo": "2", "FOO": "3", "bar": "4"}, "fOo", dsn.Options{"bar": "4"}},
			{dsn.Options{"foo": "1"}, "bar", dsn.Options{"foo": "1"}},
			{dsn.Options{}, "foo", dsn.Options{}},
		}

		for i, tc := range testCases {
			tc.opts.Delete(tc.key)
			assert.Equal(t, tc.expected, tc.opts, "test case %d: Delete(%q) left the wrong options", i, tc.key)
		}
	})

	t.Run("DeleteNil", func(t *testing.T) {
		var opts dsn.Options
		opts.Delete("foo")
		assert.True(t, opts == nil, "Delete on nil Options should do nothing")
	})

	t.Run("Bool", func(t *testing.T) {
		testCases := []struct {
			opts     dsn.Options
			key      string
			expected bool
			err      error
		}{
			{dsn.Options{"foo": "true"}, "foo", true, nil},
			{dsn.Options{"foo": "false"}, "foo", false, nil},
			{dsn.Options{"foo": "1"}, "foo", true, nil},
			{dsn.Options{"foo": "0"}, "foo", false, nil},
			{dsn.Options{"foo": "true", "bar": "bar"}, "foo", true, nil},
			{dsn.Options{"Foo": "true"}, "FOO", true, nil},
			{dsn.Options{"foo": "invalid"}, "foo", false, dsn.ErrInvalidOption},
			{dsn.Options{"foo": ""}, "foo", false, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "true", "zap": "bar"}, "bar", false, dsn.ErrOptionNotFound},
			{nil, "foo", false, dsn.ErrOptionNotFound},
		}

		for i, tc := range testCases {
			actual, err := tc.opts.Bool(tc.key)
			assert.Equal(t, tc.expected, actual, "test case %d: wrong value for key %q", i, tc.key)
			assertOptionError(t, tc.err, err, i)
		}
	})

	t.Run("Int", func(t *testing.T) {
		testCases := []struct {
			opts     dsn.Options
			key      string
			expected int
			err      error
		}{
			{dsn.Options{"foo": "17234"}, "foo", 17234, nil},
			{dsn.Options{"foo": "0"}, "foo", 0, nil},
			{dsn.Options{"foo": "-313451"}, "foo", -313451, nil},
			{dsn.Options{"FOO": "42"}, "foo", 42, nil},
			{dsn.Options{"foo": "4.2"}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "invalid"}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": ""}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "99999999999999999999"}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "true", "zap": "bar"}, "bar", 0, dsn.ErrOptionNotFound},
		}

		for i, tc := range testCases {
			actual, err := tc.opts.Int(tc.key)
			assert.Equal(t, tc.expected, actual, "test case %d: wrong value for key %q", i, tc.key)
			assertOptionError(t, tc.err, err, i)
		}
	})

	t.Run("Uint", func(t *testing.T) {
		testCases := []struct {
			opts     dsn.Options
			key      string
			expected uint
			err      error
		}{
			{dsn.Options{"foo": "17234"}, "foo", 17234, nil},
			{dsn.Options{"foo": "0"}, "foo", 0, nil},
			{dsn.Options{"Foo": "42"}, "foo", 42, nil},
			{dsn.Options{"foo": strconv.FormatUint(math.MaxUint, 10)}, "foo", math.MaxUint, nil},
			{dsn.Options{"foo": "-1"}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "invalid"}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": ""}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "99999999999999999999"}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "true", "zap": "bar"}, "bar", 0, dsn.ErrOptionNotFound},
		}

		for i, tc := range testCases {
			actual, err := tc.opts.Uint(tc.key)
			assert.Equal(t, tc.expected, actual, "test case %d: wrong value for key %q", i, tc.key)
			assertOptionError(t, tc.err, err, i)
		}
	})

	t.Run("Int64", func(t *testing.T) {
		testCases := []struct {
			opts     dsn.Options
			key      string
			expected int64
			err      error
		}{
			{dsn.Options{"foo": "17234"}, "foo", 17234, nil},
			{dsn.Options{"foo": "0"}, "foo", 0, nil},
			{dsn.Options{"foo": "-313451"}, "foo", -313451, nil},
			{dsn.Options{"FOO": "42"}, "Foo", 42, nil},
			{dsn.Options{"foo": "invalid"}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": ""}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "9223372036854775808"}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "true", "zap": "bar"}, "bar", 0, dsn.ErrOptionNotFound},
		}

		for i, tc := range testCases {
			actual, err := tc.opts.Int64(tc.key)
			assert.Equal(t, tc.expected, actual, "test case %d: wrong value for key %q", i, tc.key)
			assertOptionError(t, tc.err, err, i)
		}
	})

	t.Run("Float64", func(t *testing.T) {
		testCases := []struct {
			opts     dsn.Options
			key      string
			expected float64
			err      error
		}{
			{dsn.Options{"foo": "17234.56789"}, "foo", 17234.56789, nil},
			{dsn.Options{"foo": "0"}, "foo", 0, nil},
			{dsn.Options{"foo": "-313451.123456789"}, "foo", -313451.123456789, nil},
			{dsn.Options{"Foo": "1e3"}, "foo", 1000, nil},
			{dsn.Options{"foo": "invalid"}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": ""}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "true", "zap": "bar"}, "bar", 0, dsn.ErrOptionNotFound},
		}

		for i, tc := range testCases {
			actual, err := tc.opts.Float64(tc.key)
			assert.Equal(t, tc.expected, actual, "test case %d: wrong value for key %q", i, tc.key)
			assertOptionError(t, tc.err, err, i)
		}
	})

	t.Run("Duration", func(t *testing.T) {
		testCases := []struct {
			opts     dsn.Options
			key      string
			expected time.Duration
			err      error
		}{
			{dsn.Options{"foo": "17234s"}, "foo", 17234 * time.Second, nil},
			{dsn.Options{"foo": "0"}, "foo", 0, nil},
			{dsn.Options{"foo": "-313451h"}, "foo", -313451 * time.Hour, nil},
			{dsn.Options{"FOO": "1m30s"}, "foo", 90 * time.Second, nil},
			{dsn.Options{"foo": "10"}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "invalid"}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": ""}, "foo", 0, dsn.ErrInvalidOption},
			{dsn.Options{"foo": "true", "zap": "bar"}, "bar", 0, dsn.ErrOptionNotFound},
		}

		for i, tc := range testCases {
			actual, err := tc.opts.Duration(tc.key)
			assert.Equal(t, tc.expected, actual, "test case %d: wrong value for key %q", i, tc.key)
			assertOptionError(t, tc.err, err, i)
		}
	})

	t.Run("ErrorMessage", func(t *testing.T) {
		// The parse error is joined to ErrInvalidOption so the cause is in the message.
		_, err := dsn.Options{"foo": "invalid"}.Int("foo")
		assert.EqualError(t, err, "invalid dsn option value\nstrconv.Atoi: parsing \"invalid\": invalid syntax", "the parse error should be joined to ErrInvalidOption")
	})
}

// Checks that err is nil if expected is nil, otherwise that err is the expected error.
func assertOptionError(t *testing.T, expected, err error, i int) {
	t.Helper()
	if expected == nil {
		assert.Ok(t, err, "test case %d: expected no error", i)
		return
	}
	assert.ErrorIs(t, err, expected, "test case %d: wrong error", i)
}
