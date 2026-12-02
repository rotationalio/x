/*
Package stats computes descriptive statistics incrementally as samples arrive,
without retaining the samples themselves. [Statistics] tracks the sample count,
total, sum of squares, and observed extrema, and exposes the mean, variance,
standard deviation, and range.

The zero value of Statistics is ready to use. Finite aggregate arithmetic that
produces an IEEE-754 overflow saturates at the corresponding float64 limit;
[Statistics.Overflow] reports total and square-sum overflow independently.
Statistics is not safe for concurrent use; protect it with a mutex when updates
may happen concurrently.
*/
package stats

import (
	"bytes"
	"database/sql/driver"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"

	"go.rtnl.ai/x/stats/errors"
	"go.rtnl.ai/x/stats/internal/numeric"
)

// Number is an interface that allows for both integer and floating-point computation.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Selects which aggregate overflow flags to inspect.
type OverflowMask uint8

const (
	// Selects total overflow and occupies bit 0 in binary payloads.
	OverflowTotal OverflowMask = 1 << iota
	// Selects square-sum overflow and occupies bit 1 in binary payloads.
	OverflowSquaresSum
	// Combines total and square-sum overflow for callers checking variance.
	OverflowVariance OverflowMask = OverflowTotal | OverflowSquaresSum
	// Combines total and square-sum overflow for callers checking standard deviation.
	OverflowStdDev OverflowMask = OverflowTotal | OverflowSquaresSum
)

// Accumulates descriptive aggregates without retaining individual samples.
// The zero value is ready to use; type-specific operations are cached on the
// first range or serialization call. Concurrent use requires external locking.
type Statistics[T Number] struct {
	samples  int64        // the number of samples seen
	total    float64      // the sum of all samples
	squares  float64      // the sum of the squares of all samples
	maximum  T            // the maximum sample seen
	minimum  T            // the minimum sample seen
	overflow OverflowMask // sticky total and square-sum overflow flags

	ops *numeric.Ops[T] // the numeric operations for T
}

// New creates a summary and adds the supplied initial samples.
func New[T Number](samples ...T) *Statistics[T] {
	summary := &Statistics[T]{ops: numeric.For[T]()}
	summary.Update(samples...)
	return summary
}

// Lazily attaches the shared immutable operations for T to the summary.
func (s *Statistics[T]) numericOps() *numeric.Ops[T] {
	if s.ops == nil {
		s.ops = numeric.For[T]()
	}
	return s.ops
}

// Update the underlying statistical distribution with one or more samples.
func (s *Statistics[T]) Update(samples ...T) {
	for _, sample := range samples {
		s.samples++
		var totalOverflow, squareSumOverflow bool
		s.total, totalOverflow = numeric.AddOverflow(s.total, float64(sample))
		square, multiplicationOverflow := numeric.MultiplyOverflow(float64(sample), float64(sample))
		s.squares, squareSumOverflow = numeric.AddOverflow(s.squares, square)
		if totalOverflow {
			s.overflow |= OverflowTotal
		}
		if multiplicationOverflow || squareSumOverflow {
			s.overflow |= OverflowSquaresSum
		}

		// If this is our first sample, then this value is both our maximum and minimum
		// value, otherwise perform comparisons.
		if s.samples == 1 {
			s.maximum = sample
			s.minimum = sample
		} else {
			if sample > s.maximum {
				s.maximum = sample
			}
			if sample < s.minimum {
				s.minimum = sample
			}
		}
	}
}

//===========================================================================
// Distribution Accessors
//===========================================================================

// N returns the number of samples observed.
func (s *Statistics[T]) N() int64 {
	return s.samples
}

// Returns the accumulated sum, saturated at float64's finite limit when an
// addition overflows. Integer totals may be approximate beyond exact precision.
func (s *Statistics[T]) Total() float64 {
	return s.total
}

// Reports whether any aggregate overflowed, or whether any selected mask is
// set. With no masks, both [OverflowTotal] and [OverflowSquaresSum] are checked;
// multiple masks are combined.
func (s *Statistics[T]) Overflow(mask ...OverflowMask) bool {
	if len(mask) == 0 {
		return s.overflow != 0
	}

	var selected OverflowMask
	for _, value := range mask {
		selected |= value
	}
	return s.overflow&selected != 0
}

// Mean returns the average for all samples, computed as the sum of values
// divided by the total number of samples seen. If no samples have been added
// then this function returns 0.0. Note that 0.0 is a valid mean and does
// not necessarily mean that no samples have been tracked.
func (s *Statistics[T]) Mean() float64 {
	if s.samples > 0 {
		return s.total / float64(s.samples)
	}
	return 0.0
}

// Computes the sample variance, returning MaxFloat64 if total or square-sum
// arithmetic overflowed. [OverflowVariance] combines both relevant masks for
// [Statistics.Overflow]. Fewer than two samples yield zero variance otherwise.
func (s *Statistics[T]) Variance() float64 {
	if s.Overflow(OverflowTotal, OverflowSquaresSum) {
		return math.MaxFloat64
	}
	if s.samples < 2 {
		return 0
	}

	n := float64(s.samples)
	numerator := n*s.squares - s.total*s.total
	denominator := n * (n - 1)
	return numerator / denominator
}

// Returns the square root of the sample variance. Either total or square-sum
// overflow can affect this value; [OverflowStdDev] combines both relevant masks
// for [Statistics.Overflow]. Fewer than two samples yield zero.
func (s *Statistics[T]) StdDev() float64 {
	if s.samples > 1 {
		return math.Sqrt(s.Variance())
	}
	return 0.0
}

// Maximum returns the maximum value of samples seen. If no samples have been
// added to the dataset, then this function returns 0.0.
func (s *Statistics[T]) Maximum() T {
	return s.maximum
}

// Minimum returns the minimum value of samples seen. If no samples have been
// added to the dataset, then this function returns 0.0.
func (s *Statistics[T]) Minimum() T {
	return s.minimum
}

// The maximum-minus-minimum difference is returned as float64. Integer
// differences can be inexact for large integers, and overflowing float ranges
// saturate at [math.MaxFloat64]. If no samples have been added, or the minimum
// and maximum are equal, the result is zero.
func (s *Statistics[T]) Range() float64 {
	return s.numericOps().Range(s.maximum, s.minimum)
}

//===========================================================================
// Helpers
//===========================================================================

// Append another statistics object to the current statistics object,
// incrementing the distribution from the other object.
func (s *Statistics[T]) Append(o *Statistics[T]) {
	if o.samples == 0 {
		// Empty summaries have no numeric contribution, but may carry prior
		// overflow state.
		s.overflow |= o.overflow
		return
	}

	if s.samples == 0 {
		s.maximum = o.maximum
		s.minimum = o.minimum
	} else {
		if o.maximum > s.maximum {
			s.maximum = o.maximum
		}
		if o.minimum < s.minimum {
			s.minimum = o.minimum
		}
	}

	var totalOverflow, squareSumOverflow bool
	s.total, totalOverflow = numeric.AddOverflow(s.total, o.total)
	s.squares, squareSumOverflow = numeric.AddOverflow(s.squares, o.squares)
	s.overflow |= o.overflow
	if totalOverflow {
		s.overflow |= OverflowTotal
	}
	if squareSumOverflow {
		s.overflow |= OverflowSquaresSum
	}
	s.samples += o.samples
}

// Returns True if the statistics object is zero-valued.
func (s *Statistics[T]) IsZero() bool {
	return s.samples == 0 && s.total == 0 && s.squares == 0 && s.maximum == 0 && s.minimum == 0 && s.overflow == 0
}

//===========================================================================
// JSON Serialization
//===========================================================================

const jsonVersion = 1

// Holds JSON tokens without losing integer precision or non-finite float strings.
type wireStatsJSON[T Number] struct {
	Samples            json.RawMessage `json:"samples"`
	Total              json.RawMessage `json:"total"`
	Squares            json.RawMessage `json:"squares"`
	Maximum            json.RawMessage `json:"maximum"`
	Minimum            json.RawMessage `json:"minimum"`
	Mean               json.RawMessage `json:"mean"`
	StdDev             json.RawMessage `json:"stddev"`
	Variance           json.RawMessage `json:"variance"`
	Range              json.RawMessage `json:"range"`
	OverflowTotal      bool            `json:"overflow_total"`
	OverflowSquaresSum bool            `json:"overflow_squares_sum"`
	Version            json.RawMessage `json:"version"`
}

// Converts the wire representation into stored aggregates and extrema.
func (wire wireStatsJSON[T]) Statistics() (decoded *Statistics[T], err error) {
	// Validate the optional version before converting any wire values.
	if len(wire.Version) > 0 {
		raw := bytes.TrimSpace(wire.Version)
		if len(raw) > 0 && raw[0] == '"' {
			return nil, errors.ErrJSONVersionMustBeNumber
		}
		var version json.Number
		if err := json.Unmarshal(raw, &version); err != nil {
			return nil, errors.NewErrInvalidJSONVersion(err)
		}
		decodedVersion, err := version.Int64()
		if err != nil {
			return nil, errors.NewErrInvalidJSONVersion(err)
		}
		if decodedVersion != jsonVersion {
			return nil, errors.NewErrUnsupportedJSONVersion(decodedVersion)
		}
	}

	// Check required fields and validate numeric tokens, allowing reserved
	// strings only for float fields.
	for _, field := range []struct {
		name     string
		value    json.RawMessage
		typ      string
		required bool
	}{
		{name: "samples", value: wire.Samples, typ: "integer", required: true},
		{name: "total", value: wire.Total, typ: "float", required: true},
		{name: "squares", value: wire.Squares, typ: "float", required: true},
		{name: "maximum", value: wire.Maximum, typ: "float", required: true},
		{name: "minimum", value: wire.Minimum, typ: "float", required: true},
		{name: "mean", value: wire.Mean, typ: "float"},
		{name: "stddev", value: wire.StdDev, typ: "float"},
		{name: "variance", value: wire.Variance, typ: "float"},
		{name: "range", value: wire.Range, typ: "float"},
	} {
		if len(field.value) == 0 {
			if field.required {
				return nil, errors.NewErrMissingJSONField(field.name)
			}
			continue
		}
		if field.typ == "float" && numeric.IsJSONSpecialFloat(field.value) {
			continue
		}
		var n json.Number
		if err := json.Unmarshal(field.value, &n); err != nil {
			return nil, err
		}
		if field.typ == "integer" {
			if raw := bytes.TrimSpace(wire.Samples); len(raw) > 0 && raw[0] == '"' {
				return nil, errors.ErrSamplesMustBeJSONInteger
			}
		}
	}

	// Parse the stored aggregates and extrema.
	decoded = &Statistics[T]{ops: numeric.For[T]()}
	if decoded.samples, err = numeric.ParseJSONInteger(wire.Samples); err != nil {
		return nil, err
	}
	if decoded.total, err = numeric.ParseJSONFloat(wire.Total); err != nil {
		return nil, err
	}
	if decoded.squares, err = numeric.ParseJSONFloat(wire.Squares); err != nil {
		return nil, err
	}
	if decoded.maximum, err = decoded.ops.ParseJSONExtremum(wire.Maximum); err != nil {
		return nil, err
	}
	if decoded.minimum, err = decoded.ops.ParseJSONExtremum(wire.Minimum); err != nil {
		return nil, err
	}

	// Restore sticky overflow flags and clamp versionless infinite aggregates.
	if wire.OverflowTotal {
		decoded.overflow |= OverflowTotal
	}
	if wire.OverflowSquaresSum {
		decoded.overflow |= OverflowSquaresSum
	}
	versioned := len(wire.Version) > 0
	if math.IsInf(decoded.total, 0) && (!versioned || decoded.overflow&OverflowTotal != 0) {
		decoded.total = math.Copysign(math.MaxFloat64, decoded.total)
		decoded.overflow |= OverflowTotal
	}
	if math.IsInf(decoded.squares, 0) && (!versioned || decoded.overflow&OverflowSquaresSum != 0) {
		decoded.squares = math.Copysign(math.MaxFloat64, decoded.squares)
		decoded.overflow |= OverflowSquaresSum
	}
	return decoded, nil
}

// Writes the stored aggregates and their derived values as tagged JSON fields.
func (s *Statistics[T]) MarshalJSON() ([]byte, error) {
	wire := wireStatsJSON[T]{
		Samples:            json.RawMessage(strconv.FormatInt(s.samples, 10)),
		OverflowTotal:      s.Overflow(OverflowTotal),
		OverflowSquaresSum: s.Overflow(OverflowSquaresSum),
		Version:            json.RawMessage(strconv.Itoa(jsonVersion)),
	}
	fields := []struct {
		destination *json.RawMessage
		value       any
	}{
		{destination: &wire.Total, value: numeric.JSONFloat(s.total)},
		{destination: &wire.Squares, value: numeric.JSONFloat(s.squares)},
		{destination: &wire.Maximum, value: s.numericOps().JSONExtremum(s.maximum)},
		{destination: &wire.Minimum, value: s.numericOps().JSONExtremum(s.minimum)},
		{destination: &wire.Mean, value: numeric.JSONFloat(s.Mean())},
		{destination: &wire.StdDev, value: numeric.JSONFloat(s.StdDev())},
		{destination: &wire.Variance, value: numeric.JSONFloat(s.Variance())},
		{destination: &wire.Range, value: numeric.JSONFloat(s.Range())},
	}
	for _, field := range fields {
		value, err := json.Marshal(field.value)
		if err != nil {
			return nil, err
		}
		*field.destination = value
	}
	return json.Marshal(wire)
}

// Decodes current JSON and upgrades the supported versionless legacy form.
func (s *Statistics[T]) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	var wire wireStatsJSON[T]
	if err := decoder.Decode(&wire); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		if err == nil {
			return errors.ErrUnexpectedTrailingJSONValue
		}
		return err
	}

	decoded, err := wire.Statistics()
	if err != nil {
		return err
	}
	*s = *decoded
	return nil
}

//===========================================================================
// Binary Serialization
//===========================================================================

const (
	legacyBinarySize                  = 40 // legacy binary payload size (versions at or before v1.26.0)
	binaryVersion                byte = 1  // current binary version
	binaryFlagOverflowTotal      byte = 1 << 0
	binaryFlagOverflowSquaresSum byte = 1 << 1
	binaryFlagMask                    = binaryFlagOverflowTotal | binaryFlagOverflowSquaresSum
	binaryV1Size                      = 42 // size of binary v1 payload
)

// Writes the statistics to a binary payload.
func (s *Statistics[T]) MarshalBinary() ([]byte, error) {
	ops := s.numericOps()
	buf := make([]byte, binaryV1Size)
	buf[0] = binaryVersion
	buf[1] = byte(s.overflow)
	binary.LittleEndian.PutUint64(buf[2:10], uint64(s.samples))
	binary.LittleEndian.PutUint64(buf[10:18], math.Float64bits(s.total))
	binary.LittleEndian.PutUint64(buf[18:26], math.Float64bits(s.squares))
	binary.LittleEndian.PutUint64(buf[26:34], ops.EncodeExtremum(s.maximum))
	binary.LittleEndian.PutUint64(buf[34:42], ops.EncodeExtremum(s.minimum))
	return buf, nil
}

// Reads a binary payload and upgrades it to the current version.
func (s *Statistics[T]) UnmarshalBinary(data []byte) error {
	ops := s.ops
	if ops == nil {
		ops = numeric.For[T]()
	}
	decoded := Statistics[T]{ops: ops}
	switch len(data) {
	case legacyBinarySize:
		decoded.samples = int64(binary.LittleEndian.Uint64(data[0:8]))
		decoded.total = math.Float64frombits(binary.LittleEndian.Uint64(data[8:16]))
		decoded.squares = math.Float64frombits(binary.LittleEndian.Uint64(data[16:24]))
		decoded.maximum = ops.LegacyExtremum(math.Float64frombits(binary.LittleEndian.Uint64(data[24:32])))
		decoded.minimum = ops.LegacyExtremum(math.Float64frombits(binary.LittleEndian.Uint64(data[32:40])))
		if math.IsInf(decoded.total, 0) {
			decoded.total = math.Copysign(math.MaxFloat64, decoded.total)
			decoded.overflow |= OverflowTotal
		}
		if math.IsInf(decoded.squares, 0) {
			decoded.squares = math.Copysign(math.MaxFloat64, decoded.squares)
			decoded.overflow |= OverflowSquaresSum
		}
	case binaryV1Size:
		if data[0] != binaryVersion {
			return errors.NewErrUnsupportedBinaryVersion(data[0])
		}
		if data[1]&^binaryFlagMask != 0 {
			return errors.NewErrUnsupportedBinaryFlags(data[1])
		}
		decoded.overflow = OverflowMask(data[1])
		decoded.samples = int64(binary.LittleEndian.Uint64(data[2:10]))
		decoded.total = math.Float64frombits(binary.LittleEndian.Uint64(data[10:18]))
		decoded.squares = math.Float64frombits(binary.LittleEndian.Uint64(data[18:26]))
		decoded.maximum = ops.DecodeExtremum(binary.LittleEndian.Uint64(data[26:34]))
		decoded.minimum = ops.DecodeExtremum(binary.LittleEndian.Uint64(data[34:42]))
	default:
		return errors.ErrBinaryDataWrongSize
	}

	*s = decoded
	return nil
}

//===========================================================================
// SQL Interfaces
//===========================================================================

// Scan implements the sql.Scanner interface to load the stats from a BLOB.
func (s *Statistics[T]) Scan(src any) error {
	switch val := src.(type) {
	case nil:
		return nil
	case []byte:
		return s.UnmarshalBinary(val)
	default:
		return errors.ErrSourceValueMustBeByteSlice
	}
}

// Value implements the sql/driver.Valuer interface, returning the stats as a
// slice of bytes, by invoking MarshalBinary.
func (s Statistics[T]) Value() (driver.Value, error) {
	return s.MarshalBinary()
}

//===========================================================================
// fmt.Stringer Interface
//===========================================================================

func (s *Statistics[T]) String() string {
	return fmt.Sprintf("%0.3fµ ± %0.3fσ in [%v, %v] for %d samples", s.Mean(), s.StdDev(), s.Minimum(), s.Maximum(), s.N())
}
