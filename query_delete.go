package goquery

import (
	"context"
	"fmt"
	"strings"
)

// DeleteQueryImpl implements the DeleteQuery interface
type DeleteQueryImpl struct {
	qb        *QueryBuilderImpl
	fromTable Table
	whereCond Condition
	returning []Expression
}

// From specifies the table to delete from
func (dq *DeleteQueryImpl) From(table any) DeleteQuery {
	switch t := table.(type) {
	case Table:
		dq.fromTable = t
	case string:
		dq.fromTable = NewTable(t)
	default:
		panic(fmt.Sprintf("unsupported table type: %T", table))
	}
	return dq
}

func (dq *DeleteQueryImpl) Where(conditions ...Condition) DeleteQuery {
	if len(conditions) == 0 {
		return dq
	}

	if dq.whereCond != nil {
		if len(conditions) == 1 {
			dq.whereCond = And(dq.whereCond, conditions[0])
		} else {
			allConditions := append([]Condition{dq.whereCond}, conditions...)
			dq.whereCond = And(allConditions...)
		}
	} else {
		if len(conditions) == 1 {
			dq.whereCond = conditions[0]
		} else {
			dq.whereCond = And(conditions...)
		}
	}
	return dq
}

func (dq *DeleteQueryImpl) Returning(columns ...any) DeleteQuery {
	for _, col := range columns {
		dq.returning = append(dq.returning, ToExpression(col))
	}
	return dq
}

func (dq *DeleteQueryImpl) Build() (string, []any) {
	argIndex := 0
	return dq.ToSQL(dq.qb.dialect, &argIndex)
}

func (dq *DeleteQueryImpl) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	var parts []string
	var args []any

	parts = append(parts, "DELETE")

	if dq.fromTable != nil {
		fromSQL, fromArgs := dq.fromTable.ToSQL(dialect, argIndex)
		parts = append(parts, fmt.Sprintf("FROM %s", fromSQL))
		args = append(args, fromArgs...)
	}

	if dq.whereCond != nil {
		whereSQL, whereArgs := dq.whereCond.Build(dialect, argIndex)
		parts = append(parts, fmt.Sprintf("WHERE %s", whereSQL))
		args = append(args, whereArgs...)
	}

	if len(dq.returning) > 0 && dialect.SupportsReturning() {
		returningParts := make([]string, len(dq.returning))
		for i, col := range dq.returning {
			colSQL, colArgs := col.ToSQL(dialect, argIndex)
			returningParts[i] = colSQL
			args = append(args, colArgs...)
		}
		parts = append(parts, fmt.Sprintf("RETURNING %s", strings.Join(returningParts, ", ")))
	}

	return strings.Join(parts, " "), args
}

func (dq *DeleteQueryImpl) Exec(ctx context.Context) (Result, error) {
	sql, args := dq.Build()
	return dq.qb.executor.ExecContext(ctx, sql, args...)
}

func (dq *DeleteQueryImpl) Scan(ctx context.Context, dest any) error {
	sql, args := dq.Build()

	switch d := dest.(type) {
	case []any:
		row := dq.qb.executor.QueryRowContext(ctx, sql, args...)
		return row.Scan(d...)
	case *[]any:
		row := dq.qb.executor.QueryRowContext(ctx, sql, args...)
		return row.Scan(*d...)
	default:
		rows, err := dq.qb.executor.QueryContext(ctx, sql, args...)
		if err != nil {
			return err
		}
		defer rows.Close()

		if !rows.Next() {
			return fmt.Errorf("no rows returned")
		}

		return ScanIntoSlice(rows, d)
	}
}
