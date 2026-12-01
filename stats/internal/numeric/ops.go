// Package numeric provides cached, type-specific operations for stats summaries.
// It classifies each supported concrete numeric type once and shares its immutable
// operation table across summaries of that type.
package numeric

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"sync"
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
	entryValue, _ := operationsCache.LoadOrStore(typeOfT, &cacheEntry{})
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
			return 0, fmt.Errorf("stats: invalid floating-point value %q", special)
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

// Signed integer extrema retain exact tokens and clamp legacy out-of-range values.
func parseSignedJSON[T Number](data json.RawMessage, bits int, minimum, maximum int64) (T, error) {
	var zero T
	value := bytes.TrimSpace(data)
	if len(value) > 0 && value[0] == '"' {
		parsed, err := ParseJSONFloat(value)
		if err != nil {
			return zero, err
		}
		return clampSigned[T](parsed, minimum, maximum), nil
	}

	var number json.Number
	if err := json.Unmarshal(value, &number); err != nil {
		return zero, err
	}
	text := number.String()
	if strings.ContainsAny(text, ".eE") {
		parsed, err := number.Float64()
		if errors.Is(err, strconv.ErrRange) && math.IsInf(parsed, 0) {
			return clampSigned[T](parsed, minimum, maximum), nil
		}
		if err != nil {
			return zero, err
		}
		return clampSigned[T](parsed, minimum, maximum), nil
	}

	parsed, err := strconv.ParseInt(text, 10, bits)
	if errors.Is(err, strconv.ErrRange) {
		if strings.HasPrefix(text, "-") {
			return T(minimum), nil
		}
		return T(maximum), nil
	}
	if err != nil {
		return zero, err
	}
	return T(parsed), nil
}

// Unsigned integer extrema retain exact tokens and clamp legacy out-of-range values.
func parseUnsignedJSON[T Number](data json.RawMessage, bits int, maximum uint64) (T, error) {
	var zero T
	value := bytes.TrimSpace(data)
	if len(value) > 0 && value[0] == '"' {
		parsed, err := ParseJSONFloat(value)
		if err != nil {
			return zero, err
		}
		return clampUnsigned[T](parsed, maximum), nil
	}

	var number json.Number
	if err := json.Unmarshal(value, &number); err != nil {
		return zero, err
	}
	text := number.String()
	if strings.ContainsAny(text, ".eE") {
		parsed, err := number.Float64()
		if errors.Is(err, strconv.ErrRange) && math.IsInf(parsed, 0) {
			return clampUnsigned[T](parsed, maximum), nil
		}
		if err != nil {
			return zero, err
		}
		return clampUnsigned[T](parsed, maximum), nil
	}
	if strings.HasPrefix(text, "-") {
		return T(0), nil
	}

	parsed, err := strconv.ParseUint(text, 10, bits)
	if errors.Is(err, strconv.ErrRange) {
		return T(maximum), nil
	}
	if err != nil {
		return zero, err
	}
	return T(parsed), nil
}

// Floating-point legacy values are mapped into T's signed integer range.
func clampSigned[T Number](value float64, minimum, maximum int64) T {
	if math.IsNaN(value) {
		return T(0)
	}
	if value <= float64(minimum) {
		return T(minimum)
	}
	if value >= float64(maximum) {
		return T(maximum)
	}
	return T(int64(value))
}

// Floating-point legacy values are mapped into T's unsigned integer range.
func clampUnsigned[T Number](value float64, maximum uint64) T {
	if math.IsNaN(value) || value <= 0 {
		return T(0)
	}
	if value >= float64(maximum) {
		return T(maximum)
	}
	return T(uint64(value))
}

// Inclusive signed integer limits for the given width.
func signedBounds(bits int) (minimum, maximum int64) {
	maximum = int64(^uint64(0) >> 1)
	if bits < 64 {
		maximum = (int64(1) << (bits - 1)) - 1
	}
	return -maximum - 1, maximum
}

// The largest unsigned integer representable at the given width.
func unsignedMaximum(bits int) uint64 {
	if bits == 64 {
		return ^uint64(0)
	}
	return (uint64(1) << bits) - 1
}

// Finite operands exclude existing infinities and NaN.
func isFinite(value float64) bool {
	return !math.IsInf(value, 0) && !math.IsNaN(value)
}
