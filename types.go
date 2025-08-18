package goquery

import "fmt"

type TableImpl struct {
	TableName string
	Alias     string
}

func (t *TableImpl) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	result := dialect.QuoteIdentifier(t.TableName)
	if t.Alias != "" {
		result = fmt.Sprintf("%s AS %s", result, dialect.QuoteIdentifier(t.Alias))
	}
	return result, nil
}

func (t *TableImpl) As(alias string) Table {
	return &TableImpl{
		TableName: t.TableName,
		Alias:     alias,
	}
}

func (t *TableImpl) Col(name string) Column {
	tableName := t.TableName
	if t.Alias != "" {
		tableName = t.Alias
	}
	return &ColumnImpl{
		Name:  name,
		Table: tableName,
	}
}

func (t *TableImpl) GetTableName() string {
	return t.TableName
}

func (t *TableImpl) GetAlias() string {
	return t.Alias
}

type ColumnImpl struct {
	Name  string
	Table string
	Alias string
}

func (c *ColumnImpl) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	result := dialect.QuoteIdentifier(c.Name)

	if c.Table != "" {
		result = fmt.Sprintf("%s.%s", dialect.QuoteIdentifier(c.Table), result)
	}

	if c.Alias != "" {
		result = fmt.Sprintf("%s AS %s", result, dialect.QuoteIdentifier(c.Alias))
	}

	return result, nil
}

func (c *ColumnImpl) As(alias string) Expression {
	return &ColumnImpl{
		Name:  c.Name,
		Table: c.Table,
		Alias: alias,
	}
}

func (c *ColumnImpl) GetTableAlias() string {
	return c.Table
}

func (c *ColumnImpl) GetColumnName() string {
	return c.Name
}

type RawExpressionImpl struct {
	SQL   string
	Args  []any
	Alias string
}

func (r *RawExpressionImpl) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	result := r.SQL

	if r.Alias != "" {
		result = fmt.Sprintf("%s AS %s", result, dialect.QuoteIdentifier(r.Alias))
	}

	*argIndex += len(r.Args)
	return result, r.Args
}

func (r *RawExpressionImpl) As(alias string) Expression {
	return &RawExpressionImpl{
		SQL:   r.SQL,
		Args:  r.Args,
		Alias: alias,
	}
}

func NewTable(name string) Table {
	return &TableImpl{TableName: name}
}

func NewColumn(name string) Column {
	return &ColumnImpl{Name: name}
}

func Raw(sql string, args ...any) Expression {
	return &RawExpressionImpl{SQL: sql, Args: args}
}

func ToExpression(value any) Expression {
	switch v := value.(type) {
	case *ColumnImpl:
		return v
	case Column:
		return v
	case Expression:
		return v
	case string:
		if v == "*" {
			return Raw(v)
		}
		return NewColumn(v)
	case int, int64, float64, bool:
		return Raw("?", v)
	default:
		return Raw(fmt.Sprintf("%v", v))
	}
}
