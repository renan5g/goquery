package goquery

import "fmt"

var (
	Postgres = PostgreSQLDialect{}
	MySQL    = MySQLDialect{}
	SQLite   = SQLiteDialect{}
)

type PostgreSQLDialect struct{}

func (d PostgreSQLDialect) Name() string {
	return "postgres"
}

func (d PostgreSQLDialect) QuoteIdentifier(name string) string {
	return fmt.Sprintf(`"%s"`, name)
}

func (d PostgreSQLDialect) Placeholder(index int) string {
	return fmt.Sprintf("$%d", index+1)
}

func (d PostgreSQLDialect) SupportsReturning() bool {
	return true
}

func (d PostgreSQLDialect) SupportsUpsert() bool {
	return true
}

func (d PostgreSQLDialect) LimitClause(limit, offset int) string {
	if limit > 0 && offset > 0 {
		return fmt.Sprintf("LIMIT %d OFFSET %d", limit, offset)
	}
	if limit > 0 {
		return fmt.Sprintf("LIMIT %d", limit)
	}
	if offset > 0 {
		return fmt.Sprintf("OFFSET %d", offset)
	}
	return ""
}

func (d PostgreSQLDialect) ShouldSortKeys() bool {
	return true
}

type MySQLDialect struct{}

func (d MySQLDialect) Name() string {
	return "mysql"
}

func (d MySQLDialect) QuoteIdentifier(name string) string {
	return fmt.Sprintf("`%s`", name)
}

func (d MySQLDialect) Placeholder(index int) string {
	return "?"
}

func (d MySQLDialect) SupportsReturning() bool {
	return false
}

func (d MySQLDialect) SupportsUpsert() bool {
	return true
}

func (d MySQLDialect) LimitClause(limit, offset int) string {
	if limit > 0 && offset > 0 {
		return fmt.Sprintf("LIMIT %d, %d", offset, limit)
	}
	if limit > 0 {
		return fmt.Sprintf("LIMIT %d", limit)
	}
	return ""
}

func (d MySQLDialect) ShouldSortKeys() bool {
	return true
}

type SQLiteDialect struct{}

func (d SQLiteDialect) Name() string {
	return "sqlite"
}

func (d SQLiteDialect) QuoteIdentifier(name string) string {
	return fmt.Sprintf(`"%s"`, name)
}

func (d SQLiteDialect) Placeholder(index int) string {
	return "?"
}

func (d SQLiteDialect) SupportsReturning() bool {
	return true
}

func (d SQLiteDialect) SupportsUpsert() bool {
	return true
}

func (d SQLiteDialect) LimitClause(limit, offset int) string {
	if limit > 0 && offset > 0 {
		return fmt.Sprintf("LIMIT %d OFFSET %d", limit, offset)
	}
	if limit > 0 {
		return fmt.Sprintf("LIMIT %d", limit)
	}
	return ""
}

func (d SQLiteDialect) ShouldSortKeys() bool {
	return true
}
