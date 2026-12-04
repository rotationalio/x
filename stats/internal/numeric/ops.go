// Package numeric provides the arithmetic, range, conversion, and serialization
// tools used by stats. [For] builds and caches immutable type-specific [Ops]
// tables for range calculation, exact extremum conversion, and legacy decoding.
// [AddOverflow] and [MultiplyOverflow] provide saturating float64 arithmetic
// with IEEE-754 overflow reporting; the JSON helpers preserve numeric tokens and
// encode non-finite float values as reserved strings.
package numeric

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"sync"

	"go.rtnl.ai/x/stats/errors"
)

// The numeric type set accepted by stats.Statistics.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Immutable type-specific arithmetic and conversions for summaries of T.
// Values returned by [For] are shared among summaries of that type.
type Ops[T Number] struct {
	rangeValues    func(maximum, minimum T) float64
	formatExtremum func(T) any
	parseExtremum  func(json.RawMessage) (T, error)
	encodeExtremum func(T) uint64
	decodeExtremum func(uint64) T
	fromLegacy     func(float64) T
}

// A cache entry builds its operations table at most once under concurrent access.
type cacheEntry struct {
	once sync.Once
	ops  any
}

// Operation tables shared by exact Go type.
var operationsCache sync.Map

// Retrieves the shared operations table for T. Named numeric types receive
// their own table, and concurrent first calls classify each concrete type only once.
func For[T Number]() *Ops[T] {
	typeOfT := reflect.TypeFor[T]()

	// Look up first so a cached type does not allocate a discarded entry.
	entryValue, ok := operationsCache.Load(typeOfT)
	if !ok {
		entryValue, _ = operationsCache.LoadOrStore(typeOfT, &cacheEntry{})
	}

	entry := entryValue.(*cacheEntry)
	entry.once.Do(func() {
		entry.ops = buildOps[T](typeOfT)
	})
	return entry.ops.(*Ops[T])
}

// Computes maximum minus minimum without wrapping integer differences.
func (ops *Ops[T]) Range(maximum, minimum T) float64 {
	return ops.rangeValues(maximum, minimum)
}

// Formats an extremum without losing integer precision.
func (ops *Ops[T]) JSONExtremum(value T) any {
	return ops.formatExtremum(value)
}

// Decodes an extremum while preserving exact integer tokens.
func (ops *Ops[T]) ParseJSONExtremum(data json.RawMessage) (T, error) {
	return ops.parseExtremum(data)
}

// Stores integer bits or a float's IEEE-754 representation.
func (ops *Ops[T]) EncodeExtremum(value T) uint64 {
	return ops.encodeExtremum(value)
}

// Interprets stored bits according to T's numeric kind.
func (ops *Ops[T]) DecodeExtremum(value uint64) T {
	return ops.decodeExtremum(value)
}

// Converts an old float-encoded extremum, clamping integer bounds.
func (ops *Ops[T]) LegacyExtremum(value float64) T {
	return ops.fromLegacy(value)
}

// Finite values are JSON numbers; non-finite values use string tokens.
func JSONFloat(value float64) any {
	switch {
	case math.IsNaN(value):
		return "NaN"
	case math.IsInf(value, 1):
		return "Infinity"
	case math.IsInf(value, -1):
		return "-Infinity"
	default:
		return json.Number(strconv.FormatFloat(value, 'f', -1, 64))
	}
}

// Parses a JSON integer value.
func ParseJSONInteger(data json.RawMessage) (int64, error) {
	var value json.Number
	if err := json.Unmarshal(data, &value); err != nil {
		return 0, err
	}
	return value.Int64()
}

// IsJSONSpecialFloat reports whether data is a reserved non-finite float string.
func IsJSONSpecialFloat(data json.RawMessage) bool {
	value := bytes.TrimSpace(data)
	if len(value) == 0 || value[0] != '"' {
		return false
	}
	var special string
	if err := json.Unmarshal(value, &special); err != nil {
		return false
	}
	return special == "NaN" || special == "Infinity" || special == "-Infinity"
}

// JSON numbers and the package's reserved non-finite strings decode to float64.
func ParseJSONFloat(data json.RawMessage) (float64, error) {
	value := bytes.TrimSpace(data)
	if len(value) > 0 && value[0] == '"' {
		var special string
		if err := json.Unmarshal(value, &special); err != nil {
			return 0, err
		}
		switch special {
		case "NaN":
			return math.NaN(), nil
		case "Infinity":
			return math.Inf(1), nil
		case "-Infinity":
			return math.Inf(-1), nil
		default:
			return 0, errors.NewErrInvalidFloatingPointValue(special)
		}
	}

	var number json.Number
	if err := json.Unmarshal(value, &number); err != nil {
		return 0, err
	}
	parsed, err := number.Float64()
	if errors.Is(err, strconv.ErrRange) && math.IsInf(parsed, 0) {
		return parsed, nil
	}
	return parsed, err
}

// Reflection is confined to this construction path, which binds T's kind to
// its conversions.
func buildOps[T Number](typeOfT reflect.Type) *Ops[T] {
	ops := &Ops[T]{}
	switch typeOfT.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		bits := typeOfT.Bits()
		minimum, maximum := signedBounds(bits)
		ops.rangeValues = func(maximum, minimum T) float64 {
			return float64(uint64(int64(maximum)) - uint64(int64(minimum)))
		}
		ops.formatExtremum = func(value T) any {
			return json.Number(strconv.FormatInt(int64(value), 10))
		}
		ops.parseExtremum = func(data json.RawMessage) (T, error) {
			return parseSignedJSON[T](data, bits, minimum, maximum)
		}
		ops.encodeExtremum = func(value T) uint64 { return uint64(int64(value)) }
		ops.decodeExtremum = func(value uint64) T { return T(int64(value)) }
		ops.fromLegacy = func(value float64) T { return clampSigned[T](value, minimum, maximum) }
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		bits := typeOfT.Bits()
		maximum := unsignedMaximum(bits)
		ops.rangeValues = func(maximum, minimum T) float64 {
			return float64(uint64(maximum) - uint64(minimum))
		}
		ops.formatExtremum = func(value T) any {
			return json.Number(strconv.FormatUint(uint64(value), 10))
		}
		ops.parseExtremum = func(data json.RawMessage) (T, error) {
			return parseUnsignedJSON[T](data, bits, maximum)
		}
		ops.encodeExtremum = func(value T) uint64 { return uint64(value) }
		ops.decodeExtremum = func(value uint64) T { return T(value) }
		ops.fromLegacy = func(value float64) T { return clampUnsigned[T](value, maximum) }
	case reflect.Float32, reflect.Float64:
		ops.rangeValues = func(maximum, minimum T) float64 {
			maxValue, minValue := float64(maximum), float64(minimum)
			difference := maxValue - minValue
			if math.IsInf(difference, 1) && isFinite(maxValue) && isFinite(minValue) {
				return math.MaxFloat64
			}
			return difference
		}
		ops.formatExtremum = func(value T) any { return JSONFloat(float64(value)) }
		ops.parseExtremum = func(data json.RawMessage) (T, error) {
			value, err := ParseJSONFloat(data)
			return T(value), err
		}
		ops.encodeExtremum = func(value T) uint64 { return math.Float64bits(float64(value)) }
		ops.decodeExtremum = func(value uint64) T { return T(math.Float64frombits(value)) }
		ops.fromLegacy = func(value float64) T { return T(value) }
	default:
		panic(fmt.Sprintf("numeric: unsupported numeric type %s", typeOfT))
	}
	return ops
}
