package goquery

import (
	"context"
	"database/sql/driver"
)

type Executor interface {
	QueryContext(ctx context.Context, query string, args ...any) (Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) Row
	ExecContext(ctx context.Context, query string, args ...any) (Result, error)
}

type Result interface {
	LastInsertId() (int64, error)
	RowsAffected() (int64, error)
}

type Rows interface {
	Next() bool
	Scan(dest ...any) error
	Close() error
	Columns() ([]string, error)
	Err() error
}

type Row interface {
	Scan(dest ...any) error
}

type Dialect interface {
	Name() string
	QuoteIdentifier(name string) string
	Placeholder(index int) string
	SupportsReturning() bool
	SupportsUpsert() bool
	LimitClause(limit, offset int) string
}

type Expression interface {
	ToSQL(dialect Dialect, argIndex *int) (string, []any)
	As(alias string) Expression
}

type Condition interface {
	Build(dialect Dialect, argIndex *int) (string, []any)
}

type Table interface {
	ToSQL(dialect Dialect, argIndex *int) (string, []any)
	As(alias string) Table
	Col(name string) Column
	GetTableName() string
	GetAlias() string
}

type Column interface {
	Expression
	GetTableAlias() string
	GetColumnName() string
}

type QueryBuilder interface {
	Select(columns ...any) SelectQuery
	Insert(table any) InsertQuery
	Update(table any) UpdateQuery
	Delete() DeleteQuery
	Raw(sql string, args ...any) RawQuery
	With(name string, query SelectQuery) SelectQuery
	Table(name string) Table
}

type SelectQuery interface {
	Expression
	From(table any) SelectQuery
	Join(table any, condition string, alias ...string) SelectQuery
	LeftJoin(table any, condition string, alias ...string) SelectQuery
	RightJoin(table any, condition string, alias ...string) SelectQuery
	InnerJoin(table any, condition string, alias ...string) SelectQuery
	FullJoin(table any, condition string, alias ...string) SelectQuery
	Where(conditions ...Condition) SelectQuery
	GroupBy(columns ...any) SelectQuery
	Having(conditions ...Condition) SelectQuery
	OrderBy(column any, desc ...bool) SelectQuery
	Limit(limit int) SelectQuery
	Offset(offset int) SelectQuery
	Union(query SelectQuery) SelectQuery
	UnionAll(query SelectQuery) SelectQuery
	Clone() SelectQuery
	Build() (string, []any)
	Query(ctx context.Context) (Rows, error)
	QueryRow(ctx context.Context) Row
	Scan(ctx context.Context, dest ...any) error
	ScanOne(ctx context.Context, dest any) error
	ScanInto(ctx context.Context, dest any) error
	With(name string, query SelectQuery) SelectQuery
}

type InsertQuery interface {
	Values(values map[string]any) InsertQuery
	ValuesFromStruct(s any) InsertQuery
	ValuesRow(values ...any) InsertQuery
	Columns(columns ...string) InsertQuery
	OnConflict(clause string) InsertQuery
	Returning(columns ...any) InsertQuery
	Build() (string, []any)
	Exec(ctx context.Context) (Result, error)
	Scan(ctx context.Context, dest ...any) error
	ScanOne(ctx context.Context, dest any) error
	ScanInto(ctx context.Context, dest any) error
}

type UpdateQuery interface {
	Set(column any, value any) UpdateQuery
	SetMap(values map[string]any) UpdateQuery
	SetFromStruct(s any) UpdateQuery
	Where(conditions ...Condition) UpdateQuery
	Returning(columns ...any) UpdateQuery
	Build() (string, []any)
	Exec(ctx context.Context) (Result, error)
	Scan(ctx context.Context, dest ...any) error
	ScanOne(ctx context.Context, dest any) error
	ScanInto(ctx context.Context, dest any) error
}

type DeleteQuery interface {
	From(table any) DeleteQuery
	Where(conditions ...Condition) DeleteQuery
	Returning(columns ...any) DeleteQuery
	Build() (string, []any)
	Exec(ctx context.Context) (Result, error)
	Scan(ctx context.Context, dest ...any) error
	ScanOne(ctx context.Context, dest any) error
	ScanInto(ctx context.Context, dest any) error
}

type RawQuery interface {
	Expression
	Build() (string, []any)
	Exec(ctx context.Context) (Result, error)
	Query(ctx context.Context) (Rows, error)
	QueryRow(ctx context.Context) Row
	ScanOne(ctx context.Context, dest any) error
	ScanInto(ctx context.Context, dest any) error
}

type Scannable interface {
	Scan(...any) error
}

type Scanner interface {
	Scan(src any) error
}

type Valuer interface {
	Value() (driver.Value, error)
}
