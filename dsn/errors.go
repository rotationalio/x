package dsn

import "errors"

var (
	ErrCannotParseDSN      = errors.New("could not parse dsn: missing provider, host, or path")
	ErrCannotParseProvider = errors.New("could not parse dsn: incorrect provider")
	ErrCannotParsePort     = errors.New("could not parse dsn: invalid port number")
	ErrOptionNotFound      = errors.New("dsn option not found")
	ErrInvalidOption       = errors.New("invalid dsn option value")
)
