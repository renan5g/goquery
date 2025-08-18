package goquery

import (
	"context"
	"fmt"
)

type RawQueryImpl struct {
	qb   *QueryBuilderImpl
	sql  string
	args []any
}

func (rq *RawQueryImpl) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	*argIndex += len(rq.args)
	return rq.sql, rq.args
}

func (rq *RawQueryImpl) As(alias string) Expression {
	return Raw(rq.sql, rq.args...).As(alias)
}

func (rq *RawQueryImpl) Build() (string, []any) {
	argIndex := 0
	return rq.ToSQL(rq.qb.dialect, &argIndex)
}

func (rq *RawQueryImpl) Exec(ctx context.Context) (Result, error) {
	sql, args := rq.Build()
	return rq.qb.executor.ExecContext(ctx, sql, args...)
}

func (rq *RawQueryImpl) Query(ctx context.Context) (Rows, error) {
	sql, args := rq.Build()
	return rq.qb.executor.QueryContext(ctx, sql, args...)
}

func (rq *RawQueryImpl) QueryRow(ctx context.Context) Row {
	sql, args := rq.Build()
	return rq.qb.executor.QueryRowContext(ctx, sql, args...)
}

func (rq *RawQueryImpl) Scan(ctx context.Context, dest any) error {
	switch d := dest.(type) {
	case []any:
		row := rq.QueryRow(ctx)
		return row.Scan(d...)
	case *[]any:
		row := rq.QueryRow(ctx)
		return row.Scan(*d...)
	default:
		rows, err := rq.Query(ctx)
		if err != nil {
			return err
		}
		defer rows.Close()

		if !rows.Next() {
			return fmt.Errorf("no rows found")
		}

		return ScanIntoSlice(rows, d)
	}
}
