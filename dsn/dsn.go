package dsn

import (
	"encoding"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

var (
	_ fmt.Stringer             = (*DSN)(nil)
	_ encoding.TextMarshaler   = (*DSN)(nil)
	_ encoding.TextUnmarshaler = (*DSN)(nil)
)

// DSN (data source name) contains information about how to connect to a database. It
// serves both as a mechanism to connect to the local database storage engine and as a
// mechanism to connect to the server databases from external clients. A typical DSN is:
//
// provider[+driver]://username[:password]@host:port/db?option1=value1&option2=value2
//
// This DSN provides connection to both server and embedded datbases. An embedded
// database DSN needs to specify relative vs absolute paths. Ensure an extra / is
// included for absolute paths to disambiguate the path and host portion. A server
// database DSN may omit the path (e.g. provider://host:port) if the host identifies
// the database; in that case the Path is empty. A DSN must have a provider and at
// least one of a hostname or a path; a port or user info alone is not a host. Any
// URL fragment (#...) is ignored.
//
// String and MarshalText include the password; use Redacted when logging a DSN.
type DSN struct {
	Provider string    // The provider indicates the database being connected to.
	Driver   string    // An additional component of the provider, separated by a + - it indicates what driver to use.
	User     *UserInfo // The username and password (must be URL encoded for special chars)
	Host     string    // The hostname of the database to connect to.
	Port     uint16    // The port of the database to connect on.
	Path     string    // The path to the database (or the database name) including the directory.
	Options  Options   // Any additional connection options for the database.

	rawPath  string // The escaped Path from Parse, kept only if it differs from the default escaping (e.g. %2F).
	zeroPort bool   // True if Parse found an explicit port 0, so that String keeps it.
}

// Contains user or machine login credentials.
type UserInfo struct {
	Username string
	Password string

	emptyPassword bool // True if Parse found an empty password (user:@host), so that String keeps the colon.
}

// Parse parses a DSN string. A DSN with no provider, or with neither a hostname nor a
// path, returns ErrCannotParseDSN; an invalid port returns ErrCannotParsePort. Errors
// from net/url are joined to the returned error, without the DSN itself, so that a
// password is not included in the error message.
func Parse(dsn string) (_ *DSN, err error) {
	var uri *url.URL
	if uri, err = url.Parse(dsn); err != nil {
		// Unwrap the *url.Error, whose message includes the DSN and so any password.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}

		// net/url does not export an error for an invalid port, so check the message.
		if strings.Contains(err.Error(), "invalid port") {
			return nil, errors.Join(ErrCannotParsePort, err)
		}
		return nil, errors.Join(ErrCannotParseDSN, err)
	}

	if uri.Scheme == "" || (uri.Hostname() == "" && uri.Path == "") {
		return nil, ErrCannotParseDSN
	}

	d := &DSN{
		Host:    uri.Hostname(),
		Path:    strings.TrimPrefix(uri.Path, "/"),
		rawPath: strings.TrimPrefix(uri.RawPath, "/"),
	}

	scheme := strings.Split(uri.Scheme, "+")
	switch len(scheme) {
	case 1:
		d.Provider = scheme[0]
	case 2:
		d.Provider = scheme[0]
		d.Driver = scheme[1]
	default:
		return nil, ErrCannotParseProvider
	}

	if user := uri.User; user != nil {
		var hasPassword bool
		d.User = &UserInfo{Username: user.Username()}
		d.User.Password, hasPassword = user.Password()
		d.User.emptyPassword = hasPassword && d.User.Password == ""
	}

	if port := uri.Port(); port != "" {
		var portNumber uint64
		if portNumber, err = strconv.ParseUint(port, 10, 16); err != nil {
			return nil, errors.Join(ErrCannotParsePort, err)
		}
		d.Port = uint16(portNumber)
		d.zeroPort = portNumber == 0
	}

	if params := uri.Query(); len(params) > 0 {
		// Option keys are case-insensitive, so if keys differ only in case the last
		// key in sorted order wins; sorting makes the result deterministic. Only the
		// first value of a key that is repeated is kept.
		d.Options = make(Options, len(params))
		for _, key := range slices.Sorted(maps.Keys(params)) {
			d.Options.Set(key, params.Get(key))
		}
	}

	return d, nil
}

// String returns the DSN as a URL string, including any password. A Driver without a
// Provider is not included, so that it is not parsed back as the Provider.
func (d *DSN) String() string {
	if d == nil {
		return ""
	}
	return d.url(false).String()
}

// Redacted is like String but replaces any password with "xxxxx", in the same way as
// url.URL.Redacted. Only the password in the user info is redacted, not option values.
func (d *DSN) Redacted() string {
	if d == nil {
		return ""
	}
	return d.url(true).String()
}

// MarshalText implements encoding.TextMarshaler. Like String, it includes any password.
func (d *DSN) MarshalText() ([]byte, error) {
	return []byte(d.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler by parsing the text with Parse.
func (d *DSN) UnmarshalText(text []byte) error {
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*d = *parsed
	return nil
}

// Clone returns a deep copy of the DSN. A nil DSN returns nil, and nil Options stay nil.
func (d *DSN) Clone() *DSN {
	if d == nil {
		return nil
	}

	clone := *d
	if d.User != nil {
		user := *d.User
		clone.User = &user
	}
	clone.Options = maps.Clone(d.Options)
	return &clone
}

// Equal reports whether d and other describe the same DSN. Option keys are compared
// regardless of case, nil and empty Options are equal, and a nil User is equal to an
// empty one. Providers are compared exactly; use IsProvider to match provider aliases.
func (d *DSN) Equal(other *DSN) bool {
	if d == nil || other == nil {
		return d == other
	}

	return d.Provider == other.Provider &&
		d.Driver == other.Driver &&
		d.User.equal(other.User) &&
		d.Host == other.Host &&
		d.Port == other.Port &&
		d.zeroPort == other.zeroPort &&
		d.escapedPath() == other.escapedPath() &&
		d.Options.equal(other.Options)
}

// IsProvider reports whether the DSN's provider is the given provider, ignoring case
// and treating aliases such as "postgres" and "postgresql" as the same provider.
func (d *DSN) IsProvider(provider string) bool {
	if d == nil {
		return false
	}
	return canonicalProvider(d.Provider) == canonicalProvider(provider)
}

// Sets the given option on the DSN, replacing any option whose key differs only in case.
func (d *DSN) Set(key string, value any) {
	d.Options.Set(key, value)
}

// Gets the given option from the DSN, ignoring the case of the key.
func (d *DSN) Get(key string) (string, bool) {
	return d.Options.Get(key)
}

// FileURI returns a URI string with the file: scheme, path, and options for embedded or
// local databases, e.g. file:path/to/test.db for a relative path or file:/path/to/test.db
// for an absolute path. The authority (//) is always omitted because SQLite rejects any
// authority other than empty or localhost, and the path is percent-encoded so that
// characters such as ?, #, and % are not interpreted as URI syntax.
// NOTE: the provider, driver, host, and userinfo are not included in the URI.
func (d *DSN) FileURI() string {
	u := &url.URL{
		Scheme:   "file",
		OmitHost: true,
		Path:     d.Path,
		RawQuery: d.rawquery(),
	}
	return u.String()
}

// ReadOnly returns true iff the readonly option is set and is true.
func (d *DSN) ReadOnly() bool {
	return d.Options.ReadOnly()
}

// Returns the DSN as a URL; url.URL.String uses EscapedPath, which keeps the escaping
// from Parse (rawPath) if it is still a valid encoding of Path.
func (d *DSN) url(redact bool) *url.URL {
	u := &url.URL{
		Scheme:   d.scheme(),
		User:     d.userinfo(redact),
		Host:     d.hostport(),
		Path:     d.Path,
		RawPath:  d.rawPath,
		RawQuery: d.rawquery(),
	}

	if d.Host == "" {
		u.Path = "/" + d.Path
		if d.rawPath != "" {
			u.RawPath = "/" + d.rawPath
		}
	}

	return u
}

func (d *DSN) scheme() string {
	switch {
	case d.Provider == "":
		// Drop a driver without a provider so that it is not parsed as the provider.
		return ""
	case d.Driver != "":
		return d.Provider + "+" + d.Driver
	default:
		return d.Provider
	}
}

// Returns the host and port for the URL authority, wrapping IPv6 hosts in brackets.
func (d *DSN) hostport() string {
	if d.Port != 0 || d.zeroPort {
		return net.JoinHostPort(d.Host, strconv.FormatUint(uint64(d.Port), 10))
	}
	if strings.Contains(d.Host, ":") {
		return "[" + d.Host + "]"
	}
	return d.Host
}

func (d *DSN) userinfo(redact bool) *url.Userinfo {
	if d.User == nil {
		return nil
	}

	if d.User.Password != "" || d.User.emptyPassword {
		password := d.User.Password
		if redact {
			password = "xxxxx"
		}
		return url.UserPassword(d.User.Username, password)
	}

	if d.User.Username != "" {
		return url.User(d.User.Username)
	}
	return nil
}

func (d *DSN) escapedPath() string {
	return (&url.URL{Path: d.Path, RawPath: d.rawPath}).EscapedPath()
}

func (d *DSN) rawquery() string {
	if len(d.Options) > 0 {
		query := make(url.Values)
		for key, val := range d.Options {
			query.Add(key, val)
		}
		return query.Encode()
	}
	return ""
}

func (u *UserInfo) equal(other *UserInfo) bool {
	var a, b UserInfo
	if u != nil {
		a = *u
	}
	if other != nil {
		b = *other
	}
	return a == b
}
