package goquery

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

type InsertQueryImpl struct {
	qb         *QueryBuilderImpl
	table      any
	columns    []string
	values     [][]any
	onConflict *OnConflictClause
	returning  []Expression
}

type OnConflictClause struct {
	Columns    []string
	Action     string // DO NOTHING, DO UPDATE
	UpdateSets map[string]any
	Where      Condition
}

func (iq *InsertQueryImpl) Values(values any) InsertQuery {
	switch v := values.(type) {
	case map[string]any:
		if len(v) == 0 {
			return iq
		}

		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}

		if iq.qb.dialect.ShouldSortKeys() {
			sort.Strings(keys)
		}

		if len(iq.columns) == 0 {
			iq.columns = keys
		}

		row := make([]any, len(iq.columns))
		for i, col := range iq.columns {
			row[i] = v[col]
		}

		iq.values = append(iq.values, row)
	case []any:
		if len(iq.columns) == 0 {
			panic("columns must be set before using Values with slice")
		}
		if len(v) != len(iq.columns) {
			panic(fmt.Sprintf("values count (%d) doesn't match columns count (%d)", len(v), len(iq.columns)))
		}
		iq.values = append(iq.values, v)
	default:
		if mapValues, err := StructToMap(v); err == nil {
			keys := make([]string, 0, len(mapValues))
			for key := range mapValues {
				keys = append(keys, key)
			}

			if iq.qb.dialect.ShouldSortKeys() {
				sort.Strings(keys)
			}

			if len(iq.columns) == 0 {
				iq.columns = keys
			}

			row := make([]any, len(iq.columns))
			for i, col := range iq.columns {
				row[i] = mapValues[col]
			}

			iq.values = append(iq.values, row)
		} else {
			panic(fmt.Sprintf("unsupported values type: %T", values))
		}
	}

	return iq
}

func (iq *InsertQueryImpl) Columns(columns ...string) InsertQuery {
	cols := make([]string, len(columns))
	copy(cols, columns)

	if iq.qb.dialect.ShouldSortKeys() {
		sort.Strings(cols)
	}

	iq.columns = cols
	return iq
}

func (iq *InsertQueryImpl) OnConflict(clause string) InsertQuery {
	iq.onConflict = &OnConflictClause{Action: clause}
	return iq
}

func (iq *InsertQueryImpl) Returning(columns ...any) InsertQuery {
	for _, col := range columns {
		iq.returning = append(iq.returning, ToExpression(col))
	}
	return iq
}

func (iq *InsertQueryImpl) Build() (string, []any) {
	argIndex := 0
	return iq.ToSQL(iq.qb.dialect, &argIndex)
}

func (iq *InsertQueryImpl) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	var parts []string
	var args []any

	tableName := ""
	switch t := iq.table.(type) {
	case string:
		tableName = dialect.QuoteIdentifier(t)
	case Table:
		tableSQL, tableArgs := t.ToSQL(dialect, argIndex)
		tableName = tableSQL
		args = append(args, tableArgs...)
	default:
		panic(fmt.Sprintf("unsupported table type: %T", iq.table))
	}

	parts = append(parts, fmt.Sprintf("INSERT INTO %s", tableName))

	if len(iq.columns) > 0 {
		quotedCols := make([]string, len(iq.columns))
		for i, col := range iq.columns {
			quotedCols[i] = dialect.QuoteIdentifier(col)
		}
		parts = append(parts, fmt.Sprintf("(%s)", strings.Join(quotedCols, ", ")))
	}

	if len(iq.values) > 0 {
		valueParts := make([]string, len(iq.values))
		for i, row := range iq.values {
			placeholders := make([]string, len(row))
			for j, val := range row {
				*argIndex++
				placeholders[j] = dialect.Placeholder(*argIndex)
				args = append(args, val)
			}
			valueParts[i] = fmt.Sprintf("(%s)", strings.Join(placeholders, ", "))
		}
		parts = append(parts, fmt.Sprintf("VALUES %s", strings.Join(valueParts, ", ")))
	}

	if iq.onConflict != nil && dialect.SupportsUpsert() {
		parts = append(parts, fmt.Sprintf("ON CONFLICT %s", iq.onConflict.Action))
	}

	if len(iq.returning) > 0 && dialect.SupportsReturning() {
		returningParts := make([]string, len(iq.returning))
		for i, col := range iq.returning {
			colSQL, colArgs := col.ToSQL(dialect, argIndex)
			returningParts[i] = colSQL
			args = append(args, colArgs...)
		}
		parts = append(parts, fmt.Sprintf("RETURNING %s", strings.Join(returningParts, ", ")))
	}

	return strings.Join(parts, " "), args
}

func (iq *InsertQueryImpl) Exec(ctx context.Context) (Result, error) {
	sql, args := iq.Build()
	return iq.qb.executor.ExecContext(ctx, sql, args...)
}

func (iq *InsertQueryImpl) Scan(ctx context.Context, dest any) error {
	sql, args := iq.Build()

	switch d := dest.(type) {
	case []any:
		row := iq.qb.executor.QueryRowContext(ctx, sql, args...)
		return row.Scan(d...)
	case *[]any:
		row := iq.qb.executor.QueryRowContext(ctx, sql, args...)
		return row.Scan(*d...)
	default:
		rows, err := iq.qb.executor.QueryContext(ctx, sql, args...)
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
