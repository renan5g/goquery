package goquery

import (
	"context"
	"fmt"
	"strings"
)

// QueryBuilderImpl is the main query builder implementation
type QueryBuilderImpl struct {
	executor Executor
	dialect  Dialect
}

// NewQueryBuilder creates a new query builder
func NewQueryBuilder(executor Executor, dialect Dialect) QueryBuilder {
	return &QueryBuilderImpl{
		executor: executor,
		dialect:  dialect,
	}
}

// Table creates a table reference
func (qb *QueryBuilderImpl) Table(name string) Table {
	return NewTable(name)
}

// Select starts a SELECT query
func (qb *QueryBuilderImpl) Select(columns ...any) SelectQuery {
	exprs := make([]Expression, len(columns))
	for i, col := range columns {
		exprs[i] = ToExpression(col)
	}

	return &SelectQueryImpl{
		qb:         qb,
		selectCols: exprs,
	}
}

// Insert starts an INSERT query
func (qb *QueryBuilderImpl) Insert(table any) InsertQuery {
	return &InsertQueryImpl{
		qb:    qb,
		table: table,
	}
}

// Update starts an UPDATE query
func (qb *QueryBuilderImpl) Update(table any) UpdateQuery {
	return &UpdateQueryImpl{
		qb:    qb,
		table: table,
		sets:  make(map[string]any),
	}
}

// Delete starts a DELETE query
func (qb *QueryBuilderImpl) Delete() DeleteQuery {
	return &DeleteQueryImpl{
		qb: qb,
	}
}

// Raw creates a raw SQL query
func (qb *QueryBuilderImpl) Raw(sql string, args ...any) RawQuery {
	return &RawQueryImpl{
		qb:   qb,
		sql:  sql,
		args: args,
	}
}

// With starts a query with CTEs
func (qb *QueryBuilderImpl) With(name string, query SelectQuery) SelectQuery {
	ctes := make(map[string]SelectQuery)
	ctes[name] = query
	return &SelectQueryImpl{
		qb:   qb,
		ctes: ctes,
	}
}

// RawQueryImpl represents a raw SQL query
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
	return rq.sql, rq.args
}

func (rq *RawQueryImpl) Exec(ctx context.Context) (Result, error) {
	return rq.qb.executor.ExecContext(ctx, rq.sql, rq.args...)
}

func (rq *RawQueryImpl) Query(ctx context.Context) (Rows, error) {
	return rq.qb.executor.QueryContext(ctx, rq.sql, rq.args...)
}

func (rq *RawQueryImpl) QueryRow(ctx context.Context) Row {
	return rq.qb.executor.QueryRowContext(ctx, rq.sql, rq.args...)
}

func (rq *RawQueryImpl) ScanOne(ctx context.Context, dest any) error {
	row := rq.QueryRow(ctx)
	return row.Scan(dest)
}

func (rq *RawQueryImpl) ScanInto(ctx context.Context, dest any) error {
	rows, err := rq.Query(ctx)
	if err != nil {
		return err
	}
	defer rows.Close()

	return ScanIntoSlice(rows, dest)
}

// SelectQueryImpl implements the SelectQuery interface
type SelectQueryImpl struct {
	qb         *QueryBuilderImpl
	selectCols []Expression
	fromTable  Table
	joins      []JoinClause
	whereCond  Condition
	groupBy    []Expression
	having     Condition
	orderBy    []OrderByClause
	limitNum   int
	offsetNum  int
	ctes       map[string]SelectQuery
	unions     []UnionClause
}

type UnionClause struct {
	Query SelectQuery
	All   bool // true for UNION ALL, false for UNION
}

type JoinClause struct {
	Type  string // INNER, LEFT, RIGHT, FULL
	Table Table
	On    Condition
}

type OrderByClause struct {
	Expression Expression
	Direction  string // ASC, DESC
}

// From specifies the table to select from
func (sq *SelectQueryImpl) From(table any) SelectQuery {
	switch t := table.(type) {
	case Table:
		sq.fromTable = t
	case string:
		sq.fromTable = NewTable(t)
	case SelectQuery:
		// Subquery as table
		sq.fromTable = &SubqueryTable{Query: t, Alias: ""}
	default:
		panic(fmt.Sprintf("unsupported table type: %T", table))
	}
	return sq
}

// Where adds WHERE conditions
func (sq *SelectQueryImpl) Where(conditions ...Condition) SelectQuery {
	for _, condition := range conditions {
		if sq.whereCond == nil {
			sq.whereCond = condition
		} else {
			sq.whereCond = And(sq.whereCond, condition)
		}
	}
	return sq
}

// Join adds INNER JOIN
func (sq *SelectQueryImpl) Join(table any, condition string, alias ...string) SelectQuery {
	cond := Raw(condition)
	return sq.addJoin("INNER", table, cond)
}

// LeftJoin adds LEFT JOIN
func (sq *SelectQueryImpl) LeftJoin(table any, condition string, alias ...string) SelectQuery {
	cond := Raw(condition)
	return sq.addJoin("LEFT", table, cond)
}

// RightJoin adds RIGHT JOIN
func (sq *SelectQueryImpl) RightJoin(table any, condition string, alias ...string) SelectQuery {
	cond := Raw(condition)
	return sq.addJoin("RIGHT", table, cond)
}

// InnerJoin adds INNER JOIN
func (sq *SelectQueryImpl) InnerJoin(table any, condition string, alias ...string) SelectQuery {
	cond := Raw(condition)
	return sq.addJoin("INNER", table, cond)
}

// FullJoin adds FULL JOIN
func (sq *SelectQueryImpl) FullJoin(table any, condition string, alias ...string) SelectQuery {
	cond := Raw(condition)
	return sq.addJoin("FULL", table, cond)
}

func (sq *SelectQueryImpl) addJoin(joinType string, table any, condition any) SelectQuery {
	var tableRef Table
	switch t := table.(type) {
	case Table:
		tableRef = t
	case string:
		tableRef = NewTable(t)
	case SelectQuery:
		tableRef = &SubqueryTable{Query: t, Alias: ""}
	default:
		panic(fmt.Sprintf("unsupported table type: %T", table))
	}

	var cond Condition
	switch c := condition.(type) {
	case Condition:
		cond = c
	case Expression:
		cond = &ExpressionCondition{Expr: c}
	default:
		panic(fmt.Sprintf("unsupported condition type: %T", condition))
	}

	sq.joins = append(sq.joins, JoinClause{
		Type:  joinType,
		Table: tableRef,
		On:    cond,
	})
	return sq
}

// GroupBy adds GROUP BY clause
func (sq *SelectQueryImpl) GroupBy(exprs ...any) SelectQuery {
	for _, expr := range exprs {
		sq.groupBy = append(sq.groupBy, ToExpression(expr))
	}
	return sq
}

// Having adds HAVING clause
func (sq *SelectQueryImpl) Having(conditions ...Condition) SelectQuery {
	for _, condition := range conditions {
		if sq.having == nil {
			sq.having = condition
		} else {
			sq.having = And(sq.having, condition)
		}
	}
	return sq
}

// OrderBy adds ORDER BY clause
func (sq *SelectQueryImpl) OrderBy(column any, desc ...bool) SelectQuery {
	direction := "ASC"
	if len(desc) > 0 && desc[0] {
		direction = "DESC"
	}
	sq.orderBy = append(sq.orderBy, OrderByClause{
		Expression: ToExpression(column),
		Direction:  direction,
	})
	return sq
}

// Limit adds LIMIT clause
func (sq *SelectQueryImpl) Limit(limit int) SelectQuery {
	sq.limitNum = limit
	return sq
}

// Offset adds OFFSET clause
func (sq *SelectQueryImpl) Offset(offset int) SelectQuery {
	sq.offsetNum = offset
	return sq
}

// Union adds UNION clause
func (sq *SelectQueryImpl) Union(query SelectQuery) SelectQuery {
	sq.unions = append(sq.unions, UnionClause{
		Query: query,
		All:   false,
	})
	return sq
}

// UnionAll adds UNION ALL clause
func (sq *SelectQueryImpl) UnionAll(query SelectQuery) SelectQuery {
	sq.unions = append(sq.unions, UnionClause{
		Query: query,
		All:   true,
	})
	return sq
}

// Clone creates a copy of the SelectQuery
func (sq *SelectQueryImpl) Clone() SelectQuery {
	clone := &SelectQueryImpl{
		qb:         sq.qb,
		selectCols: make([]Expression, len(sq.selectCols)),
		fromTable:  sq.fromTable,
		joins:      make([]JoinClause, len(sq.joins)),
		whereCond:  sq.whereCond,
		groupBy:    make([]Expression, len(sq.groupBy)),
		having:     sq.having,
		orderBy:    make([]OrderByClause, len(sq.orderBy)),
		limitNum:   sq.limitNum,
		offsetNum:  sq.offsetNum,
		unions:     make([]UnionClause, len(sq.unions)),
	}
	copy(clone.selectCols, sq.selectCols)
	copy(clone.joins, sq.joins)
	copy(clone.groupBy, sq.groupBy)
	copy(clone.orderBy, sq.orderBy)
	copy(clone.unions, sq.unions)
	if sq.ctes != nil {
		clone.ctes = make(map[string]SelectQuery)
		for k, v := range sq.ctes {
			clone.ctes[k] = v
		}
	}
	return clone
}

// With adds CTE to this query
func (sq *SelectQueryImpl) With(name string, query SelectQuery) SelectQuery {
	if sq.ctes == nil {
		sq.ctes = make(map[string]SelectQuery)
	}
	sq.ctes[name] = query
	return sq
}

// Build generates the SQL query and arguments
func (sq *SelectQueryImpl) Build() (string, []any) {
	return sq.ToSQL(sq.qb.dialect, new(int))
}

// ToSQL implements Expression interface for subqueries
func (sq *SelectQueryImpl) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	var parts []string
	var args []any

	// CTEs
	if len(sq.ctes) > 0 {
		cteParts := make([]string, 0, len(sq.ctes))
		for name, cteQuery := range sq.ctes {
			cteSQL, cteArgs := cteQuery.ToSQL(dialect, argIndex)
			cteParts = append(cteParts, fmt.Sprintf("%s AS (%s)", dialect.QuoteIdentifier(name), cteSQL))
			args = append(args, cteArgs...)
		}
		parts = append(parts, fmt.Sprintf("WITH %s", strings.Join(cteParts, ", ")))
	}

	// SELECT
	if len(sq.selectCols) == 0 {
		parts = append(parts, "SELECT *")
	} else {
		selectParts := make([]string, len(sq.selectCols))
		for i, col := range sq.selectCols {
			colSQL, colArgs := col.ToSQL(dialect, argIndex)
			selectParts[i] = colSQL
			args = append(args, colArgs...)
		}
		parts = append(parts, fmt.Sprintf("SELECT %s", strings.Join(selectParts, ", ")))
	}

	// FROM
	if sq.fromTable != nil {
		fromSQL, fromArgs := sq.fromTable.ToSQL(dialect, argIndex)
		parts = append(parts, fmt.Sprintf("FROM %s", fromSQL))
		args = append(args, fromArgs...)
	}

	// JOINs
	for _, join := range sq.joins {
		joinTableSQL, joinTableArgs := join.Table.ToSQL(dialect, argIndex)
		joinCondSQL, joinCondArgs := join.On.Build(dialect, argIndex)
		parts = append(parts, fmt.Sprintf("%s JOIN %s ON %s", join.Type, joinTableSQL, joinCondSQL))
		args = append(args, joinTableArgs...)
		args = append(args, joinCondArgs...)
	}

	// WHERE
	if sq.whereCond != nil {
		whereSQL, whereArgs := sq.whereCond.Build(dialect, argIndex)
		parts = append(parts, fmt.Sprintf("WHERE %s", whereSQL))
		args = append(args, whereArgs...)
	}

	// GROUP BY
	if len(sq.groupBy) > 0 {
		groupByParts := make([]string, len(sq.groupBy))
		for i, expr := range sq.groupBy {
			exprSQL, exprArgs := expr.ToSQL(dialect, argIndex)
			groupByParts[i] = exprSQL
			args = append(args, exprArgs...)
		}
		parts = append(parts, fmt.Sprintf("GROUP BY %s", strings.Join(groupByParts, ", ")))
	}

	// HAVING
	if sq.having != nil {
		havingSQL, havingArgs := sq.having.Build(dialect, argIndex)
		parts = append(parts, fmt.Sprintf("HAVING %s", havingSQL))
		args = append(args, havingArgs...)
	}

	// Se há UNIONs, não adicionar ORDER BY/LIMIT aqui - serão adicionados no final
	if len(sq.unions) == 0 {
		// ORDER BY (apenas se não há UNIONs)
		if len(sq.orderBy) > 0 {
			orderByParts := make([]string, len(sq.orderBy))
			for i, order := range sq.orderBy {
				exprSQL, exprArgs := order.Expression.ToSQL(dialect, argIndex)
				orderByParts[i] = fmt.Sprintf("%s %s", exprSQL, order.Direction)
				args = append(args, exprArgs...)
			}
			parts = append(parts, fmt.Sprintf("ORDER BY %s", strings.Join(orderByParts, ", ")))
		}

		// LIMIT/OFFSET (apenas se não há UNIONs)
		limitClause := dialect.LimitClause(sq.limitNum, sq.offsetNum)
		if limitClause != "" {
			parts = append(parts, limitClause)
		}

		return strings.Join(parts, " "), args
	}

	// UNION/UNION ALL - construir a query com UNIONs
	mainQuery := strings.Join(parts, " ")
	unionParts := []string{mainQuery}

	for _, union := range sq.unions {
		unionSQL, unionArgs := union.Query.ToSQL(dialect, argIndex)
		if union.All {
			unionParts = append(unionParts, fmt.Sprintf("UNION ALL %s", unionSQL))
		} else {
			unionParts = append(unionParts, fmt.Sprintf("UNION %s", unionSQL))
		}
		args = append(args, unionArgs...)
	}

	finalQuery := strings.Join(unionParts, " ")

	// ORDER BY e LIMIT aplicam-se ao resultado final da UNION
	if len(sq.orderBy) > 0 {
		orderByParts := make([]string, len(sq.orderBy))
		for i, order := range sq.orderBy {
			exprSQL, exprArgs := order.Expression.ToSQL(dialect, argIndex)
			orderByParts[i] = fmt.Sprintf("%s %s", exprSQL, order.Direction)
			args = append(args, exprArgs...)
		}
		finalQuery = fmt.Sprintf("%s ORDER BY %s", finalQuery, strings.Join(orderByParts, ", "))
	}

	limitClause := dialect.LimitClause(sq.limitNum, sq.offsetNum)
	if limitClause != "" {
		finalQuery = fmt.Sprintf("%s %s", finalQuery, limitClause)
	}

	return finalQuery, args
}

// As implements Expression interface for aliased subqueries
func (sq *SelectQueryImpl) As(alias string) Expression {
	return &SubqueryExpression{
		Query: sq,
		Alias: alias,
	}
}

// Query execution methods
func (sq *SelectQueryImpl) Query(ctx context.Context) (Rows, error) {
	sql, args := sq.Build()
	return sq.qb.executor.QueryContext(ctx, sql, args...)
}

func (sq *SelectQueryImpl) QueryRow(ctx context.Context) Row {
	sql, args := sq.Build()
	return sq.qb.executor.QueryRowContext(ctx, sql, args...)
}

func (sq *SelectQueryImpl) Scan(ctx context.Context, dest ...any) error {
	row := sq.QueryRow(ctx)
	return row.Scan(dest...)
}

func (sq *SelectQueryImpl) ScanOne(ctx context.Context, dest any) error {
	row := sq.QueryRow(ctx)
	return row.Scan(dest)
}

func (sq *SelectQueryImpl) ScanInto(ctx context.Context, dest any) error {
	rows, err := sq.Query(ctx)
	if err != nil {
		return err
	}
	defer rows.Close()

	return ScanIntoSlice(rows, dest)
}

// Helper types

// SubqueryTable represents a subquery used as a table
type SubqueryTable struct {
	Query SelectQuery
	Alias string
}

func (st *SubqueryTable) GetTableName() string {
	return st.Alias
}

func (st *SubqueryTable) GetAlias() string {
	return st.Alias
}

func (st *SubqueryTable) Col(name string) Column {
	return NewColumn(name)
}

func (st *SubqueryTable) As(alias string) Table {
	return &SubqueryTable{
		Query: st.Query,
		Alias: alias,
	}
}

func (st *SubqueryTable) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	subSQL, args := st.Query.Build()
	result := fmt.Sprintf("(%s)", subSQL)
	if st.Alias != "" {
		result = fmt.Sprintf("%s AS %s", result, dialect.QuoteIdentifier(st.Alias))
	}
	return result, args
}

// SubqueryExpression represents a subquery used as an expression
type SubqueryExpression struct {
	Query SelectQuery
	Alias string
}

func (se *SubqueryExpression) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	subSQL, args := se.Query.Build()
	result := fmt.Sprintf("(%s)", subSQL)
	if se.Alias != "" {
		result = fmt.Sprintf("%s AS %s", result, dialect.QuoteIdentifier(se.Alias))
	}
	return result, args
}

func (se *SubqueryExpression) As(alias string) Expression {
	return &SubqueryExpression{
		Query: se.Query,
		Alias: alias,
	}
}

// ExpressionCondition wraps an Expression as a Condition
type ExpressionCondition struct {
	Expr Expression
}

func (ec *ExpressionCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	return ec.Expr.ToSQL(dialect, argIndex)
}
