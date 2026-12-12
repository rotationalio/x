# DSN

Package `dsn` parses and builds data source names (DSNs). A DSN is a single URL string that holds everything needed to connect to a database, so a service can take one configuration value instead of separate settings for the host, port, credentials, and options. The package handles both server databases (PostgreSQL, MySQL, Honu) and embedded, file-based databases (SQLite, LevelDB). It depends only on the standard library.

```go
import "go.rtnl.ai/x/dsn"
```

## Quick start

```go
uri, err := dsn.Parse("postgresql://janedoe:mypassword@localhost:5432/mydb?sslmode=disable")
if err != nil {
	return err
}

uri.Provider      // "postgresql"
uri.User.Username // "janedoe"
uri.Host          // "localhost"
uri.Port          // 5432
uri.Path          // "mydb"
uri.Get("sslmode") // "disable", true

// Log the DSN without the password.
log.Println(uri.Redacted()) // postgresql://janedoe:xxxxx@localhost:5432/mydb?sslmode=disable
```

## DSN format

```
provider[+driver]://[username[:password]@]host[:port][/path][?option=value&...]
```

Each part of the DSN is parsed into a field of the `DSN` struct:

| Part | Field | Notes |
|---|---|---|
| `provider` | `Provider` | The database, such as `postgresql` or `sqlite3`. Required, and always lowercase after parsing. |
| `driver` | `Driver` | Optional. Follows the provider after a `+`, as in `postgresql+pgx`. |
| `username`, `password` | `User` | Optional. Percent-encode special characters, such as `@` as `%40`. `User` is nil if the DSN has no user. |
| `host` | `Host` | Write an IPv6 address in brackets, as in `[::1]:5432`. `Host` holds it without the brackets. |
| `port` | `Port` | Optional, from 0 to 65535. A `Port` of 0 means no port was given. |
| `path` | `Path` | The database name, or the file path for an embedded database. The leading `/` is removed, and percent-encoding is decoded. |
| `option=value` | `Options` | Optional connection options; see [Options](#options). |

A DSN must have a provider and at least one of a host or a path. A port or user without a host doesn't count as a host, so `honu://:3264` is invalid. Any fragment (`#...`) is ignored.

### Server databases

A server DSN names the host to connect to. The path is usually the database name, and can be left out when the host identifies the database:

```
postgresql://janedoe:mypassword@localhost:5432/mydb?sslmode=disable
mysql+odbc://janedoe@localhost:3306/mydb
honu://localhost:3264?tlsmode=verify
```

The last DSN has no path, so it parses with an empty `Path`.

### Embedded databases

An embedded DSN has no host, so the path follows `://` directly. That gives three slashes for a relative path and four for an absolute path:

| DSN | `Path` |
|---|---|
| `sqlite3:///path/to/test.db` | `path/to/test.db` |
| `sqlite3:////absolute/path/test.db` | `/absolute/path/test.db` |

SQLite drivers expect a `file:` URI rather than a DSN. `FileURI` returns one, with the path and options but without the provider, host, or user:

```go
uri, _ := dsn.Parse("sqlite3:///path/to/test.db?_timezone=UTC")
uri.FileURI() // "file:path/to/test.db?_timezone=UTC"
```

## Errors

`Parse` returns one of these errors, which you can check with `errors.Is`:

| Error | Returned when |
|---|---|
| `ErrCannotParseDSN` | The DSN has no provider, has neither a host nor a path, or isn't a valid URL. |
| `ErrCannotParseProvider` | The provider has more than one `+`, as in `mysql+odbc+extra`. |
| `ErrCannotParsePort` | The port isn't a number from 0 to 65535. |

When the DSN isn't a valid URL, the error from `net/url` is joined to the returned error, so its message says what is wrong. The message never includes the DSN itself, so it's safe to log even when the DSN has a password.

## Options

`Options` is a `map[string]string` holding the DSN's query string. Option keys are case-insensitive: `Get`, `Set`, `Delete`, and the typed getters all match a key regardless of its case. Read an option as a string with `Get`, or convert it with a typed getter: `Bool`, `Int`, `Uint`, `Int64`, `Float64`, or `Duration`.

A typed getter returns `ErrOptionNotFound` if the option isn't set, and `ErrInvalidOption` if its value can't be converted:

```go
uri, _ := dsn.Parse("postgresql://localhost/mydb?connect_timeout=10")

timeout, err := uri.Options.Int("connect_timeout")
switch {
case errors.Is(err, dsn.ErrOptionNotFound):
	timeout = 30 // Not set, so use a default.
case err != nil:
	return err // Set, but not an integer.
}
```

`Set` converts its value to a string and replaces any option whose key differs only in case. `ReadOnly` reports whether the `readonly` option is true:

```go
uri.Set("readonly", true)
uri.ReadOnly() // true
```

If the query string repeats a key, only the first value is kept.

## Writing a DSN

`String` returns the DSN as a URL. It includes the password, so use `Redacted` when logging, which replaces the password with `xxxxx`. `Redacted` doesn't redact option values, so don't pass secrets as options if you log DSNs.

`String` returns a DSN equivalent to the one parsed, but not always identical:

- The provider is lowercase.
- Options are sorted by key.
- A trailing `/` and any fragment are dropped.
- A `Driver` without a `Provider` is dropped, so that it isn't read back as the provider.

`DSN` implements `encoding.TextMarshaler` and `encoding.TextUnmarshaler`, so it can be used directly in JSON or YAML configuration, or as a command-line flag with `flag.TextVar`:

```go
type Config struct {
	Database *dsn.DSN `json:"database"`
}

var conf Config
err := json.Unmarshal([]byte(`{"database": "honu://localhost:3264"}`), &conf)
```

Like `String`, `MarshalText` includes the password.

## Copying and comparing

- `Clone` returns a deep copy that you can change without affecting the original.
- `Equal` reports whether two DSNs are the same. It matches option keys regardless of case, but compares providers exactly, so `postgres://` and `postgresql://` aren't equal.
- `IsProvider` checks the provider, ignoring case and accepting aliases. `postgres` and `postgresql` match each other:

```go
uri, _ := dsn.Parse("postgresql://localhost/mydb")
uri.IsProvider(dsn.Postgres) // true
```

The package defines constants for common providers and drivers, such as `dsn.Postgres`, `dsn.SQLite3`, `dsn.MySQL`, `dsn.Honu`, and `dsn.PgX`.

## PostgreSQL connection pools

`PGConnectionOptions` reads connection pool settings from a DSN for use with `database/sql`. It returns the pool settings, and a connection string with those options removed so that they aren't sent to the server. The original DSN is not changed.

| Option | `PostgresOptions` field | Default |
|---|---|---|
| `max_idle_conns` | `MaxIdleConns` | 8 |
| `max_open_conns` | `MaxOpenConns` | 16 |
| `conn_max_lifetime` | `ConnMaxLifetime` | 1h |
| `conn_max_idle_time` | `ConnMaxIdleTime` | 30m |

The second argument adds options that the DSN doesn't already set, and can be nil:

```go
uri, _ := dsn.Parse("postgresql://localhost/mydb?max_open_conns=32")

connStr, opts, err := dsn.PGConnectionOptions(uri, map[string]string{dsn.SSLMode: "require"})
// connStr is "postgresql://localhost/mydb?sslmode=require"
// opts.MaxOpenConns is 32, and the other fields have their defaults.

db, err := sql.Open("pgx", connStr)
db.SetMaxIdleConns(opts.MaxIdleConns)
db.SetMaxOpenConns(opts.MaxOpenConns)
db.SetConnMaxLifetime(opts.ConnMaxLifetime)
db.SetConnMaxIdleTime(opts.ConnMaxIdleTime)
```

If a pool setting has an invalid value, such as `max_open_conns=abc`, the default is used and the option is left in the connection string.
