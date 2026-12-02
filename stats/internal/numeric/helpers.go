package numeric

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
)

// Excludes existing infinities and NaN from finite-operand overflow handling.
func isFinite(value float64) bool {
	return !math.IsInf(value, 0) && !math.IsNaN(value)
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

// Provides inclusive signed integer limits for the requested width.
func signedBounds(bits int) (minimum, maximum int64) {
	maximum = int64(^uint64(0) >> 1)
	if bits < 64 {
		maximum = (int64(1) << (bits - 1)) - 1
	}
	return -maximum - 1, maximum
}

// Returns the largest unsigned integer representable at the requested width.
func unsignedMaximum(bits int) uint64 {
	if bits == 64 {
		return ^uint64(0)
	}
	return (uint64(1) << bits) - 1
}
