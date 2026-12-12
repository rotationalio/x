package dsn_test

import (
	"encoding/json"
	"testing"

	"go.rtnl.ai/x/assert"
	"go.rtnl.ai/x/dsn"
)

// cSpell: ignore jdoe, mydb, mypassword, xxxxx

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
			{
				// The scheme is lowercased.
				"PostgreSQL://localhost/mydb",
				&dsn.DSN{Provider: "postgresql", Host: "localhost", Path: "mydb"},
			},
			{
				// The case of option keys is kept.
				"honu://localhost:3264?TlsMode=verify",
				&dsn.DSN{Provider: "honu", Host: "localhost", Port: 3264, Options: dsn.Options{"TlsMode": "verify"}},
			},
			{
				// Keys that differ only in case: the last key in sorted order wins.
				"honu://localhost?A=1&a=2",
				&dsn.DSN{Provider: "honu", Host: "localhost", Options: dsn.Options{"a": "2"}},
			},
			{
				// Only the first value of a repeated key is kept.
				"honu://localhost?a=1&a=2",
				&dsn.DSN{Provider: "honu", Host: "localhost", Options: dsn.Options{"a": "1"}},
			},
			{
				// An option without a value is set to the empty string.
				"honu://localhost?flag",
				&dsn.DSN{Provider: "honu", Host: "localhost", Options: dsn.Options{"flag": ""}},
			},
			{
				"sqlite3:///path%20with%20space.db",
				&dsn.DSN{Provider: "sqlite3", Path: "path with space.db"},
			},
		}

		for i, tc := range testCases {
			actual, err := dsn.Parse(tc.uri)
			assert.Ok(t, err, "test case %d: expected %q to parse", i, tc.uri)
			assert.Equal(t, tc.expected, actual, "test case %d: parsed DSN for %q does not match", i, tc.uri)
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
			{"postgresql://local host/mydb", dsn.ErrCannotParseDSN},
			{"postgresql://jdoe:<mypassword>@localhost:foo/mydb", dsn.ErrCannotParsePort},
			{"postgresql://localhost:foo/mydb", dsn.ErrCannotParsePort},
			{"postgresql://[::1]:foo/mydb", dsn.ErrCannotParsePort},
			{"postgresql://localhost:-1/mydb", dsn.ErrCannotParsePort},
			{"mysql+odbc+sand://jdoe:mypassword@localhost:3306/mydb", dsn.ErrCannotParseProvider},
			{"postgresql://jdoe:mypassword@localhost:656656/mydb", dsn.ErrCannotParsePort},
		}

		for i, tc := range testCases {
			actual, err := dsn.Parse(tc.uri)
			assert.ErrorIs(t, err, tc.err, "test case %d: wrong error for %q", i, tc.uri)
			assert.Nil(t, actual, "test case %d: no DSN should be returned for %q", i, tc.uri)
		}
	})

	t.Run("ErrorMessage", func(t *testing.T) {
		// The net/url error is joined to the sentinel error, without the DSN itself, so
		// that the password is not included in the error message.
		_, err := dsn.Parse("postgresql://janedoe:s3cret@local host/mydb")
		assert.ErrorIs(t, err, dsn.ErrCannotParseDSN, "a syntax error should be ErrCannotParseDSN")
		assert.Contains(t, err.Error(), "invalid character", "the net/url error should be joined to the error")
		assert.NotContains(t, err.Error(), "s3cret", "the error must not include the password")

		_, err = dsn.Parse("postgresql://janedoe:s3cret@localhost:foo/mydb")
		assert.ErrorIs(t, err, dsn.ErrCannotParsePort, "a non-numeric port should be ErrCannotParsePort")
		assert.Contains(t, err.Error(), "invalid port", "the net/url error should be joined to the error")
		assert.NotContains(t, err.Error(), "s3cret", "the error must not include the password")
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
			// A driver without a provider is dropped, so it is not parsed as the provider.
			"//localhost:26257/mydb",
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
		{
			// A user with an empty username and password is dropped.
			"postgresql://localhost/mydb",
			&dsn.DSN{Provider: "postgresql", User: &dsn.UserInfo{}, Host: "localhost", Path: "mydb"},
		},
		{
			"postgresql://:mypassword@localhost/mydb",
			&dsn.DSN{Provider: "postgresql", User: &dsn.UserInfo{Password: "mypassword"}, Host: "localhost", Path: "mydb"},
		},
		{
			"postgresql://localhost/my%20db",
			&dsn.DSN{Provider: "postgresql", Host: "localhost", Path: "my db"},
		},
	}

	for i, tc := range testCases {
		actual := tc.uri.String()
		assert.Equal(t, tc.expected, actual, "test case %d: String returned the wrong DSN", i)
	}

	t.Run("Nil", func(t *testing.T) {
		var d *dsn.DSN
		assert.Equal(t, "", d.String(), "a nil DSN should return an empty string")
	})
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
		"sqlite3:///path%20with%20space.db",
		"postgresql://localhost:0/mydb",
		"postgresql://janedoe:@localhost/mydb",
		"postgresql://:mypassword@localhost/mydb",
		"postgresql://localhost/my%2Fdb",
		"postgresql://localhost/my%2Fschema/my%20db",
		"sqlite3:///path/to/my%2Ftest.db",
		"postgresql://localhost/mydb?TlsMode=verify",
		"postgresql://localhost/mydb?flag=",
	}

	for i, uri := range testCases {
		parsed, err := dsn.Parse(uri)
		assert.Ok(t, err, "test case %d: expected %q to parse", i, uri)
		assert.Equal(t, uri, parsed.String(), "test case %d: %q did not round trip", i, uri)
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
			{"PostgreSQL://localhost/mydb", "postgresql://localhost/mydb"},
			{"honu://localhost?flag", "honu://localhost?flag="},
			{"honu://localhost?b=2&a=1", "honu://localhost?a=1&b=2"},
		}

		for i, tc := range testCases {
			parsed, err := dsn.Parse(tc.uri)
			assert.Ok(t, err, "test case %d: expected %q to parse", i, tc.uri)
			assert.Equal(t, tc.expected, parsed.String(), "test case %d: %q was not normalized as expected", i, tc.uri)
		}
	})
}

func TestPath(t *testing.T) {
	// Path holds the unescaped path; String keeps the escaping from Parse.
	parsed, err := dsn.Parse("postgresql://localhost/my%2Fdb")
	assert.Ok(t, err, "a DSN with an escaped slash should parse")
	assert.Equal(t, "my/db", parsed.Path, "Path should be unescaped")
	assert.Equal(t, "postgresql://localhost/my%2Fdb", parsed.String(), "String should keep the escaped slash")

	// If Path is changed, the escaping from Parse no longer applies.
	parsed.Path = "other/db"
	assert.Equal(t, "postgresql://localhost/other/db", parsed.String(), "String should escape a changed Path normally")
}

func TestRedacted(t *testing.T) {
	testCases := []struct {
		name     string
		uri      string
		expected string
	}{
		{"Password", "postgresql://janedoe:mypassword@localhost:5432/mydb", "postgresql://janedoe:xxxxx@localhost:5432/mydb"},
		{"EmptyPassword", "postgresql://janedoe:@localhost/mydb", "postgresql://janedoe:xxxxx@localhost/mydb"},
		{"NoPassword", "postgresql://janedoe@localhost/mydb", "postgresql://janedoe@localhost/mydb"},
		{"NoUser", "honu://localhost:3264?tlsmode=verify", "honu://localhost:3264?tlsmode=verify"},
		{"PasswordOption", "postgresql://localhost/mydb?password=mypassword", "postgresql://localhost/mydb?password=mypassword"},
		{"Embedded", "sqlite3:///path/to/test.db", "sqlite3:///path/to/test.db"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := dsn.Parse(tc.uri)
			assert.Ok(t, err, "expected %q to parse", tc.uri)
			assert.Equal(t, tc.expected, parsed.Redacted(), "Redacted should replace only the user info password")
			assert.Equal(t, tc.uri, parsed.String(), "Redacted must not modify the DSN")
		})
	}

	t.Run("Nil", func(t *testing.T) {
		var d *dsn.DSN
		assert.Equal(t, "", d.Redacted(), "a nil DSN should return an empty string")
	})
}

func TestText(t *testing.T) {
	t.Run("MarshalText", func(t *testing.T) {
		parsed, err := dsn.Parse("postgresql://janedoe:mypassword@localhost:5432/mydb?sslmode=disable")
		assert.Ok(t, err, "the DSN should parse")

		text, err := parsed.MarshalText()
		assert.Ok(t, err, "MarshalText should not return an error")
		assert.Equal(t, parsed.String(), string(text), "MarshalText should return the same DSN as String")
	})

	t.Run("UnmarshalText", func(t *testing.T) {
		var d dsn.DSN
		err := d.UnmarshalText([]byte("honu://localhost:3264?tlsmode=verify"))
		assert.Ok(t, err, "UnmarshalText should parse a valid DSN")
		assert.Equal(t, dsn.DSN{Provider: "honu", Host: "localhost", Port: 3264, Options: dsn.Options{"tlsmode": "verify"}}, d, "UnmarshalText should set the parsed DSN")
	})

	t.Run("UnmarshalTextInvalid", func(t *testing.T) {
		d := dsn.DSN{Provider: "honu", Host: "localhost"}
		err := d.UnmarshalText([]byte("honu://localhost:foo"))
		assert.ErrorIs(t, err, dsn.ErrCannotParsePort, "UnmarshalText should return the error from Parse")
		assert.Equal(t, dsn.DSN{Provider: "honu", Host: "localhost"}, d, "UnmarshalText must not modify the DSN on an error")
	})

	t.Run("JSON", func(t *testing.T) {
		type config struct {
			Database *dsn.DSN `json:"database"`
		}

		uri := "postgresql://janedoe:@localhost:0/my%2Fdb?sslmode=disable"
		data, err := json.Marshal(config{Database: mustParse(t, uri)})
		assert.Ok(t, err, "a DSN should marshal to JSON")
		assert.Equal(t, `{"database":"`+uri+`"}`, string(data), "a DSN should marshal to a JSON string")

		var cfg config
		err = json.Unmarshal(data, &cfg)
		assert.Ok(t, err, "a DSN should unmarshal from a JSON string")
		assert.Equal(t, uri, cfg.Database.String(), "the DSN should round trip through JSON")

		err = json.Unmarshal([]byte(`{"database":"honu://:3264"}`), &cfg)
		assert.ErrorIs(t, err, dsn.ErrCannotParseDSN, "an invalid DSN should return the error from Parse")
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
		assert.Equal(t, orig, clone, "the clone should be equal to the original")

		// Modifying the original should not affect the clone
		orig.Driver = "psycopg"
		orig.User.Password = ""
		orig.Options["ssloptions"] = "disable"
		orig.Options["readonly"] = "true"

		assert.Equal(t, "psycopg2", clone.Driver, "changing the original driver should not change the clone")
		assert.Equal(t, "mypassword", clone.User.Password, "the clone should have its own copy of the user")
		assert.Equal(t, "require", clone.Options["ssloptions"], "the clone should have its own copy of the options")
		assert.Equal(t, "", clone.Options["readonly"], "options added to the original should not be added to the clone")
	})

	t.Run("NilFields", func(t *testing.T) {
		orig := &dsn.DSN{Provider: "sqlite3", Path: "path/to/test.db"}
		clone := orig.Clone()
		assert.Equal(t, orig, clone, "the clone should be equal to the original")
		assert.Nil(t, clone.User, "a nil User should stay nil")
		assert.True(t, clone.Options == nil, "nil Options should stay nil")
	})

	t.Run("EmptyOptions", func(t *testing.T) {
		orig := &dsn.DSN{Provider: "sqlite3", Path: "path/to/test.db", Options: dsn.Options{}}
		clone := orig.Clone()
		assert.True(t, clone.Options != nil, "empty Options should stay empty, not nil")
		assert.Len(t, clone.Options, 0, "empty Options should stay empty")
	})

	t.Run("Parsed", func(t *testing.T) {
		// The explicit zero port, empty password, and escaped path are cloned.
		uri := "postgresql://janedoe:@localhost:0/my%2Fdb"
		clone := mustParse(t, uri).Clone()
		assert.Equal(t, uri, clone.String(), "the clone should have the same DSN string as the original")
	})

	t.Run("Nil", func(t *testing.T) {
		var orig *dsn.DSN
		assert.Nil(t, orig.Clone(), "cloning a nil DSN should return nil")
	})
}

func TestEqual(t *testing.T) {
	base := "postgresql://janedoe:mypassword@localhost:5432/mydb?sslmode=disable"

	testCases := []struct {
		name  string
		a, b  *dsn.DSN
		equal bool
	}{
		{"Same", mustParse(t, base), mustParse(t, base), true},
		{"Clone", mustParse(t, base), mustParse(t, base).Clone(), true},
		{"OptionKeyCase", mustParse(t, base), mustParse(t, "postgresql://janedoe:mypassword@localhost:5432/mydb?SSLMode=disable"), true},
		{"OptionOrder", mustParse(t, "honu://localhost?a=1&b=2"), mustParse(t, "honu://localhost?b=2&a=1"), true},
		{"NilAndEmptyOptions", &dsn.DSN{Provider: "honu", Host: "localhost"}, &dsn.DSN{Provider: "honu", Host: "localhost", Options: dsn.Options{}}, true},
		{"NilAndEmptyUser", &dsn.DSN{Provider: "honu", Host: "localhost"}, &dsn.DSN{Provider: "honu", Host: "localhost", User: &dsn.UserInfo{}}, true},
		{"BothNil", nil, nil, true},
		{"Provider", mustParse(t, base), mustParse(t, "postgres://janedoe:mypassword@localhost:5432/mydb?sslmode=disable"), false},
		{"Driver", mustParse(t, base), mustParse(t, "postgresql+pgx://janedoe:mypassword@localhost:5432/mydb?sslmode=disable"), false},
		{"Username", mustParse(t, base), mustParse(t, "postgresql://jdoe:mypassword@localhost:5432/mydb?sslmode=disable"), false},
		{"Password", mustParse(t, base), mustParse(t, "postgresql://janedoe:other@localhost:5432/mydb?sslmode=disable"), false},
		{"EmptyPassword", mustParse(t, "postgresql://janedoe@localhost/mydb"), mustParse(t, "postgresql://janedoe:@localhost/mydb"), false},
		{"Host", mustParse(t, base), mustParse(t, "postgresql://janedoe:mypassword@db.example.com:5432/mydb?sslmode=disable"), false},
		{"Port", mustParse(t, base), mustParse(t, "postgresql://janedoe:mypassword@localhost:5433/mydb?sslmode=disable"), false},
		{"ZeroPort", mustParse(t, "postgresql://localhost/mydb"), mustParse(t, "postgresql://localhost:0/mydb"), false},
		{"Path", mustParse(t, base), mustParse(t, "postgresql://janedoe:mypassword@localhost:5432/otherdb?sslmode=disable"), false},
		{"EscapedPath", mustParse(t, "postgresql://localhost/my/db"), mustParse(t, "postgresql://localhost/my%2Fdb"), false},
		{"OptionValue", mustParse(t, base), mustParse(t, "postgresql://janedoe:mypassword@localhost:5432/mydb?sslmode=require"), false},
		{"ExtraOption", mustParse(t, base), mustParse(t, base+"&connect_timeout=10"), false},
		{"OneNil", mustParse(t, base), nil, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.equal, tc.a.Equal(tc.b), "a.Equal(b) returned the wrong result")
			assert.Equal(t, tc.equal, tc.b.Equal(tc.a), "Equal should be symmetric")
		})
	}
}

func TestIsProvider(t *testing.T) {
	testCases := []struct {
		provider string
		check    string
		expected bool
	}{
		{"postgres", dsn.Postgres, true},
		{"postgres", dsn.Postgresql, true},
		{"postgresql", dsn.Postgres, true},
		{"postgresql", dsn.Postgresql, true},
		{"postgresql", "PostgreSQL", true},
		{"sqlite3", dsn.SQLite3, true},
		{"sqlite3", dsn.SQLite, false},
		{"mysql", dsn.Postgres, false},
		{"", dsn.Postgres, false},
	}

	for i, tc := range testCases {
		d := &dsn.DSN{Provider: tc.provider}
		assert.Equal(t, tc.expected, d.IsProvider(tc.check), "test case %d: IsProvider(%q) for provider %q", i, tc.check, tc.provider)
	}

	t.Run("Nil", func(t *testing.T) {
		var d *dsn.DSN
		assert.False(t, d.IsProvider(dsn.Postgres), "a nil DSN should not match any provider")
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
	assert.True(t, ok, "Get should find an option added with Set")
	assert.Equal(t, "UTC", tz, "Get should return the value added with Set")

	readonly, ok := dsn.Get("READONLY")
	assert.True(t, ok, "Get should find an option regardless of the case of the key")
	assert.Equal(t, "true", readonly, "Set should format a bool as true or false")
	assert.True(t, dsn.ReadOnly(), "ReadOnly should be true when the readonly option is true")

	dsn.Set("ReadOnly", false)
	assert.Len(t, dsn.Options, 2, "Set should replace an option whose key differs only in case")
	assert.False(t, dsn.ReadOnly(), "ReadOnly should be false after the readonly option is replaced")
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
			assert.Equal(t, tc.expected, tc.uri.FileURI(), "FileURI returned the wrong URI")
		})
	}
}

// Parses the DSN, failing the test if it cannot be parsed.
func mustParse(t *testing.T, uri string) *dsn.DSN {
	t.Helper()
	parsed, err := dsn.Parse(uri)
	assert.Ok(t, err, "expected test DSN %q to parse", uri)
	return parsed
}
