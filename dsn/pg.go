package dsn

import "time"

const (
	MaxIdleConns            = "max_idle_conns"
	MaxOpenConns            = "max_open_conns"
	ConnMaxLifetime         = "conn_max_lifetime"
	ConnMaxIdleTime         = "conn_max_idle_time"
	SSLMode                 = "sslmode"
	ConnectTimeout          = "connect_timeout"
	FallbackApplicationName = "fallback_application_name"

	DefaultMaxIdleConns    = 8
	DefaultMaxOpenConns    = 16
	DefaultConnMaxLifetime = 1 * time.Hour
	DefaultConnMaxIdleTime = 30 * time.Minute
)

type PostgresOptions struct {
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// Returns Postgres specific connection options for the given DSN as well as a new
// connection DSN string with the options removed so they are not duplicated. This
// function is used for providing specific options to a database connection manager.
// Defaults can be specified to provide default values for the connection options if
// they are not set in the DSN.
func PGConnectionOptions(uri *DSN, defaults map[string]string) (connStr string, opts *PostgresOptions, err error) {
	// Make a copy of the database URL to avoid modifying the original.
	dsn := uri.Clone()
	dsn.Options = updateOptions(dsn.Options, defaults)

	opts = &PostgresOptions{
		MaxIdleConns:    DefaultMaxIdleConns,
		MaxOpenConns:    DefaultMaxOpenConns,
		ConnMaxLifetime: DefaultConnMaxLifetime,
		ConnMaxIdleTime: DefaultConnMaxIdleTime,
	}

	// Option keys are case-insensitive, so Delete removes the key in whatever case it
	// was given; otherwise it would be passed on to the server in the connection string.
	if maxIdleConns, err := dsn.Options.Int(MaxIdleConns); err == nil {
		opts.MaxIdleConns = maxIdleConns
		dsn.Options.Delete(MaxIdleConns)
	}

	if maxOpenConns, err := dsn.Options.Int(MaxOpenConns); err == nil {
		opts.MaxOpenConns = maxOpenConns
		dsn.Options.Delete(MaxOpenConns)
	}

	if connMaxLifetime, err := dsn.Options.Duration(ConnMaxLifetime); err == nil {
		opts.ConnMaxLifetime = connMaxLifetime
		dsn.Options.Delete(ConnMaxLifetime)
	}

	if connMaxIdleTime, err := dsn.Options.Duration(ConnMaxIdleTime); err == nil {
		opts.ConnMaxIdleTime = connMaxIdleTime
		dsn.Options.Delete(ConnMaxIdleTime)
	}

	return dsn.String(), opts, nil
}

// Returns the options with each default added whose key is not already set, ignoring
// case. The options are modified in place, and allocated if nil and there are defaults.
func updateOptions(options Options, defaults map[string]string) Options {
	for key, val := range defaults {
		if _, ok := options.Get(key); !ok {
			options.Set(key, val)
		}
	}
	return options
}
