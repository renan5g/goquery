package goquery

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

type UpdateQueryImpl struct {
	qb        *QueryBuilderImpl
	table     any
	sets      map[string]any
	whereCond Condition
	returning []Expression
}

func (uq *UpdateQueryImpl) Set(column any, value any) UpdateQuery {
	if uq.sets == nil {
		uq.sets = make(map[string]any)
	}

	var columnName string
	switch col := column.(type) {
	case string:
		columnName = col
	case Column:
		columnName = col.GetColumnName()
	default:
		panic(fmt.Sprintf("unsupported column type: %T", column))
	}

	uq.sets[columnName] = value
	return uq
}

func (uq *UpdateQueryImpl) Values(values any) UpdateQuery {
	if uq.sets == nil {
		uq.sets = make(map[string]any)
	}

	switch v := values.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}

		if uq.qb.dialect.ShouldSortKeys() {
			sort.Strings(keys)
		}

		for _, key := range keys {
			uq.sets[key] = v[key]
		}
	case []any:
		for i := 0; i < len(v); i += 2 {
			if i+1 < len(v) {
				var columnName string
				switch col := v[i].(type) {
				case string:
					columnName = col
				case Column:
					columnName = col.GetColumnName()
				default:
					panic(fmt.Sprintf("unsupported column type: %T", v[i]))
				}
				uq.sets[columnName] = v[i+1]
			}
		}
	default:
		if mapValues, err := StructToMap(v); err == nil {
			keys := make([]string, 0, len(mapValues))
			for key := range mapValues {
				keys = append(keys, key)
			}

			if uq.qb.dialect.ShouldSortKeys() {
				sort.Strings(keys)
			}

			for _, key := range keys {
				uq.sets[key] = mapValues[key]
			}
		} else {
			panic(fmt.Sprintf("unsupported values type: %T", values))
		}
	}

	return uq
}

func (uq *UpdateQueryImpl) Where(conditions ...Condition) UpdateQuery {
	if len(conditions) == 0 {
		return uq
	}

	if uq.whereCond != nil {
		if len(conditions) == 1 {
			uq.whereCond = And(uq.whereCond, conditions[0])
		} else {
			allConditions := append([]Condition{uq.whereCond}, conditions...)
			uq.whereCond = And(allConditions...)
		}
	} else {
		if len(conditions) == 1 {
			uq.whereCond = conditions[0]
		} else {
			uq.whereCond = And(conditions...)
		}
	}
	return uq
}

func (uq *UpdateQueryImpl) Returning(columns ...any) UpdateQuery {
	for _, col := range columns {
		uq.returning = append(uq.returning, ToExpression(col))
	}
	return uq
}

func (uq *UpdateQueryImpl) Build() (string, []any) {
	argIndex := 0
	return uq.ToSQL(uq.qb.dialect, &argIndex)
}

func (uq *UpdateQueryImpl) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	var parts []string
	var args []any

	tableName := ""
	switch t := uq.table.(type) {
	case string:
		tableName = dialect.QuoteIdentifier(t)
	case Table:
		tableSQL, tableArgs := t.ToSQL(dialect, argIndex)
		tableName = tableSQL
		args = append(args, tableArgs...)
	default:
		panic(fmt.Sprintf("unsupported table type: %T", uq.table))
	}

	parts = append(parts, fmt.Sprintf("UPDATE %s", tableName))

	if len(uq.sets) > 0 {
		sortedKeys := make([]string, 0, len(uq.sets))
		for key := range uq.sets {
			sortedKeys = append(sortedKeys, key)
		}
		sort.Strings(sortedKeys)

		setParts := make([]string, 0, len(uq.sets))
		for _, key := range sortedKeys {
			*argIndex++
			setParts = append(setParts, fmt.Sprintf("%s = %s", dialect.QuoteIdentifier(key), dialect.Placeholder(*argIndex)))
			args = append(args, uq.sets[key])
		}
		parts = append(parts, fmt.Sprintf("SET %s", strings.Join(setParts, ", ")))
	}

	if uq.whereCond != nil {
		whereSQL, whereArgs := uq.whereCond.Build(dialect, argIndex)
		parts = append(parts, fmt.Sprintf("WHERE %s", whereSQL))
		args = append(args, whereArgs...)
	}

	if len(uq.returning) > 0 && dialect.SupportsReturning() {
		returningParts := make([]string, len(uq.returning))
		for i, col := range uq.returning {
			colSQL, colArgs := col.ToSQL(dialect, argIndex)
			returningParts[i] = colSQL
			args = append(args, colArgs...)
		}
		parts = append(parts, fmt.Sprintf("RETURNING %s", strings.Join(returningParts, ", ")))
	}

	return strings.Join(parts, " "), args
}

func (uq *UpdateQueryImpl) Exec(ctx context.Context) (Result, error) {
	sql, args := uq.Build()
	return uq.qb.executor.ExecContext(ctx, sql, args...)
}

func (uq *UpdateQueryImpl) Scan(ctx context.Context, dest any) error {
	sql, args := uq.Build()
	switch d := dest.(type) {
	case []any:
		row := uq.qb.executor.QueryRowContext(ctx, sql, args...)
		return row.Scan(d...)
	case *[]any:
		row := uq.qb.executor.QueryRowContext(ctx, sql, args...)
		return row.Scan(*d...)
	default:
		rows, err := uq.qb.executor.QueryContext(ctx, sql, args...)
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
