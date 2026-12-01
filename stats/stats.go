/*
Package stats implements an online computation of summary statistics.

The primary idea of this package is that samples are coming in at real time,
and online computations of the shape of the distribution: the mean, variance,
and range need to be computed on-demand. Rather than keeping an array of
values, online algorithms update the internal state of the descriptive
statistics at runtime, saving memory.

To track statistics in an online fashion, you need to keep track of the
various aggregates that are used to compute the final descriptive statistics
of the distribution. For simple statistics such as the minimum, maximum,
standard deviation, and mean you need to track the number of samples, the sum
of samples, and the sum of the squares of all samples (along with the minimum
and maximum value seen).

The primary entry point into this function is the Update method, where you
can pass sample values and retrieve data back. All other methods are simply
computations for values.
*/
package stats

import (
	"bytes"
	"database/sql/driver"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"

	"go.rtnl.ai/x/stats/internal/numeric"
)

// Number is an interface that allows for both integer and floating-point computation.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Statistics keeps track of descriptive statistics in an online fashion at
// runtime without saving each individual sample in an array. It does this by
// updating the internal state of summary aggregates including the number of
// samples seen, the sum of values, and the sum of the value squared. It also
// tracks the minimum and maximum values seen.
//
// The primary entry point to the object is via the Update method, where one
// or more samples can be passed.
//
// This implementation is not thread-safe, and should be protected by a mutex
// if being used in a concurrent context (or use ConcurrentStatistics).
//
// The zero value is ready to use; its shared type-specific operations are
// cached on the first range or serialization call.
type Statistics[T Number] struct {
	samples  int64   // the number of samples seen
	total    float64 // the sum of all samples
	squares  float64 // the sum of the squares of all samples
	maximum  T       // the maximum sample seen
	minimum  T       // the minimum sample seen
	overflow bool    // whether a finite total overflowed

	ops *numeric.Ops[T] // the numeric operations for T
}

// Lazily attaches the shared immutable operations for T to the summary.
func (s *Statistics[T]) numericOps() *numeric.Ops[T] {
	if s.ops == nil {
		s.ops = numeric.For[T]()
	}
	return s.ops
}

// Distinguishing finite operands lets overflow handling ignore existing
// infinities and NaN.
func isFinite(value float64) bool {
	return !math.IsInf(value, 0) && !math.IsNaN(value)
}

// Finite additions that overflow saturate and set the caller's sticky flag.
func overflowAdd(left, right float64, overflow *bool) float64 {
	total := left + right
	if math.IsInf(total, 0) && isFinite(left) && isFinite(right) {
		*overflow = true
		return math.Copysign(math.MaxFloat64, total)
	}
	return total
}

// Update the underlying statistical distribution with one or more samples.
func (s *Statistics[T]) Update(samples ...T) {
	for _, sample := range samples {
		s.samples++
		s.total = overflowAdd(s.total, float64(sample), &s.overflow)
		s.squares += float64(sample) * float64(sample)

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

// The sum is returned as float64; integer totals may be approximate beyond its
// exact precision.
func (s *Statistics[T]) Total() float64 {
	return s.total
}

// Finite values beyond float64's total range set this sticky flag, which merges
// inherit.
func (s *Statistics[T]) Overflow() bool {
	return s.overflow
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

// Variance computes the variability of samples and describes the distance of
// the distribution from the mean. If one or none samples have been added to
// the data set then this function returns 0.0 (two or more values are
// required to compute variance).
func (s *Statistics[T]) Variance() float64 {
	n := float64(s.samples)
	if s.samples > 1 {
		num := (n*s.squares - s.total*s.total)
		den := (n * (n - 1))
		return num / den
	}
	return 0.0
}

// StdDev returns the standard deviation of samples, the square root of the
// variance. Two or more values are required to comput the standard deviation
// if one or none samples have been added to the data then this function
// returns 0.0.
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
		s.overflow = s.overflow || o.overflow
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

	s.total = overflowAdd(s.total, o.total, &s.overflow)
	s.overflow = s.overflow || o.overflow
	s.samples += o.samples
	s.squares += o.squares
}

// Returns True if the statistics object is zero-valued.
func (s *Statistics[T]) IsZero() bool {
	return s.samples == 0 && s.total == 0 && s.squares == 0 && s.maximum == 0 && s.minimum == 0 && !s.overflow
}

//===========================================================================
// JSON Serialization
//===========================================================================

const jsonVersion = 1

// Writes the statistics to a JSON payload, keeping integer extrema exact and
// non-finite floats as strings.
func (s *Statistics[T]) MarshalJSON() ([]byte, error) {
	ops := s.numericOps()
	data := map[string]any{
		"samples":  json.Number(strconv.FormatInt(s.samples, 10)),
		"total":    numeric.JSONFloat(s.total),
		"squares":  numeric.JSONFloat(s.squares),
		"maximum":  ops.JSONExtremum(s.maximum),
		"minimum":  ops.JSONExtremum(s.minimum),
		"mean":     numeric.JSONFloat(s.Mean()),
		"stddev":   numeric.JSONFloat(s.StdDev()),
		"variance": numeric.JSONFloat(s.Variance()),
		"range":    numeric.JSONFloat(s.Range()),
		"overflow": s.overflow,
		"version":  jsonVersion,
	}
	return json.Marshal(data)
}

// Reads a JSON payload and upgrades it to the current version.
func (s *Statistics[T]) UnmarshalJSON(data []byte) error {
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	versioned := false
	// json.Number can accept quoted numbers; version and sample counts require numeric tokens.
	if raw, ok := fields["version"]; ok {
		versioned = true
		if value := bytes.TrimSpace(raw); len(value) > 0 && value[0] == '"' {
			return errors.New("stats: JSON version must be a number")
		}
		var version json.Number
		if err := json.Unmarshal(raw, &version); err != nil {
			return fmt.Errorf("stats: invalid JSON version: %w", err)
		}
		decodedVersion, err := version.Int64()
		if err != nil {
			return fmt.Errorf("stats: invalid JSON version: %w", err)
		}
		if decodedVersion != jsonVersion {
			return fmt.Errorf("stats: unsupported JSON version %d", decodedVersion)
		}
	}

	// Legacy fields were numeric; only overflow and special float strings are non-numeric now.
	for name, value := range fields {
		if name == "overflow" {
			continue
		}
		if isJSONSpecialFloat(value) && isJSONFloatField(name) {
			continue
		}
		var number json.Number
		if err := json.Unmarshal(value, &number); err != nil {
			return err
		}
	}

	// Assign the ops and fields to the decoded summary.
	ops := s.ops
	if ops == nil {
		ops = numeric.For[T]()
	}
	decoded := Statistics[T]{ops: ops}

	// Keep missing-field errors uniform without mutating the receiver during decoding.
	read := func(name string) (json.RawMessage, error) {
		value, ok := fields[name]
		if !ok {
			return nil, fmt.Errorf("missing %s field", name)
		}
		return value, nil
	}

	// Keep the sample count an integer so fractional JSON cannot be accepted.
	raw, err := read("samples")
	if err != nil {
		return err
	}
	if value := bytes.TrimSpace(raw); len(value) > 0 && value[0] == '"' {
		return errors.New("stats: samples must be a JSON integer")
	}
	var samples json.Number
	if err := json.Unmarshal(raw, &samples); err != nil {
		return err
	}
	if decoded.samples, err = samples.Int64(); err != nil {
		return err
	}

	// The total is a float64 aggregate and may use a reserved non-finite string.
	raw, err = read("total")
	if err != nil {
		return err
	}
	if decoded.total, err = numeric.ParseJSONFloat(raw); err != nil {
		return err
	}

	// The square sum uses the same float representation as the total.
	raw, err = read("squares")
	if err != nil {
		return err
	}
	if decoded.squares, err = numeric.ParseJSONFloat(raw); err != nil {
		return err
	}

	// Decode extrema through T's operations to preserve integer precision.
	raw, err = read("maximum")
	if err != nil {
		return err
	}
	if decoded.maximum, err = ops.ParseJSONExtremum(raw); err != nil {
		return err
	}

	// Decode the minimum with the same type-specific precision as the maximum.
	raw, err = read("minimum")
	if err != nil {
		return err
	}
	if decoded.minimum, err = ops.ParseJSONExtremum(raw); err != nil {
		return err
	}

	// Legacy JSON omits overflow; its zero value correctly defaults to false.
	if raw, ok := fields["overflow"]; ok {
		if err := json.Unmarshal(raw, &decoded.overflow); err != nil {
			return err
		}
	}
	// Clamp legacy infinities and versioned totals explicitly marked overflow.
	if math.IsInf(decoded.total, 0) && (!versioned || decoded.overflow) {
		decoded.total = math.Copysign(math.MaxFloat64, decoded.total)
		decoded.overflow = true
	}

	// Commit only after every field has decoded successfully.
	*s = decoded
	return nil
}

// These reserved strings represent non-finite floating-point fields.
func isJSONSpecialFloat(data json.RawMessage) bool {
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

// Special JSON strings are accepted only for fields that hold floating-point values.
func isJSONFloatField(name string) bool {
	switch name {
	case "total", "squares", "maximum", "minimum", "mean", "stddev", "variance", "range":
		return true
	default:
		return false
	}
}

//===========================================================================
// Binary Serialization
//===========================================================================

const (
	legacyBinarySize        = 40 // legacy binary payload size (versions at or before v1.26.0)
	binaryVersion      byte = 1  // current binary version
	binaryFlagOverflow byte = 1  // flag indicating overflow (used in binary v1)
	binaryV1Size            = 42 // size of binary v1 payload
)

// Writes the statistics to a binary payload.
func (s *Statistics[T]) MarshalBinary() ([]byte, error) {
	ops := s.numericOps()
	buf := make([]byte, binaryV1Size)
	buf[0] = binaryVersion
	if s.overflow {
		buf[1] = binaryFlagOverflow
	}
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
			decoded.overflow = true
		}
	case binaryV1Size:
		if data[0] != binaryVersion {
			return fmt.Errorf("stats: unsupported binary version %d", data[0])
		}
		if data[1]&^binaryFlagOverflow != 0 {
			return fmt.Errorf("stats: unsupported binary flags %d", data[1])
		}
		decoded.overflow = data[1]&binaryFlagOverflow != 0
		decoded.samples = int64(binary.LittleEndian.Uint64(data[2:10]))
		decoded.total = math.Float64frombits(binary.LittleEndian.Uint64(data[10:18]))
		decoded.squares = math.Float64frombits(binary.LittleEndian.Uint64(data[18:26]))
		decoded.maximum = ops.DecodeExtremum(binary.LittleEndian.Uint64(data[26:34]))
		decoded.minimum = ops.DecodeExtremum(binary.LittleEndian.Uint64(data[34:42]))
	default:
		return errors.New("stats: binary data buffer is the wrong size")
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
		return errors.New("stats: source value must be a byte slice")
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
