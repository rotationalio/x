package dsn_test

import (
	"testing"
	"time"

	"go.rtnl.ai/x/assert"
	"go.rtnl.ai/x/dsn"
)

func TestPGConnectionOptions(t *testing.T) {
	testCases := []struct {
		uri      string
		defaults map[string]string
		opts     *dsn.PostgresOptions
		connStr  string
		err      error
	}{
		{
			uri:      "postgresql://localhost:5432/mydb",
			defaults: nil,
			opts: &dsn.PostgresOptions{
				MaxIdleConns:    dsn.DefaultMaxIdleConns,
				MaxOpenConns:    dsn.DefaultMaxOpenConns,
				ConnMaxLifetime: dsn.DefaultConnMaxLifetime,
				ConnMaxIdleTime: dsn.DefaultConnMaxIdleTime,
			},
			connStr: "postgresql://localhost:5432/mydb",
			err:     nil,
		},
		{
			uri: "postgresql://localhost:5432/mydb?sslmode=disable",
			defaults: map[string]string{
				dsn.SSLMode:                 "prefer",
				dsn.ConnectTimeout:          "60",
				dsn.FallbackApplicationName: "myapp",
			},
			opts: &dsn.PostgresOptions{
				MaxIdleConns:    dsn.DefaultMaxIdleConns,
				MaxOpenConns:    dsn.DefaultMaxOpenConns,
				ConnMaxLifetime: dsn.DefaultConnMaxLifetime,
				ConnMaxIdleTime: dsn.DefaultConnMaxIdleTime,
			},
			connStr: "postgresql://localhost:5432/mydb?connect_timeout=60&fallback_application_name=myapp&sslmode=disable",
			err:     nil,
		},
		{
			uri: "postgresql://localhost:5432/mydb?sslmode=disable",
			defaults: map[string]string{
				dsn.SSLMode:                 "prefer",
				dsn.ConnectTimeout:          "60",
				dsn.FallbackApplicationName: "myapp",
				dsn.MaxIdleConns:            "128",
				dsn.MaxOpenConns:            "512",
				dsn.ConnMaxLifetime:         "60m",
				dsn.ConnMaxIdleTime:         "6m",
			},
			opts: &dsn.PostgresOptions{
				MaxIdleConns:    128,
				MaxOpenConns:    512,
				ConnMaxLifetime: 1 * time.Hour,
				ConnMaxIdleTime: 6 * time.Minute,
			},
			connStr: "postgresql://localhost:5432/mydb?connect_timeout=60&fallback_application_name=myapp&sslmode=disable",
		},
		{
			// Options in the DSN are used instead of the defaults and removed.
			uri: "postgresql://localhost:5432/mydb?max_idle_conns=2&max_open_conns=4&conn_max_lifetime=5m&conn_max_idle_time=1m&sslmode=require",
			defaults: map[string]string{
				dsn.MaxIdleConns: "128",
				dsn.SSLMode:      "prefer",
			},
			opts: &dsn.PostgresOptions{
				MaxIdleConns:    2,
				MaxOpenConns:    4,
				ConnMaxLifetime: 5 * time.Minute,
				ConnMaxIdleTime: 1 * time.Minute,
			},
			connStr: "postgresql://localhost:5432/mydb?sslmode=require",
		},
		{
			// Option keys are case-insensitive: they are read and removed in any case,
			// and a default does not override an option set in a different case.
			uri: "postgresql://localhost:5432/mydb?MAX_IDLE_CONNS=2&Max_Open_Conns=4&CONN_MAX_LIFETIME=5m&Conn_Max_Idle_Time=1m&SSLMode=require",
			defaults: map[string]string{
				dsn.SSLMode: "prefer",
			},
			opts: &dsn.PostgresOptions{
				MaxIdleConns:    2,
				MaxOpenConns:    4,
				ConnMaxLifetime: 5 * time.Minute,
				ConnMaxIdleTime: 1 * time.Minute,
			},
			connStr: "postgresql://localhost:5432/mydb?SSLMode=require",
		},
		{
			// TODO: an invalid value is ignored and left in the connection string.
			uri:      "postgresql://localhost:5432/mydb?max_open_conns=abc",
			defaults: nil,
			opts: &dsn.PostgresOptions{
				MaxIdleConns:    dsn.DefaultMaxIdleConns,
				MaxOpenConns:    dsn.DefaultMaxOpenConns,
				ConnMaxLifetime: dsn.DefaultConnMaxLifetime,
				ConnMaxIdleTime: dsn.DefaultConnMaxIdleTime,
			},
			connStr: "postgresql://localhost:5432/mydb?max_open_conns=abc",
		},
	}

	for i, tc := range testCases {
		uri, err := dsn.Parse(tc.uri)
		assert.Ok(t, err, "test case %d: expected %q to parse", i, tc.uri)
		orig := uri.String()

		connStr, opts, err := dsn.PGConnectionOptions(uri, tc.defaults)
		if tc.err != nil {
			assert.EqualError(t, err, tc.err.Error(), "test case %d: wrong error", i)
			assert.Equal(t, "", connStr, "test case %d: no connection string should be returned on an error", i)
			assert.Nil(t, opts, "test case %d: no options should be returned on an error", i)
		} else {
			assert.Ok(t, err, "test case %d: expected no error", i)
			assert.Equal(t, tc.connStr, connStr, "test case %d: wrong connection string", i)
			assert.Equal(t, tc.opts, opts, "test case %d: wrong connection options", i)
		}

		assert.Equal(t, orig, uri.String(), "test case %d: the caller's DSN must not be modified", i)
	}
}
