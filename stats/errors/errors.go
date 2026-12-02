// Package errors defines stats-specific errors and exposes the standard error helpers.
package errors

import (
	"errors"
	"fmt"
)

const (
	jsonVersionMustBeNumberMessage    = "stats: JSON version must be a number"
	samplesMustBeJSONIntegerMessage   = "stats: samples must be a JSON integer"
	unexpectedTrailingJSONMessage     = "stats: unexpected trailing JSON value"
	binaryDataWrongSizeMessage        = "stats: binary data buffer is the wrong size"
	sourceValueMustBeByteSliceMessage = "stats: source value must be a byte slice"
	invalidJSONVersionFormat          = "stats: invalid JSON version: %v"
	unsupportedJSONVersionFormat      = "stats: unsupported JSON version %d"
	missingJSONFieldFormat            = "missing %s field"
	unsupportedBinaryVersionFormat    = "stats: unsupported binary version %d"
	unsupportedBinaryFlagsFormat      = "stats: unsupported binary flags %d"
	invalidFloatingPointValueFormat   = "stats: invalid floating-point value %q"
)

// Aliases the standard-library error-chain inspection helpers.
func As(err error, target any) bool { return errors.As(err, target) }

// Combines multiple errors into one error value.
func Join(errs ...error) error { return errors.Join(errs...) }

// Reports whether err or one of its wrapped errors matches target.
func Is(err, target error) bool { return errors.Is(err, target) }

// Creates a new error with the supplied message.
func New(message string) error { return errors.New(message) }

// Returns the error wrapped by err, if any.
func Unwrap(err error) error { return errors.Unwrap(err) }

var (
	// Reports that the JSON version field is not a number.
	ErrJSONVersionMustBeNumber = New(jsonVersionMustBeNumberMessage)
	// Reports that the sample count is not a JSON integer.
	ErrSamplesMustBeJSONInteger = New(samplesMustBeJSONIntegerMessage)
	// Reports that JSON input contains another value after the statistics object.
	ErrUnexpectedTrailingJSONValue = New(unexpectedTrailingJSONMessage)
	// Reports that a binary statistics payload has an unsupported size.
	ErrBinaryDataWrongSize = New(binaryDataWrongSizeMessage)
	// Reports that a SQL source value is not a byte slice.
	ErrSourceValueMustBeByteSlice = New(sourceValueMustBeByteSliceMessage)
)

// Carries the parsing error encountered while decoding the JSON version.
type ErrInvalidJSONVersion struct {
	Cause error
}

// Formats the invalid-version error while preserving its underlying cause.
func (e *ErrInvalidJSONVersion) Error() string {
	return fmt.Sprintf(invalidJSONVersionFormat, e.Cause)
}

// Exposes the parsing failure for error-chain inspection.
func (e *ErrInvalidJSONVersion) Unwrap() error {
	return e.Cause
}

// Creates a typed error for an invalid JSON version token.
func NewErrInvalidJSONVersion(cause error) *ErrInvalidJSONVersion {
	return &ErrInvalidJSONVersion{Cause: cause}
}

// Carries a version value that this package cannot decode.
type ErrUnsupportedJSONVersion struct {
	Version int64
}

// Formats the unsupported JSON version.
func (e *ErrUnsupportedJSONVersion) Error() string {
	return fmt.Sprintf(unsupportedJSONVersionFormat, e.Version)
}

// Creates a typed error for an unsupported JSON version.
func NewErrUnsupportedJSONVersion(version int64) *ErrUnsupportedJSONVersion {
	return &ErrUnsupportedJSONVersion{Version: version}
}

// Carries the name of a required JSON field that is absent.
type ErrMissingJSONField struct {
	Field string
}

// Formats the missing-field error.
func (e *ErrMissingJSONField) Error() string {
	return fmt.Sprintf(missingJSONFieldFormat, e.Field)
}

// Creates a typed error for a missing required JSON field.
func NewErrMissingJSONField(field string) *ErrMissingJSONField {
	return &ErrMissingJSONField{Field: field}
}

// Carries a binary format version that this package cannot decode.
type ErrUnsupportedBinaryVersion struct {
	Version byte
}

// Formats the unsupported binary version.
func (e *ErrUnsupportedBinaryVersion) Error() string {
	return fmt.Sprintf(unsupportedBinaryVersionFormat, e.Version)
}

// Creates a typed error for an unsupported binary version.
func NewErrUnsupportedBinaryVersion(version byte) *ErrUnsupportedBinaryVersion {
	return &ErrUnsupportedBinaryVersion{Version: version}
}

// Carries unsupported flags found in a binary statistics payload.
type ErrUnsupportedBinaryFlags struct {
	Flags byte
}

// Formats the unsupported binary flags.
func (e *ErrUnsupportedBinaryFlags) Error() string {
	return fmt.Sprintf(unsupportedBinaryFlagsFormat, e.Flags)
}

// Creates a typed error for unsupported binary flags.
func NewErrUnsupportedBinaryFlags(flags byte) *ErrUnsupportedBinaryFlags {
	return &ErrUnsupportedBinaryFlags{Flags: flags}
}

// Carries an unrecognized string used where a floating-point JSON value was expected.
type ErrInvalidFloatingPointValue struct {
	Value string
}

// Formats the invalid floating-point value.
func (e *ErrInvalidFloatingPointValue) Error() string {
	return fmt.Sprintf(invalidFloatingPointValueFormat, e.Value)
}

// Creates a typed error for an unrecognized floating-point JSON string.
func NewErrInvalidFloatingPointValue(value string) *ErrInvalidFloatingPointValue {
	return &ErrInvalidFloatingPointValue{Value: value}
}
