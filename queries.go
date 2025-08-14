package goquery

import (
	"context"
	"fmt"
	"strings"
)

// InsertQueryImpl implements the InsertQuery interface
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

// Values sets the values to insert
func (iq *InsertQueryImpl) Values(values map[string]any) InsertQuery {
	if len(iq.columns) == 0 {
		for col := range values {
			iq.columns = append(iq.columns, col)
		}
	}

	row := make([]any, len(iq.columns))
	for i, col := range iq.columns {
		row[i] = values[col]
	}

	iq.values = append(iq.values, row)
	return iq
}

// ValuesFromStruct sets values from a struct
func (iq *InsertQueryImpl) ValuesFromStruct(s any) InsertQuery {
	values, err := StructToMap(s)
	if err != nil {
		panic(fmt.Sprintf("failed to convert struct to map: %v", err))
	}
	return iq.Values(values)
}

// ValuesRow sets a single row of values
func (iq *InsertQueryImpl) ValuesRow(values ...any) InsertQuery {
	iq.values = append(iq.values, values)
	return iq
}

// Columns sets the column names explicitly
func (iq *InsertQueryImpl) Columns(columns ...string) InsertQuery {
	iq.columns = columns
	return iq
}

// OnConflict sets conflict resolution clause
func (iq *InsertQueryImpl) OnConflict(clause string) InsertQuery {
	iq.onConflict = &OnConflictClause{
		Action: clause,
	}
	return iq
}

// Returning adds RETURNING clause
func (iq *InsertQueryImpl) Returning(columns ...any) InsertQuery {
	for _, expr := range columns {
		iq.returning = append(iq.returning, ToExpression(expr))
	}
	return iq
}

// Build generates the SQL query and arguments
func (iq *InsertQueryImpl) Build() (string, []any) {
	var parts []string
	var args []any

	// INSERT INTO
	var tableName string
	switch t := iq.table.(type) {
	case Table:
		tableName = t.GetTableName()
	case string:
		tableName = t
	default:
		panic(fmt.Sprintf("unsupported table type: %T", iq.table))
	}

	parts = append(parts, fmt.Sprintf("INSERT INTO %s", iq.qb.dialect.QuoteIdentifier(tableName)))

	// Columns
	if len(iq.columns) > 0 {
		quotedCols := make([]string, len(iq.columns))
		for i, col := range iq.columns {
			quotedCols[i] = iq.qb.dialect.QuoteIdentifier(col)
		}
		parts = append(parts, fmt.Sprintf("(%s)", strings.Join(quotedCols, ", ")))
	}

	// VALUES
	argIndex := 0
	if len(iq.values) > 0 {
		valueParts := make([]string, len(iq.values))
		for i, row := range iq.values {
			placeholders := make([]string, len(row))
			for j, value := range row {
				placeholders[j] = iq.qb.dialect.Placeholder(argIndex)
				argIndex++
				args = append(args, value)
			}
			valueParts[i] = fmt.Sprintf("(%s)", strings.Join(placeholders, ", "))
		}
		parts = append(parts, fmt.Sprintf("VALUES %s", strings.Join(valueParts, ", ")))
	}

	// RETURNING
	if len(iq.returning) > 0 && iq.qb.dialect.SupportsReturning() {
		returningParts := make([]string, len(iq.returning))
		for i, expr := range iq.returning {
			exprSQL, exprArgs := expr.ToSQL(iq.qb.dialect, &argIndex)
			returningParts[i] = exprSQL
			args = append(args, exprArgs...)
		}
		parts = append(parts, fmt.Sprintf("RETURNING %s", strings.Join(returningParts, ", ")))
	}

	return strings.Join(parts, " "), args
}

// Exec executes the INSERT query
func (iq *InsertQueryImpl) Exec(ctx context.Context) (Result, error) {
	sql, args := iq.Build()
	return iq.qb.executor.ExecContext(ctx, sql, args...)
}

// Query executes the INSERT query and returns rows (for RETURNING clauses)
func (iq *InsertQueryImpl) Query(ctx context.Context) (Rows, error) {
	sql, args := iq.Build()
	return iq.qb.executor.QueryContext(ctx, sql, args...)
}

// QueryRow executes the INSERT query and returns a single row (for RETURNING clauses)
func (iq *InsertQueryImpl) QueryRow(ctx context.Context) Row {
	sql, args := iq.Build()
	return iq.qb.executor.QueryRowContext(ctx, sql, args...)
}

// Scan scans result into dest
func (iq *InsertQueryImpl) Scan(ctx context.Context, dest ...any) error {
	row := iq.QueryRow(ctx)
	return row.Scan(dest...)
}

// ScanOne scans a single result into dest (for RETURNING clauses)
func (iq *InsertQueryImpl) ScanOne(ctx context.Context, dest any) error {
	row := iq.QueryRow(ctx)
	return row.Scan(dest)
}

// ScanInto scans all results into dest (for RETURNING clauses)
func (iq *InsertQueryImpl) ScanInto(ctx context.Context, dest any) error {
	rows, err := iq.Query(ctx)
	if err != nil {
		return err
	}
	defer rows.Close()

	return ScanIntoSlice(rows, dest)
}

// UpdateQueryImpl implements the UpdateQuery interface
type UpdateQueryImpl struct {
	qb        *QueryBuilderImpl
	table     any
	sets      map[string]any
	whereCond Condition
	returning []Expression
}

// Set adds a column = value assignment
func (uq *UpdateQueryImpl) Set(column any, value any) UpdateQuery {
	columnName := ""
	switch col := column.(type) {
	case string:
		columnName = col
	case Column:
		columnName = col.GetColumnName()
	default:
		panic(fmt.Sprintf("unsupported column type: %T", column))
	}
	if uq.sets == nil {
		uq.sets = make(map[string]any)
	}
	uq.sets[columnName] = value
	return uq
}

// SetMap adds multiple column = value assignments from a map
func (uq *UpdateQueryImpl) SetMap(updates map[string]any) UpdateQuery {
	if uq.sets == nil {
		uq.sets = make(map[string]any)
	}
	for col, val := range updates {
		uq.sets[col] = val
	}
	return uq
}

// SetFromStruct sets values from a struct
func (uq *UpdateQueryImpl) SetFromStruct(s any) UpdateQuery {
	values, err := StructToMap(s)
	if err != nil {
		panic(fmt.Sprintf("failed to convert struct to map: %v", err))
	}
	return uq.SetMap(values)
}

// Where adds WHERE conditions
func (uq *UpdateQueryImpl) Where(conditions ...Condition) UpdateQuery {
	for _, condition := range conditions {
		if uq.whereCond == nil {
			uq.whereCond = condition
		} else {
			uq.whereCond = And(uq.whereCond, condition)
		}
	}
	return uq
}

// Returning adds RETURNING clause
func (uq *UpdateQueryImpl) Returning(columns ...any) UpdateQuery {
	for _, expr := range columns {
		uq.returning = append(uq.returning, ToExpression(expr))
	}
	return uq
}

// Build generates the SQL query and arguments
func (uq *UpdateQueryImpl) Build() (string, []any) {
	var parts []string
	var args []any

	// UPDATE
	var tableName string
	switch t := uq.table.(type) {
	case Table:
		tableName = t.GetTableName()
	case string:
		tableName = t
	default:
		panic(fmt.Sprintf("unsupported table type: %T", uq.table))
	}

	parts = append(parts, fmt.Sprintf("UPDATE %s", uq.qb.dialect.QuoteIdentifier(tableName)))

	// SET
	if len(uq.sets) > 0 {
		setParts := make([]string, 0, len(uq.sets))
		argIndex := 0
		for col, value := range uq.sets {
			placeholder := uq.qb.dialect.Placeholder(argIndex)
			argIndex++
			setParts = append(setParts, fmt.Sprintf("%s = %s", uq.qb.dialect.QuoteIdentifier(col), placeholder))
			args = append(args, value)
		}
		parts = append(parts, fmt.Sprintf("SET %s", strings.Join(setParts, ", ")))
	}

	// WHERE
	if uq.whereCond != nil {
		argIndex := len(args)
		whereSQL, whereArgs := uq.whereCond.Build(uq.qb.dialect, &argIndex)
		parts = append(parts, fmt.Sprintf("WHERE %s", whereSQL))
		args = append(args, whereArgs...)
	}

	// RETURNING
	if len(uq.returning) > 0 && uq.qb.dialect.SupportsReturning() {
		returningParts := make([]string, len(uq.returning))
		argIndex := len(args)
		for i, expr := range uq.returning {
			exprSQL, exprArgs := expr.ToSQL(uq.qb.dialect, &argIndex)
			returningParts[i] = exprSQL
			args = append(args, exprArgs...)
		}
		parts = append(parts, fmt.Sprintf("RETURNING %s", strings.Join(returningParts, ", ")))
	}

	return strings.Join(parts, " "), args
}

// Exec executes the UPDATE query
func (uq *UpdateQueryImpl) Exec(ctx context.Context) (Result, error) {
	sql, args := uq.Build()
	return uq.qb.executor.ExecContext(ctx, sql, args...)
}

// Query executes the UPDATE query and returns rows (for RETURNING clauses)
func (uq *UpdateQueryImpl) Query(ctx context.Context) (Rows, error) {
	sql, args := uq.Build()
	return uq.qb.executor.QueryContext(ctx, sql, args...)
}

// QueryRow executes the UPDATE query and returns a single row (for RETURNING clauses)
func (uq *UpdateQueryImpl) QueryRow(ctx context.Context) Row {
	sql, args := uq.Build()
	return uq.qb.executor.QueryRowContext(ctx, sql, args...)
}

// Scan scans result into dest
func (uq *UpdateQueryImpl) Scan(ctx context.Context, dest ...any) error {
	row := uq.QueryRow(ctx)
	return row.Scan(dest...)
}

// ScanOne scans a single result into dest (for RETURNING clauses)
func (uq *UpdateQueryImpl) ScanOne(ctx context.Context, dest any) error {
	row := uq.QueryRow(ctx)
	return row.Scan(dest)
}

// ScanInto scans all results into dest (for RETURNING clauses)
func (uq *UpdateQueryImpl) ScanInto(ctx context.Context, dest any) error {
	rows, err := uq.Query(ctx)
	if err != nil {
		return err
	}
	defer rows.Close()

	return ScanIntoSlice(rows, dest)
}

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

// Where adds WHERE conditions
func (dq *DeleteQueryImpl) Where(conditions ...Condition) DeleteQuery {
	for _, condition := range conditions {
		if dq.whereCond == nil {
			dq.whereCond = condition
		} else {
			dq.whereCond = And(dq.whereCond, condition)
		}
	}
	return dq
}

// Returning adds RETURNING clause
func (dq *DeleteQueryImpl) Returning(columns ...any) DeleteQuery {
	for _, expr := range columns {
		dq.returning = append(dq.returning, ToExpression(expr))
	}
	return dq
}

// Build generates the SQL query and arguments
func (dq *DeleteQueryImpl) Build() (string, []any) {
	var parts []string
	var args []any

	// DELETE
	parts = append(parts, "DELETE")

	// FROM
	if dq.fromTable != nil {
		argIndex := 0
		fromSQL, fromArgs := dq.fromTable.ToSQL(dq.qb.dialect, &argIndex)
		parts = append(parts, fmt.Sprintf("FROM %s", fromSQL))
		args = append(args, fromArgs...)
	}

	// WHERE
	if dq.whereCond != nil {
		argIndex := len(args)
		whereSQL, whereArgs := dq.whereCond.Build(dq.qb.dialect, &argIndex)
		parts = append(parts, fmt.Sprintf("WHERE %s", whereSQL))
		args = append(args, whereArgs...)
	}

	// RETURNING
	if len(dq.returning) > 0 && dq.qb.dialect.SupportsReturning() {
		returningParts := make([]string, len(dq.returning))
		argIndex := len(args)
		for i, expr := range dq.returning {
			exprSQL, exprArgs := expr.ToSQL(dq.qb.dialect, &argIndex)
			returningParts[i] = exprSQL
			args = append(args, exprArgs...)
		}
		parts = append(parts, fmt.Sprintf("RETURNING %s", strings.Join(returningParts, ", ")))
	}

	return strings.Join(parts, " "), args
}

// Exec executes the DELETE query
func (dq *DeleteQueryImpl) Exec(ctx context.Context) (Result, error) {
	sql, args := dq.Build()
	return dq.qb.executor.ExecContext(ctx, sql, args...)
}

// Query executes the DELETE query and returns rows (for RETURNING clauses)
func (dq *DeleteQueryImpl) Query(ctx context.Context) (Rows, error) {
	sql, args := dq.Build()
	return dq.qb.executor.QueryContext(ctx, sql, args...)
}

// QueryRow executes the DELETE query and returns a single row (for RETURNING clauses)
func (dq *DeleteQueryImpl) QueryRow(ctx context.Context) Row {
	sql, args := dq.Build()
	return dq.qb.executor.QueryRowContext(ctx, sql, args...)
}

// Scan scans result into dest
func (dq *DeleteQueryImpl) Scan(ctx context.Context, dest ...any) error {
	row := dq.QueryRow(ctx)
	return row.Scan(dest...)
}

// ScanOne scans a single result into dest (for RETURNING clauses)
func (dq *DeleteQueryImpl) ScanOne(ctx context.Context, dest any) error {
	row := dq.QueryRow(ctx)
	return row.Scan(dest)
}

// ScanInto scans all results into dest (for RETURNING clauses)
func (dq *DeleteQueryImpl) ScanInto(ctx context.Context, dest any) error {
	rows, err := dq.Query(ctx)
	if err != nil {
		return err
	}
	defer rows.Close()

	return ScanIntoSlice(rows, dest)
}
