package goquery

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTableImpl_ToSQL(t *testing.T) {
	tests := []struct {
		name      string
		tableName string
		alias     string
		dialect   Dialect
		expected  string
	}{
		{
			name:      "table without alias",
			tableName: "users",
			alias:     "",
			dialect:   Postgres,
			expected:  `"users"`,
		},
		{
			name:      "table with alias",
			tableName: "users",
			alias:     "u",
			dialect:   Postgres,
			expected:  `"users" AS "u"`,
		},
		{
			name:      "table with MySQL dialect",
			tableName: "orders",
			alias:     "o",
			dialect:   MySQL,
			expected:  "`orders` AS `o`",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			table := &TableImpl{TableName: tt.tableName, Alias: tt.alias}
			argIndex := 0
			sql, args := table.ToSQL(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			assert.Empty(t, args)
		})
	}
}

func TestTableImpl_As(t *testing.T) {
	table := &TableImpl{TableName: "users"}
	newTable := table.As("u")

	assert.IsType(t, &TableImpl{}, newTable)
	tableImpl := newTable.(*TableImpl)
	assert.Equal(t, "users", tableImpl.TableName)
	assert.Equal(t, "u", tableImpl.Alias)
}

func TestTableImpl_Col(t *testing.T) {
	tests := []struct {
		name      string
		tableName string
		alias     string
		colName   string
		expected  string
	}{
		{
			name:      "column from table without alias",
			tableName: "users",
			alias:     "",
			colName:   "name",
			expected:  "users",
		},
		{
			name:      "column from table with alias",
			tableName: "users",
			alias:     "u",
			colName:   "name",
			expected:  "u",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			table := &TableImpl{TableName: tt.tableName, Alias: tt.alias}
			col := table.Col(tt.colName)

			assert.IsType(t, &ColumnImpl{}, col)
			colImpl := col.(*ColumnImpl)
			assert.Equal(t, tt.colName, colImpl.Name)
			assert.Equal(t, tt.expected, colImpl.Table)
		})
	}
}

func TestTableImpl_GetTableName(t *testing.T) {
	table := &TableImpl{TableName: "users", Alias: "u"}
	assert.Equal(t, "users", table.GetTableName())
}

func TestTableImpl_GetAlias(t *testing.T) {
	table := &TableImpl{TableName: "users", Alias: "u"}
	assert.Equal(t, "u", table.GetAlias())
}

func TestColumnImpl_ToSQL(t *testing.T) {
	tests := []struct {
		name     string
		colName  string
		table    string
		alias    string
		dialect  Dialect
		expected string
	}{
		{
			name:     "column without table",
			colName:  "name",
			table:    "",
			alias:    "",
			dialect:  Postgres,
			expected: `"name"`,
		},
		{
			name:     "column with table",
			colName:  "name",
			table:    "users",
			alias:    "",
			dialect:  Postgres,
			expected: `"users"."name"`,
		},
		{
			name:     "column with alias",
			colName:  "name",
			table:    "users",
			alias:    "user_name",
			dialect:  Postgres,
			expected: `"users"."name" AS "user_name"`,
		},
		{
			name:     "column with MySQL dialect",
			colName:  "email",
			table:    "users",
			alias:    "user_email",
			dialect:  MySQL,
			expected: "`users`.`email` AS `user_email`",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			col := &ColumnImpl{Name: tt.colName, Table: tt.table, Alias: tt.alias}
			argIndex := 0
			sql, args := col.ToSQL(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			assert.Empty(t, args)
		})
	}
}

func TestColumnImpl_As(t *testing.T) {
	col := &ColumnImpl{Name: "name", Table: "users"}
	newCol := col.As("user_name")

	assert.IsType(t, &ColumnImpl{}, newCol)
	colImpl := newCol.(*ColumnImpl)
	assert.Equal(t, "name", colImpl.Name)
	assert.Equal(t, "users", colImpl.Table)
	assert.Equal(t, "user_name", colImpl.Alias)
}

func TestColumnImpl_GetTableAlias(t *testing.T) {
	col := &ColumnImpl{Name: "name", Table: "users"}
	assert.Equal(t, "users", col.GetTableAlias())
}

func TestColumnImpl_GetColumnName(t *testing.T) {
	col := &ColumnImpl{Name: "name", Table: "users"}
	assert.Equal(t, "name", col.GetColumnName())
}

func TestRawExpressionImpl_ToSQL(t *testing.T) {
	tests := []struct {
		name         string
		sql          string
		args         []any
		alias        string
		dialect      Dialect
		expected     string
		expectedArgs []any
	}{
		{
			name:         "raw SQL without alias",
			sql:          "COUNT(*)",
			args:         []any{},
			alias:        "",
			dialect:      Postgres,
			expected:     "COUNT(*)",
			expectedArgs: []any{},
		},
		{
			name:         "raw SQL with alias",
			sql:          "COUNT(*)",
			args:         []any{},
			alias:        "total",
			dialect:      Postgres,
			expected:     `COUNT(*) AS "total"`,
			expectedArgs: []any{},
		},
		{
			name:         "raw SQL with args",
			sql:          "LOWER(?)",
			args:         []any{"HELLO"},
			alias:        "lower_text",
			dialect:      MySQL,
			expected:     "LOWER(?) AS `lower_text`",
			expectedArgs: []any{"HELLO"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr := &RawExpressionImpl{SQL: tt.sql, Args: tt.args, Alias: tt.alias}
			argIndex := 0
			sql, args := expr.ToSQL(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			assert.Equal(t, tt.expectedArgs, args)
		})
	}
}

func TestRawExpressionImpl_As(t *testing.T) {
	expr := &RawExpressionImpl{SQL: "COUNT(*)", Args: []any{}}
	newExpr := expr.As("total")

	assert.IsType(t, &RawExpressionImpl{}, newExpr)
	rawExpr := newExpr.(*RawExpressionImpl)
	assert.Equal(t, "COUNT(*)", rawExpr.SQL)
	assert.Equal(t, []any{}, rawExpr.Args)
	assert.Equal(t, "total", rawExpr.Alias)
}

func TestNewTable(t *testing.T) {
	table := NewTable("users")
	assert.IsType(t, &TableImpl{}, table)
	tableImpl := table.(*TableImpl)
	assert.Equal(t, "users", tableImpl.TableName)
	assert.Empty(t, tableImpl.Alias)
}

func TestNewColumn(t *testing.T) {
	col := NewColumn("name")
	assert.IsType(t, &ColumnImpl{}, col)
	colImpl := col.(*ColumnImpl)
	assert.Equal(t, "name", colImpl.Name)
	assert.Empty(t, colImpl.Table)
	assert.Empty(t, colImpl.Alias)
}

func TestRaw(t *testing.T) {
	tests := []struct {
		name         string
		sql          string
		args         []any
		expected     string
		expectedArgs []any
	}{
		{
			name:         "raw SQL without args",
			sql:          "COUNT(*)",
			args:         []any{},
			expected:     "COUNT(*)",
			expectedArgs: []any{},
		},
		{
			name:         "raw SQL with args",
			sql:          "LOWER(?)",
			args:         []any{"HELLO"},
			expected:     "LOWER(?)",
			expectedArgs: []any{"HELLO"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr := Raw(tt.sql, tt.args...)
			assert.IsType(t, &RawExpressionImpl{}, expr)
			rawExpr := expr.(*RawExpressionImpl)
			assert.Equal(t, tt.expected, rawExpr.SQL)
			assert.Equal(t, tt.expectedArgs, rawExpr.Args)
		})
	}
}

func TestToExpression(t *testing.T) {
	tests := []struct {
		name         string
		input        any
		expectedType string
	}{
		{
			name:         "string column",
			input:        "name",
			expectedType: "*ColumnImpl",
		},
		{
			name:         "wildcard",
			input:        "*",
			expectedType: "*RawExpressionImpl",
		},
		{
			name:         "integer",
			input:        42,
			expectedType: "*RawExpressionImpl",
		},
		{
			name:         "float",
			input:        3.14,
			expectedType: "*RawExpressionImpl",
		},
		{
			name:         "boolean",
			input:        true,
			expectedType: "*RawExpressionImpl",
		},
		{
			name:         "existing column",
			input:        &ColumnImpl{Name: "name"},
			expectedType: "*ColumnImpl",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr := ToExpression(tt.input)
			assert.NotNil(t, expr)

			argIndex := 0
			sql, _ := expr.ToSQL(Postgres, &argIndex)
			assert.NotEmpty(t, sql)
		})
	}
}
