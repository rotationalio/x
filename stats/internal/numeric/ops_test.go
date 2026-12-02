package numeric_test

import (
	"encoding/json"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"sync"
	"testing"

	"go.rtnl.ai/x/assert"
	"go.rtnl.ai/x/stats/errors"
	"go.rtnl.ai/x/stats/internal/numeric"
)

// A named integer type gives the cache test a distinct concrete key.
type cacheProbe int32

// A fresh unsigned type isolates concurrent first initialization.
type concurrentProbe uint16

// Shared tables are reused for one concrete type, including concurrent first access.
func TestFor(t *testing.T) {
	// Repeated and distinct lookups establish the cache's type-key behavior.
	first := numeric.For[int64]()
	assert.Equal(t, first, numeric.For[int64](), "repeated lookups for int64 must return the same operations")

	named := numeric.For[cacheProbe]()
	assert.NotEqual(t, first, named, "different concrete numeric types must have separate operation tables")

	// A new named type ensures goroutines race on the initial table construction.
	const workers = 16
	results := make(chan *numeric.Ops[concurrentProbe], workers)
	var wait sync.WaitGroup
	wait.Add(workers)
	for range workers {
		go func() {
			defer wait.Done()
			results <- numeric.For[concurrentProbe]()
		}()
	}
	wait.Wait()
	close(results)
	var shared *numeric.Ops[concurrentProbe]
	for got := range results {
		if shared == nil {
			shared = got
			continue
		}
		assert.Equal(t, shared, got, "concurrent lookups must return the initialized shared table")
	}
}

// Finite JSON numbers and reserved non-finite strings have stable encodings.
func TestJSONFloat(t *testing.T) {
	cases := []struct {
		name  string
		value float64
		want  any
	}{
		{name: "finite", value: 1.25, want: json.Number("1.25")},
		{name: "NaN", value: math.NaN(), want: "NaN"},
		{name: "positive infinity", value: math.Inf(1), want: "Infinity"},
		{name: "negative infinity", value: math.Inf(-1), want: "-Infinity"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := numeric.JSONFloat(tc.value); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("JSONFloat(%v) = %#v, want %#v", tc.value, got, tc.want)
			}
		})
	}
}

// JSON numeric tokens, overflow, and reserved strings decode without losing their meaning.
func TestParseJSONFloat(t *testing.T) {
	cases := []struct {
		name                 string
		input                string
		want                 float64
		wantErr              bool
		wantInvalidFloatType bool
	}{
		{name: "finite", input: `1.25`, want: 1.25},
		{name: "NaN", input: `"NaN"`, want: math.NaN()},
		{name: "positive infinity", input: `"Infinity"`, want: math.Inf(1)},
		{name: "negative infinity", input: `"-Infinity"`, want: math.Inf(-1)},
		{name: "overflowing exponent", input: `1e400`, want: math.Inf(1)},
		{name: "underflowing exponent", input: `1e-4000`, want: 0},
		{name: "malformed quoted value", input: `"unterminated`, wantErr: true},
		{name: "invalid string", input: `"not a float"`, wantErr: true, wantInvalidFloatType: true},
		{name: "non-number token", input: `true`, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := numeric.ParseJSONFloat(json.RawMessage(tc.input))
			if (err != nil) != tc.wantErr {
				t.Fatalf("ParseJSONFloat(%s) error = %v, wantErr %t", tc.input, err, tc.wantErr)
			}
			if err != nil {
				if tc.wantInvalidFloatType {
					var typed *errors.ErrInvalidFloatingPointValue
					assert.ErrorAs(t, err, &typed, "ParseJSONFloat(%s)", tc.input)
					assert.Equal(t, "not a float", typed.Value)
				}
				return
			}
			if math.IsNaN(tc.want) {
				if !math.IsNaN(got) {
					t.Fatalf("ParseJSONFloat(%s) = %v, want NaN", tc.input, got)
				}
				return
			}
			if got != tc.want {
				t.Fatalf("ParseJSONFloat(%s) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

// Signed and unsigned extrema preserve exact integers and clamp legacy values safely.
func TestParseJSONExtremum(t *testing.T) {
	t.Run("Signed", func(t *testing.T) {
		cases := []struct {
			name    string
			input   string
			want    int16
			wantErr bool
		}{
			{name: "minimum", input: `-32768`, want: -32768},
			{name: "maximum", input: `32767`, want: 32767},
			{name: "above maximum", input: `32768`, want: 32767},
			{name: "below minimum", input: `-32769`, want: -32768},
			{name: "positive fraction", input: `1.9`, want: 1},
			{name: "negative fraction", input: `-1.9`, want: -1},
			{name: "overflowing exponent", input: `1e400`, want: 32767},
			{name: "underflowing exponent", input: `1e-4000`, want: 0},
			{name: "positive infinity", input: `"Infinity"`, want: 32767},
			{name: "negative infinity", input: `"-Infinity"`, want: -32768},
			{name: "NaN", input: `"NaN"`, want: 0},
			{name: "invalid string", input: `"invalid"`, wantErr: true},
			{name: "invalid JSON value", input: `true`, wantErr: true},
		}
		ops := numeric.For[int16]()
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := ops.ParseJSONExtremum(json.RawMessage(tc.input))
				if (err != nil) != tc.wantErr {
					t.Fatalf("ParseJSONExtremum(%s) error = %v, wantErr %t", tc.input, err, tc.wantErr)
				}
				if err == nil && got != tc.want {
					t.Fatalf("ParseJSONExtremum(%s) = %d, want %d", tc.input, got, tc.want)
				}
			})
		}
	})

	t.Run("Unsigned", func(t *testing.T) {
		cases := []struct {
			name    string
			input   string
			want    uint8
			wantErr bool
		}{
			{name: "zero", input: `0`, want: 0},
			{name: "maximum", input: `255`, want: 255},
			{name: "above maximum", input: `256`, want: 255},
			{name: "negative integer", input: `-1`, want: 0},
			{name: "positive fraction", input: `1.9`, want: 1},
			{name: "negative fraction", input: `-1.9`, want: 0},
			{name: "overflowing exponent", input: `1e400`, want: 255},
			{name: "underflowing exponent", input: `1e-4000`, want: 0},
			{name: "positive infinity", input: `"Infinity"`, want: 255},
			{name: "negative infinity", input: `"-Infinity"`, want: 0},
			{name: "NaN", input: `"NaN"`, want: 0},
			{name: "invalid string", input: `"invalid"`, wantErr: true},
			{name: "invalid JSON value", input: `true`, wantErr: true},
		}
		ops := numeric.For[uint8]()
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := ops.ParseJSONExtremum(json.RawMessage(tc.input))
				if (err != nil) != tc.wantErr {
					t.Fatalf("ParseJSONExtremum(%s) error = %v, wantErr %t", tc.input, err, tc.wantErr)
				}
				if err == nil && got != tc.want {
					t.Fatalf("ParseJSONExtremum(%s) = %d, want %d", tc.input, got, tc.want)
				}
			})
		}
	})
}

// Legacy float extrema clamp to integer bounds and retain float values as floats.
func TestLegacyExtremum(t *testing.T) {
	t.Run("Signed", func(t *testing.T) {
		ops := numeric.For[int8]()
		cases := []struct {
			name  string
			value float64
			want  int8
		}{
			{name: "in range", value: 3.9, want: 3},
			{name: "below range", value: math.Inf(-1), want: -128},
			{name: "above range", value: math.Inf(1), want: 127},
			{name: "NaN", value: math.NaN(), want: 0},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if got := ops.LegacyExtremum(tc.value); got != tc.want {
					t.Fatalf("LegacyExtremum(%v) = %d, want %d", tc.value, got, tc.want)
				}
			})
		}
	})

	t.Run("Unsigned", func(t *testing.T) {
		ops := numeric.For[uint8]()
		cases := []struct {
			name  string
			value float64
			want  uint8
		}{
			{name: "in range", value: 3.9, want: 3},
			{name: "negative", value: -1, want: 0},
			{name: "above range", value: math.Inf(1), want: 255},
			{name: "NaN", value: math.NaN(), want: 0},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if got := ops.LegacyExtremum(tc.value); got != tc.want {
					t.Fatalf("LegacyExtremum(%v) = %d, want %d", tc.value, got, tc.want)
				}
			})
		}
	})

	t.Run("Float", func(t *testing.T) {
		if got := numeric.For[float32]().LegacyExtremum(1.5); got != 1.5 {
			t.Fatalf("LegacyExtremum(1.5) = %v, want 1.5", got)
		}
	})
}

// Integer operation tables preserve boundaries for widths not exercised elsewhere.
func TestIntegerOpsWidths(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	minimumInt16, maximumInt16 := int16(-1<<15), int16(1<<15-1)
	minimumInt32, maximumInt32 := int32(-1<<31), int32(1<<31-1)
	maximumUint := ^uint(0)
	maximumUint16 := ^uint16(0)
	maximumUint32 := ^uint32(0)
	minimumUint64, maximumUint64 := uint64(0), ^uint64(0)

	cases := []struct {
		name string
		run  func(*testing.T)
	}{
		{
			name: "int",
			run: func(t *testing.T) {
				checkIntegerOps(t, minInt, maxInt,
					strconv.FormatInt(int64(minInt), 10),
					strconv.FormatInt(int64(maxInt), 10))
			},
		},
		{
			name: "int16",
			run: func(t *testing.T) {
				checkIntegerOps(t, minimumInt16, maximumInt16, "-32768", "32767")
			},
		},
		{
			name: "int32",
			run: func(t *testing.T) {
				checkIntegerOps(t, minimumInt32, maximumInt32,
					strconv.FormatInt(int64(minimumInt32), 10),
					strconv.FormatInt(int64(maximumInt32), 10))
			},
		},
		{
			name: "uint",
			run: func(t *testing.T) {
				checkIntegerOps(t, uint(0), maximumUint,
					"0", strconv.FormatUint(uint64(maximumUint), 10))
			},
		},
		{
			name: "uint16",
			run: func(t *testing.T) {
				checkIntegerOps(t, uint16(0), maximumUint16,
					"0", strconv.FormatUint(uint64(maximumUint16), 10))
			},
		},
		{
			name: "uint32",
			run: func(t *testing.T) {
				checkIntegerOps(t, uint32(0), maximumUint32,
					"0", strconv.FormatUint(uint64(maximumUint32), 10))
			},
		},
		{
			name: "uint64",
			run: func(t *testing.T) {
				checkIntegerOps(t, minimumUint64, maximumUint64,
					"0", strconv.FormatUint(maximumUint64, 10))
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

// JSON and binary extrema retain each integer type's exact minimum and maximum.
func checkIntegerOps[T numeric.Number](t *testing.T, minimum, maximum T, minimumText, maximumText string) {
	t.Helper()
	ops := numeric.For[T]()
	values := []struct {
		value T
		text  string
	}{
		{value: minimum, text: minimumText},
		{value: maximum, text: maximumText},
	}

	// Exercise exact JSON and binary conversions at both type boundaries.
	for _, tc := range values {
		formatted, ok := ops.JSONExtremum(tc.value).(json.Number)
		if !ok || formatted.String() != tc.text {
			t.Fatalf("JSONExtremum(%v) = %v, want %s", tc.value, formatted, tc.text)
		}

		parsed, err := ops.ParseJSONExtremum(json.RawMessage(tc.text))
		if err != nil {
			t.Fatalf("ParseJSONExtremum(%s): %v", tc.text, err)
		}
		if parsed != tc.value {
			t.Fatalf("ParseJSONExtremum(%s) = %v, want %v", tc.text, parsed, tc.value)
		}

		decoded := ops.DecodeExtremum(ops.EncodeExtremum(tc.value))
		if decoded != tc.value {
			t.Fatalf("binary extrema round-trip of %v = %v", tc.value, decoded)
		}
	}

	// Derive the expected full-width range independently of the operations table.
	minimumInteger, ok := new(big.Int).SetString(minimumText, 10)
	if !ok {
		t.Fatalf("parse minimum %q as big.Int", minimumText)
	}
	maximumInteger, ok := new(big.Int).SetString(maximumText, 10)
	if !ok {
		t.Fatalf("parse maximum %q as big.Int", maximumText)
	}
	difference := new(big.Int).Sub(maximumInteger, minimumInteger)
	wantRange, _ := new(big.Float).SetPrec(128).SetInt(difference).Float64()
	if got := ops.Range(maximum, minimum); got != wantRange {
		t.Fatalf("Range(%v, %v) = %v, want %v", maximum, minimum, got, wantRange)
	}
}
