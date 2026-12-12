package dsn_test

import (
	"testing"

	"go.rtnl.ai/x/assert"
	"go.rtnl.ai/x/dsn"
)

// cSpell: ignore jdoe, mydb, mypassword

func TestParse(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		testCases := []struct {
			uri      string
			expected *dsn.DSN
		}{
			{
				"sqlite3:///path/to/test.db",
				&dsn.DSN{Provider: "sqlite3", Path: "path/to/test.db"},
			},
			{
				"sqlite3:////absolute/path/test.db",
				&dsn.DSN{Provider: "sqlite3", Path: "/absolute/path/test.db"},
			},
			{
				"leveldb:///path/to/db",
				&dsn.DSN{Provider: "leveldb", Path: "path/to/db"},
			},
			{
				"leveldb:////absolute/path/db",
				&dsn.DSN{Provider: "leveldb", Path: "/absolute/path/db"},
			},
			{
				"postgresql://janedoe:mypassword@localhost:5432/mydb?schema=sample",
				&dsn.DSN{Provider: "postgresql", User: &dsn.UserInfo{Username: "janedoe", Password: "mypassword"}, Host: "localhost", Port: 5432, Path: "mydb", Options: dsn.Options{"schema": "sample"}},
			},
			{
				"postgresql+psycopg2://janedoe:mypassword@localhost:5432/mydb?schema=sample",
				&dsn.DSN{Provider: "postgresql", Driver: "psycopg2", User: &dsn.UserInfo{Username: "janedoe", Password: "mypassword"}, Host: "localhost", Port: 5432, Path: "mydb", Options: dsn.Options{"schema": "sample"}},
			},
			{
				"mysql://janedoe:mypassword@localhost:3306/mydb",
				&dsn.DSN{Provider: "mysql", User: &dsn.UserInfo{Username: "janedoe", Password: "mypassword"}, Host: "localhost", Port: 3306, Path: "mydb"},
			},
			{
				"mysql+odbc://janedoe:mypassword@localhost:3306/mydb",
				&dsn.DSN{Provider: "mysql", Driver: "odbc", User: &dsn.UserInfo{Username: "janedoe", Password: "mypassword"}, Host: "localhost", Port: 3306, Path: "mydb"},
			},
			{
				"cockroachdb+postgresql://janedoe:mypassword@localhost:26257/mydb?schema=public",
				&dsn.DSN{Provider: "cockroachdb", Driver: "postgresql", User: &dsn.UserInfo{Username: "janedoe", Password: "mypassword"}, Host: "localhost", Port: 26257, Path: "mydb", Options: dsn.Options{"schema": "public"}},
			},
			{
				"mongodb+srv://root:password@cluster0.ab1cd.mongodb.net/myDatabase?retryWrites=true&w=majority",
				&dsn.DSN{Provider: "mongodb", Driver: "srv", User: &dsn.UserInfo{Username: "root", Password: "password"}, Host: "cluster0.ab1cd.mongodb.net", Path: "myDatabase", Options: dsn.Options{"retryWrites": "true", "w": "majority"}},
			},
			{
				"honu://localhost",
				&dsn.DSN{Provider: "honu", Host: "localhost"},
			},
			{
				"honu://localhost:3264",
				&dsn.DSN{Provider: "honu", Host: "localhost", Port: 3264},
			},
			{
				"honu://localhost:3264?tlsmode=verify",
				&dsn.DSN{Provider: "honu", Host: "localhost", Port: 3264, Options: dsn.Options{"tlsmode": "verify"}},
			},
			{
				"honu+grpc://janedoe:mypassword@localhost:3264",
				&dsn.DSN{Provider: "honu", Driver: "grpc", User: &dsn.UserInfo{Username: "janedoe", Password: "mypassword"}, Host: "localhost", Port: 3264},
			},
			{
				"honu://localhost:3264/",
				&dsn.DSN{Provider: "honu", Host: "localhost", Port: 3264},
			},
			{
				"honu://janedoe@localhost:3264",
				&dsn.DSN{Provider: "honu", User: &dsn.UserInfo{Username: "janedoe"}, Host: "localhost", Port: 3264},
			},
			{
				"honu://[::1]:3264",
				&dsn.DSN{Provider: "honu", Host: "::1", Port: 3264},
			},
			{
				"honu://[::1]",
				&dsn.DSN{Provider: "honu", Host: "::1"},
			},
			{
				// The fragment is ignored.
				"honu://localhost:3264?tlsmode=verify#primary",
				&dsn.DSN{Provider: "honu", Host: "localhost", Port: 3264, Options: dsn.Options{"tlsmode": "verify"}},
			},
			{
				// The fragment is ignored.
				"postgresql://localhost:5432/mydb#primary",
				&dsn.DSN{Provider: "postgresql", Host: "localhost", Port: 5432, Path: "mydb"},
			},
		}

		for i, tc := range testCases {
			actual, err := dsn.Parse(tc.uri)
			assert.Ok(t, err, "test case %d failed", i)
			assert.Equal(t, tc.expected, actual, "test case %d failed", i)
		}

	})

	t.Run("Invalid", func(t *testing.T) {
		testCases := []struct {
			uri string
			err error
		}{
			{"", dsn.ErrCannotParseDSN},
			{"sqlite3://", dsn.ErrCannotParseDSN},
			{"sqlite3://?mode=ro", dsn.ErrCannotParseDSN},
			{"//localhost:3264", dsn.ErrCannotParseDSN},
			{"//localhost:3264/mydb", dsn.ErrCannotParseDSN},
			{"honu://:3264", dsn.ErrCannotParseDSN},
			{"honu://janedoe@:3264", dsn.ErrCannotParseDSN},
			{"honu://janedoe:mypassword@", dsn.ErrCannotParseDSN},
			{"postgresql://jdoe:<mypassword>@localhost:foo/mydb", dsn.ErrCannotParseDSN},
			{"postgresql://localhost:foo/mydb", dsn.ErrCannotParseDSN},
			{"mysql+odbc+sand://jdoe:mypassword@localhost:3306/mydb", dsn.ErrCannotParseProvider},
			{"postgresql://jdoe:mypassword@localhost:656656/mydb", dsn.ErrCannotParsePort},
		}

		for i, tc := range testCases {
			_, err := dsn.Parse(tc.uri)
			assert.ErrorIs(t, err, tc.err, "test case %d failed", i)
		}
	})
}

func TestString(t *testing.T) {
	testCases := []struct {
		expected string
		uri      *dsn.DSN
	}{
		{
			"sqlite3:///path/to/test.db",
			&dsn.DSN{Provider: "sqlite3", Path: "path/to/test.db"},
		},
		{
			"sqlite3:////absolute/path/test.db",
			&dsn.DSN{Provider: "sqlite3", Path: "/absolute/path/test.db"},
		},
		{
			"leveldb:///path/to/db",
			&dsn.DSN{Provider: "leveldb", Path: "path/to/db"},
		},
		{
			"leveldb:////absolute/path/db",
			&dsn.DSN{Provider: "leveldb", Path: "/absolute/path/db"},
		},
		{
			"postgresql://localhost:5432/mydb?schema=sample",
			&dsn.DSN{Provider: "postgresql", Host: "localhost", Port: 5432, Path: "mydb", Options: dsn.Options{"schema": "sample"}},
		},
		{
			"postgresql+psycopg2://janedoe:mypassword@localhost:5432/mydb?schema=sample",
			&dsn.DSN{Provider: "postgresql", Driver: "psycopg2", User: &dsn.UserInfo{Username: "janedoe", Password: "mypassword"}, Host: "localhost", Port: 5432, Path: "mydb", Options: dsn.Options{"schema": "sample"}},
		},
		{
			"mysql://janedoe:mypassword@localhost:3306/mydb",
			&dsn.DSN{Provider: "mysql", User: &dsn.UserInfo{Username: "janedoe", Password: "mypassword"}, Host: "localhost", Port: 3306, Path: "mydb"},
		},
		{
			"mysql+odbc://janedoe@localhost:3306/mydb",
			&dsn.DSN{Provider: "mysql", Driver: "odbc", User: &dsn.UserInfo{Username: "janedoe"}, Host: "localhost", Port: 3306, Path: "mydb"},
		},
		{
			"cockroachdb+postgresql://janedoe:mypassword@localhost:26257/mydb?schema=public",
			&dsn.DSN{Provider: "cockroachdb", Driver: "postgresql", User: &dsn.UserInfo{Username: "janedoe", Password: "mypassword"}, Host: "localhost", Port: 26257, Path: "mydb", Options: dsn.Options{"schema": "public"}},
		},
		{
			"mongodb+srv://root:password@cluster0.ab1cd.mongodb.net/myDatabase?retryWrites=true&w=majority",
			&dsn.DSN{Provider: "mongodb", Driver: "srv", User: &dsn.UserInfo{Username: "root", Password: "password"}, Host: "cluster0.ab1cd.mongodb.net", Path: "myDatabase", Options: dsn.Options{"retryWrites": "true", "w": "majority"}},
		},
		{
			"cockroachdb://localhost:26257/mydb",
			&dsn.DSN{Driver: "cockroachdb", Host: "localhost", Port: 26257, Path: "mydb"},
		},
		{
			"//localhost:26257/mydb",
			&dsn.DSN{Host: "localhost", Port: 26257, Path: "mydb"},
		},
		{
			"/mydb",
			&dsn.DSN{Path: "mydb"},
		},
		{
			"honu://localhost:3264",
			&dsn.DSN{Provider: "honu", Host: "localhost", Port: 3264},
		},
		{
			"honu://janedoe@localhost:3264?tlsmode=verify",
			&dsn.DSN{Provider: "honu", User: &dsn.UserInfo{Username: "janedoe"}, Host: "localhost", Port: 3264, Options: dsn.Options{"tlsmode": "verify"}},
		},
		{
			"honu://[::1]:3264",
			&dsn.DSN{Provider: "honu", Host: "::1", Port: 3264},
		},
		{
			"honu://[::1]",
			&dsn.DSN{Provider: "honu", Host: "::1"},
		},
		{
			"postgresql://[2001:db8::1]:5432/mydb",
			&dsn.DSN{Provider: "postgresql", Host: "2001:db8::1", Port: 5432, Path: "mydb"},
		},
	}

	for i, tc := range testCases {
		actual := tc.uri.String()
		assert.Equal(t, tc.expected, actual, "test case %d failed", i)
	}
}

func TestRoundTrip(t *testing.T) {
	// Each DSN should come back out of Parse and String unchanged.
	testCases := []string{
		"honu://localhost",
		"honu://localhost:3264",
		"honu://localhost:3264?tlsmode=verify",
		"honu+grpc://janedoe:mypassword@localhost:3264",
		"honu://janedoe@localhost:3264",
		"honu://[::1]",
		"honu://[::1]:3264",
		"honu://[fe80::1%25en0]:3264",
		"postgresql://janedoe:mypassword@[2001:db8::1]:5432/mydb?schema=sample",
		"postgresql://janedoe:mypassword@localhost:5432/mydb?schema=sample",
		"sqlite3:///path/to/test.db",
		"sqlite3:////absolute/path/test.db",
	}

	for i, uri := range testCases {
		parsed, err := dsn.Parse(uri)
		assert.Ok(t, err, "test case %d failed", i)
		assert.Equal(t, uri, parsed.String(), "test case %d failed", i)
	}

	t.Run("Normalized", func(t *testing.T) {
		// These DSNs parse, but String returns a normalized form.
		testCases := []struct {
			uri      string
			expected string
		}{
			{"honu://localhost:3264/", "honu://localhost:3264"},
			{"honu://localhost:3264#primary", "honu://localhost:3264"},
			{"honu://localhost:3264?tlsmode=verify#primary", "honu://localhost:3264?tlsmode=verify"},
		}

		for i, tc := range testCases {
			parsed, err := dsn.Parse(tc.uri)
			assert.Ok(t, err, "test case %d failed", i)
			assert.Equal(t, tc.expected, parsed.String(), "test case %d failed", i)
		}
	})
}

func TestClone(t *testing.T) {
	t.Run("Complete", func(t *testing.T) {
		orig := &dsn.DSN{
			Provider: "postgres",
			Driver:   "psycopg2",
			User: &dsn.UserInfo{
				Username: "janedoe",
				Password: "mypassword",
			},
			Host:    "localhost",
			Path:    "mydb",
			Port:    5432,
			Options: dsn.Options{"ssloptions": "require"},
		}

		clone := orig.Clone()
		assert.Equal(t, orig, clone)

		// Modifying the original should not affect the clone
		orig.Driver = "psycopg"
		orig.User.Password = ""
		orig.Options["ssloptions"] = "disable"
		orig.Options["readonly"] = "true"

		assert.Equal(t, clone.Driver, "psycopg2")
		assert.Equal(t, clone.User.Password, "mypassword")
		assert.Equal(t, clone.Options["ssloptions"], "require")
		assert.Equal(t, clone.Options["readonly"], "")
	})
}

func TestGetSet(t *testing.T) {
	dsn := &dsn.DSN{
		Provider: "sqlite3",
		Path:     "path/to/test.db",
	}

	assert.False(t, dsn.ReadOnly(), "when options is nil, ReadOnly should return false")
	tz, ok := dsn.Get("_timezone")
	assert.False(t, ok, "when options is nil, Get should return false")
	assert.Equal(t, tz, "", "when options is nil, Get should return empty string")

	dsn.Set("_timezone", "UTC")
	dsn.Set("readonly", true)

	tz, ok = dsn.Get("_timezone")
	assert.True(t, ok)
	assert.Equal(t, tz, "UTC")

	readonly, ok := dsn.Get("readonly")
	assert.True(t, ok)
	assert.Equal(t, readonly, "true")

	assert.True(t, dsn.ReadOnly())
}

func TestFileURI(t *testing.T) {
	tests := []struct {
		uri      *dsn.DSN
		expected string
		name     string
	}{
		{
			uri: &dsn.DSN{
				Provider: "sqlite3",
				Path:     "path/to/test.db",
			},
			expected: "file:path/to/test.db",
			name:     "Relative",
		},
		{
			uri: &dsn.DSN{
				Provider: "sqlite",
				Path:     "/data/db/test.db",
			},
			expected: "file:/data/db/test.db",
			name:     "Absolute",
		},
		{
			uri: &dsn.DSN{
				Provider: "sqlite3",
				Path:     "path/to/test.db",
				Options:  dsn.Options{"readonly": "true", "_timezone": "UTC"},
			},
			expected: "file:path/to/test.db?_timezone=UTC&readonly=true",
			name:     "Options",
		},
		{
			uri: &dsn.DSN{
				Provider: "sqlite",
				Path:     "/data/db/test.db",
				Options:  dsn.Options{"readonly": "true", "_timezone": "UTC"},
			},
			expected: "file:/data/db/test.db?_timezone=UTC&readonly=true",
			name:     "AbsoluteOptions",
		},
		{
			uri: &dsn.DSN{
				Provider: "sqlite",
				Path:     ":memory:",
			},
			expected: "file::memory:",
			name:     "Memory",
		},
		{
			uri: &dsn.DSN{
				Provider: "sqlite",
				Path:     "path/to/my db?#%.db",
				Options:  dsn.Options{"_timezone": "UTC"},
			},
			expected: "file:path/to/my%20db%3F%23%25.db?_timezone=UTC",
			name:     "Escaped",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.uri.FileURI())
		})
	}
}
