package dsn

import "strings"

// Common provider and driver names for ease of checking.
const (
	Honu        = "honu"
	HonuDB      = "honudb"
	Otter       = "otter"
	OtterDB     = "otterdb"
	Postgres    = "postgres"
	Postgresql  = "postgresql"
	Psycopg2    = "psycopg2"
	Psycopg     = "psycopg"
	CockroachDB = "cockroachdb"
	MySQL       = "mysql"
	SQLite      = "sqlite"
	SQLite3     = "sqlite3"
	RQLite      = "rqlite"
	LevelDB     = "leveldb"
	MongoDB     = "mongodb"
	Redis       = "redis"
	Memcached   = "memcached"
	LibPQ       = "libpq"
	PgX         = "pgx"
	Mattn       = "mattn"
	NCruces     = "ncruces"
	ModernC     = "modernc"
	Mock        = "mock"
)

// Maps alternate provider names to a canonical provider name, for IsProvider.
var providerAliases = map[string]string{
	Postgresql: Postgres,
	HonuDB:     Honu,
	OtterDB:    Otter,
}

// Returns the lowercase canonical name of the provider, resolving any alias.
func canonicalProvider(provider string) string {
	provider = strings.ToLower(provider)
	if canonical, ok := providerAliases[provider]; ok {
		return canonical
	}
	return provider
}
