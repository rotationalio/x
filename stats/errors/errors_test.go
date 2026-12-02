package errors_test

import (
	"encoding/json"
	"strconv"
	"testing"

	"go.rtnl.ai/x/assert"
	"go.rtnl.ai/x/stats"
	"go.rtnl.ai/x/stats/errors"
)

// Ensure typed error messages are formatted correctly.
func TestTypedErrorMessages(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{name: "unsupported JSON version", err: errors.NewErrUnsupportedJSONVersion(2), want: "stats: unsupported JSON version 2"},
		{name: "missing JSON field", err: errors.NewErrMissingJSONField("minimum"), want: "missing minimum field"},
		{name: "unsupported binary version", err: errors.NewErrUnsupportedBinaryVersion(2), want: "stats: unsupported binary version 2"},
		{name: "unsupported binary flags", err: errors.NewErrUnsupportedBinaryFlags(4), want: "stats: unsupported binary flags 4"},
		{name: "invalid JSON version", err: errors.NewErrInvalidJSONVersion(strconv.ErrSyntax), want: "stats: invalid JSON version: invalid syntax"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.EqualError(t, tc.err, tc.want)
		})
	}
}

// Ensure we can unwrap the underlying JSON error.
func TestErrInvalidJSONVersionUnwrap(t *testing.T) {
	got := errors.NewErrInvalidJSONVersion(strconv.ErrSyntax)

	var typed *errors.ErrInvalidJSONVersion
	assert.ErrorAs(t, got, &typed)
	assert.Equal(t, strconv.ErrSyntax, typed.Cause)
	assert.ErrorIs(t, got, strconv.ErrSyntax)
}

// Ensure JSON decoding returns our typed errors.
func TestJSONDecodingReturnsTypedErrors(t *testing.T) {
	t.Run("unsupported version", func(t *testing.T) {
		var got stats.Statistics[float64]
		err := json.Unmarshal([]byte(`{"version":2,"samples":0,"total":0,"squares":0,"maximum":0,"minimum":0}`), &got)

		var typed *errors.ErrUnsupportedJSONVersion
		assert.ErrorAs(t, err, &typed)
		assert.Equal(t, int64(2), typed.Version)
	})

	t.Run("invalid version", func(t *testing.T) {
		var got stats.Statistics[float64]
		err := json.Unmarshal([]byte(`{"version":1.5,"samples":0,"total":0,"squares":0,"maximum":0,"minimum":0}`), &got)

		var typed *errors.ErrInvalidJSONVersion
		assert.ErrorAs(t, err, &typed)
		assert.ErrorIs(t, err, strconv.ErrSyntax)
	})

	t.Run("missing field", func(t *testing.T) {
		var got stats.Statistics[float64]
		err := json.Unmarshal([]byte(`{"samples":0,"total":0,"squares":0,"maximum":0}`), &got)

		var typed *errors.ErrMissingJSONField
		assert.ErrorAs(t, err, &typed)
		assert.Equal(t, "minimum", typed.Field)
	})

	t.Run("version must be numeric", func(t *testing.T) {
		var got stats.Statistics[float64]
		err := json.Unmarshal([]byte(`{"version":"1","samples":0,"total":0,"squares":0,"maximum":0,"minimum":0}`), &got)

		assert.ErrorIs(t, err, errors.ErrJSONVersionMustBeNumber)
	})

	t.Run("sample count must be integer", func(t *testing.T) {
		var got stats.Statistics[float64]
		err := json.Unmarshal([]byte(`{"samples":"0","total":0,"squares":0,"maximum":0,"minimum":0}`), &got)

		assert.ErrorIs(t, err, errors.ErrSamplesMustBeJSONInteger)
	})

	t.Run("trailing JSON value", func(t *testing.T) {
		var got stats.Statistics[float64]
		err := got.UnmarshalJSON([]byte(`{"samples":0,"total":0,"squares":0,"maximum":0,"minimum":0} {}`))

		assert.ErrorIs(t, err, errors.ErrUnexpectedTrailingJSONValue)
	})
}

// Ensure binary decoding returns our typed errors.
func TestBinaryDecodingReturnsTypedErrors(t *testing.T) {
	t.Run("unsupported version", func(t *testing.T) {
		data := make([]byte, 42)
		data[0] = 2
		var got stats.Statistics[float64]
		err := got.UnmarshalBinary(data)

		var typed *errors.ErrUnsupportedBinaryVersion
		assert.ErrorAs(t, err, &typed)
		assert.Equal(t, byte(2), typed.Version)
	})

	t.Run("unsupported flags", func(t *testing.T) {
		data := make([]byte, 42)
		data[0] = 1
		data[1] = 4
		var got stats.Statistics[float64]
		err := got.UnmarshalBinary(data)

		var typed *errors.ErrUnsupportedBinaryFlags
		assert.ErrorAs(t, err, &typed)
		assert.Equal(t, byte(4), typed.Flags)
	})

	t.Run("wrong size", func(t *testing.T) {
		var got stats.Statistics[float64]
		assert.ErrorIs(t, got.UnmarshalBinary(make([]byte, 41)), errors.ErrBinaryDataWrongSize)
	})

	t.Run("wrong SQL source type", func(t *testing.T) {
		var got stats.Statistics[float64]
		assert.ErrorIs(t, got.Scan("not bytes"), errors.ErrSourceValueMustBeByteSlice)
	})
}
