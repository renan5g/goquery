package goquery

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPostgreSQLDialect(t *testing.T) {
	dialect := PostgreSQLDialect{}

	t.Run("Name", func(t *testing.T) {
		assert.Equal(t, "postgres", dialect.Name())
	})

	t.Run("QuoteIdentifier", func(t *testing.T) {
		tests := []struct {
			input    string
			expected string
		}{
			{"name", `"name"`},
			{"user_id", `"user_id"`},
			{"table_name", `"table_name"`},
		}

		for _, tt := range tests {
			result := dialect.QuoteIdentifier(tt.input)
			assert.Equal(t, tt.expected, result)
		}
	})

	t.Run("Placeholder", func(t *testing.T) {
		tests := []struct {
			index    int
			expected string
		}{
			{0, "$1"},
			{1, "$2"},
			{10, "$11"},
		}

		for _, tt := range tests {
			result := dialect.Placeholder(tt.index)
			assert.Equal(t, tt.expected, result)
		}
	})

	t.Run("SupportsReturning", func(t *testing.T) {
		assert.True(t, dialect.SupportsReturning())
	})

	t.Run("SupportsUpsert", func(t *testing.T) {
		assert.True(t, dialect.SupportsUpsert())
	})

	t.Run("LimitClause", func(t *testing.T) {
		tests := []struct {
			limit    int
			offset   int
			expected string
		}{
			{10, 0, "LIMIT 10"},
			{0, 20, "OFFSET 20"},
			{10, 20, "LIMIT 10 OFFSET 20"},
			{0, 0, ""},
		}

		for _, tt := range tests {
			result := dialect.LimitClause(tt.limit, tt.offset)
			assert.Equal(t, tt.expected, result)
		}
	})
}

func TestMySQLDialect(t *testing.T) {
	dialect := MySQLDialect{}

	t.Run("Name", func(t *testing.T) {
		assert.Equal(t, "mysql", dialect.Name())
	})

	t.Run("QuoteIdentifier", func(t *testing.T) {
		tests := []struct {
			input    string
			expected string
		}{
			{"name", "`name`"},
			{"user_id", "`user_id`"},
			{"table_name", "`table_name`"},
		}

		for _, tt := range tests {
			result := dialect.QuoteIdentifier(tt.input)
			assert.Equal(t, tt.expected, result)
		}
	})

	t.Run("Placeholder", func(t *testing.T) {
		tests := []struct {
			index    int
			expected string
		}{
			{0, "?"},
			{1, "?"},
			{10, "?"},
		}

		for _, tt := range tests {
			result := dialect.Placeholder(tt.index)
			assert.Equal(t, tt.expected, result)
		}
	})

	t.Run("SupportsReturning", func(t *testing.T) {
		assert.False(t, dialect.SupportsReturning())
	})

	t.Run("SupportsUpsert", func(t *testing.T) {
		assert.True(t, dialect.SupportsUpsert())
	})

	t.Run("LimitClause", func(t *testing.T) {
		tests := []struct {
			limit    int
			offset   int
			expected string
		}{
			{10, 0, "LIMIT 10"},
			{0, 20, ""},
			{10, 20, "LIMIT 20, 10"},
			{0, 0, ""},
		}

		for _, tt := range tests {
			result := dialect.LimitClause(tt.limit, tt.offset)
			assert.Equal(t, tt.expected, result)
		}
	})
}

func TestSQLiteDialect(t *testing.T) {
	dialect := SQLiteDialect{}

	t.Run("Name", func(t *testing.T) {
		assert.Equal(t, "sqlite", dialect.Name())
	})

	t.Run("QuoteIdentifier", func(t *testing.T) {
		tests := []struct {
			input    string
			expected string
		}{
			{"name", `"name"`},
			{"user_id", `"user_id"`},
			{"table_name", `"table_name"`},
		}

		for _, tt := range tests {
			result := dialect.QuoteIdentifier(tt.input)
			assert.Equal(t, tt.expected, result)
		}
	})

	t.Run("Placeholder", func(t *testing.T) {
		tests := []struct {
			index    int
			expected string
		}{
			{0, "?"},
			{1, "?"},
			{10, "?"},
		}

		for _, tt := range tests {
			result := dialect.Placeholder(tt.index)
			assert.Equal(t, tt.expected, result)
		}
	})

	t.Run("SupportsReturning", func(t *testing.T) {
		assert.True(t, dialect.SupportsReturning())
	})

	t.Run("SupportsUpsert", func(t *testing.T) {
		assert.True(t, dialect.SupportsUpsert())
	})

	t.Run("LimitClause", func(t *testing.T) {
		tests := []struct {
			limit    int
			offset   int
			expected string
		}{
			{10, 0, "LIMIT 10"},
			{0, 20, ""},
			{10, 20, "LIMIT 10 OFFSET 20"},
			{0, 0, ""},
		}

		for _, tt := range tests {
			result := dialect.LimitClause(tt.limit, tt.offset)
			assert.Equal(t, tt.expected, result)
		}
	})
}

func TestDialectInstances(t *testing.T) {
	t.Run("Postgres instance", func(t *testing.T) {
		assert.Equal(t, "postgres", Postgres.Name())
	})

	t.Run("MySQL instance", func(t *testing.T) {
		assert.Equal(t, "mysql", MySQL.Name())
	})

	t.Run("SQLite instance", func(t *testing.T) {
		assert.Equal(t, "sqlite", SQLite.Name())
	})
}

func TestDialectComparison(t *testing.T) {
	postgres := PostgreSQLDialect{}
	mysql := MySQLDialect{}
	sqlite := SQLiteDialect{}

	assert.NotEqual(t, postgres.QuoteIdentifier("name"), mysql.QuoteIdentifier("name"))
	assert.Equal(t, postgres.QuoteIdentifier("name"), sqlite.QuoteIdentifier("name"))

	assert.NotEqual(t, postgres.Placeholder(0), mysql.Placeholder(0))
	assert.Equal(t, mysql.Placeholder(0), sqlite.Placeholder(0))

	postgresLimit := postgres.LimitClause(10, 20)
	mysqlLimit := mysql.LimitClause(10, 20)
	assert.NotEqual(t, postgresLimit, mysqlLimit)

	assert.NotEqual(t, postgres.SupportsReturning(), mysql.SupportsReturning())
	assert.Equal(t, postgres.SupportsReturning(), sqlite.SupportsReturning())
}
