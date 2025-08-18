package goquery

import (
	"context"
	"fmt"
	"maps"
	"strings"
)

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
	distinct   bool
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

func (sq *SelectQueryImpl) Distinct() SelectQuery {
	sq.distinct = true
	return sq
}

func (sq *SelectQueryImpl) From(table any) SelectQuery {
	switch t := table.(type) {
	case Table:
		sq.fromTable = t
	case string:
		sq.fromTable = NewTable(t)
	case SelectQuery:
		sq.fromTable = &SubqueryTable{Query: t, Alias: ""}
	default:
		panic(fmt.Sprintf("unsupported table type: %T", table))
	}
	return sq
}

func (sq *SelectQueryImpl) Join(table any, condition string, alias ...string) SelectQuery {
	return sq.addJoin("INNER", table, condition, alias...)
}

func (sq *SelectQueryImpl) LeftJoin(table any, condition string, alias ...string) SelectQuery {
	return sq.addJoin("LEFT", table, condition, alias...)
}

func (sq *SelectQueryImpl) RightJoin(table any, condition string, alias ...string) SelectQuery {
	return sq.addJoin("RIGHT", table, condition, alias...)
}

func (sq *SelectQueryImpl) InnerJoin(table any, condition string, alias ...string) SelectQuery {
	return sq.addJoin("INNER", table, condition, alias...)
}

func (sq *SelectQueryImpl) FullJoin(table any, condition string, alias ...string) SelectQuery {
	return sq.addJoin("FULL", table, condition, alias...)
}

func (sq *SelectQueryImpl) addJoin(joinType string, table any, condition string, alias ...string) SelectQuery {
	var joinTable Table
	switch t := table.(type) {
	case Table:
		joinTable = t
	case string:
		tableName := t
		if len(alias) > 0 {
			joinTable = NewTable(tableName).As(alias[0])
		} else {
			joinTable = NewTable(tableName)
		}
	case SelectQuery:
		subqueryAlias := ""
		if len(alias) > 0 {
			subqueryAlias = alias[0]
		}
		joinTable = &SubqueryTable{Query: t, Alias: subqueryAlias}
	default:
		panic(fmt.Sprintf("unsupported table type for join: %T", table))
	}

	sq.joins = append(sq.joins, JoinClause{
		Type:  joinType,
		Table: joinTable,
		On:    &RawCondition{SQL: condition},
	})
	return sq
}

func (sq *SelectQueryImpl) Where(conditions ...Condition) SelectQuery {
	if len(conditions) == 0 {
		return sq
	}

	if sq.whereCond != nil {
		if len(conditions) == 1 {
			sq.whereCond = And(sq.whereCond, conditions[0])
		} else {
			allConditions := append([]Condition{sq.whereCond}, conditions...)
			sq.whereCond = And(allConditions...)
		}
	} else {
		if len(conditions) == 1 {
			sq.whereCond = conditions[0]
		} else {
			sq.whereCond = And(conditions...)
		}
	}

	return sq
}

func (sq *SelectQueryImpl) GroupBy(columns ...any) SelectQuery {
	for _, col := range columns {
		sq.groupBy = append(sq.groupBy, ToExpression(col))
	}
	return sq
}

func (sq *SelectQueryImpl) Having(conditions ...Condition) SelectQuery {
	if len(conditions) == 0 {
		return sq
	}
	if len(conditions) == 1 {
		sq.having = conditions[0]
	} else {
		sq.having = And(conditions...)
	}
	return sq
}

func (sq *SelectQueryImpl) OrderBy(columns ...any) SelectQuery {
	for _, column := range columns {
		switch expr := column.(type) {
		case *OrderByExpression:
			sq.orderBy = append(sq.orderBy, OrderByClause{
				Expression: expr.Expression,
				Direction:  expr.Direction,
			})
		default:
			sq.orderBy = append(sq.orderBy, OrderByClause{
				Expression: ToExpression(expr),
				Direction:  "ASC",
			})
		}
	}
	return sq
}

func (sq *SelectQueryImpl) Limit(limit int) SelectQuery {
	sq.limitNum = limit
	return sq
}

func (sq *SelectQueryImpl) Offset(offset int) SelectQuery {
	sq.offsetNum = offset
	return sq
}

func (sq *SelectQueryImpl) Union(query SelectQuery) SelectQuery {
	sq.unions = append(sq.unions, UnionClause{Query: query, All: false})
	return sq
}

func (sq *SelectQueryImpl) UnionAll(query SelectQuery) SelectQuery {
	sq.unions = append(sq.unions, UnionClause{Query: query, All: true})
	return sq
}

func (sq *SelectQueryImpl) With(name string, query SelectQuery) SelectQuery {
	if sq.ctes == nil {
		sq.ctes = make(map[string]SelectQuery)
	}
	sq.ctes[name] = query
	return sq
}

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
		distinct:   sq.distinct,
	}
	copy(clone.selectCols, sq.selectCols)
	copy(clone.joins, sq.joins)
	copy(clone.groupBy, sq.groupBy)
	copy(clone.orderBy, sq.orderBy)
	copy(clone.unions, sq.unions)
	if sq.ctes != nil {
		clone.ctes = make(map[string]SelectQuery)
		maps.Copy(clone.ctes, sq.ctes)
	}
	return clone
}

func (sq *SelectQueryImpl) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	var parts []string
	var args []any

	if len(sq.ctes) > 0 {
		cteParts := make([]string, 0, len(sq.ctes))
		for name, cteQuery := range sq.ctes {
			cteSQL, cteArgs := cteQuery.ToSQL(dialect, argIndex)
			cteParts = append(cteParts, fmt.Sprintf("%s AS (%s)", dialect.QuoteIdentifier(name), cteSQL))
			args = append(args, cteArgs...)
		}
		parts = append(parts, fmt.Sprintf("WITH %s", strings.Join(cteParts, ", ")))
	}

	selectClause := "SELECT"
	if sq.distinct {
		selectClause = "SELECT DISTINCT"
	}

	if len(sq.selectCols) == 0 {
		parts = append(parts, selectClause+" *")
	} else {
		selectParts := make([]string, len(sq.selectCols))
		for i, col := range sq.selectCols {
			colSQL, colArgs := col.ToSQL(dialect, argIndex)
			selectParts[i] = colSQL
			args = append(args, colArgs...)
		}
		parts = append(parts, fmt.Sprintf("%s %s", selectClause, strings.Join(selectParts, ", ")))
	}

	if sq.fromTable != nil {
		fromSQL, fromArgs := sq.fromTable.ToSQL(dialect, argIndex)
		parts = append(parts, fmt.Sprintf("FROM %s", fromSQL))
		args = append(args, fromArgs...)
	}

	for _, join := range sq.joins {
		joinTableSQL, joinTableArgs := join.Table.ToSQL(dialect, argIndex)
		joinCondSQL, joinCondArgs := join.On.Build(dialect, argIndex)
		parts = append(parts, fmt.Sprintf("%s JOIN %s ON %s", join.Type, joinTableSQL, joinCondSQL))
		args = append(args, joinTableArgs...)
		args = append(args, joinCondArgs...)
	}

	if sq.whereCond != nil {
		whereSQL, whereArgs := sq.whereCond.Build(dialect, argIndex)
		parts = append(parts, fmt.Sprintf("WHERE %s", whereSQL))
		args = append(args, whereArgs...)
	}

	if len(sq.groupBy) > 0 {
		groupParts := make([]string, len(sq.groupBy))
		for i, col := range sq.groupBy {
			groupSQL, groupArgs := col.ToSQL(dialect, argIndex)
			groupParts[i] = groupSQL
			args = append(args, groupArgs...)
		}
		parts = append(parts, fmt.Sprintf("GROUP BY %s", strings.Join(groupParts, ", ")))
	}

	if sq.having != nil {
		havingSQL, havingArgs := sq.having.Build(dialect, argIndex)
		parts = append(parts, fmt.Sprintf("HAVING %s", havingSQL))
		args = append(args, havingArgs...)
	}

	if len(sq.orderBy) > 0 {
		orderParts := make([]string, len(sq.orderBy))
		for i, order := range sq.orderBy {
			orderSQL, orderArgs := order.Expression.ToSQL(dialect, argIndex)
			orderParts[i] = fmt.Sprintf("%s %s", orderSQL, order.Direction)
			args = append(args, orderArgs...)
		}
		parts = append(parts, fmt.Sprintf("ORDER BY %s", strings.Join(orderParts, ", ")))
	}

	if sq.limitNum > 0 || sq.offsetNum > 0 {
		limitClause := dialect.LimitClause(sq.limitNum, sq.offsetNum)
		if limitClause != "" {
			parts = append(parts, limitClause)
		}
	}

	mainSQL := strings.Join(parts, " ")

	if len(sq.unions) > 0 {
		unionParts := []string{mainSQL}
		for _, union := range sq.unions {
			unionSQL, unionArgs := union.Query.ToSQL(dialect, argIndex)
			if union.All {
				unionParts = append(unionParts, fmt.Sprintf("UNION ALL %s", unionSQL))
			} else {
				unionParts = append(unionParts, fmt.Sprintf("UNION %s", unionSQL))
			}
			args = append(args, unionArgs...)
		}
		mainSQL = strings.Join(unionParts, " ")
	}

	return mainSQL, args
}

func (sq *SelectQueryImpl) As(alias string) Expression {
	return &SubqueryExpression{
		Query: sq,
		Alias: alias,
	}
}

func (sq *SelectQueryImpl) Build() (string, []any) {
	argIndex := 0
	return sq.ToSQL(sq.qb.dialect, &argIndex)
}

func (sq *SelectQueryImpl) Query(ctx context.Context) (Rows, error) {
	sql, args := sq.Build()
	return sq.qb.executor.QueryContext(ctx, sql, args...)
}

func (sq *SelectQueryImpl) QueryRow(ctx context.Context) Row {
	sql, args := sq.Build()
	return sq.qb.executor.QueryRowContext(ctx, sql, args...)
}

func (sq *SelectQueryImpl) Scan(ctx context.Context, dest any) error {
	switch d := dest.(type) {
	case []any:
		row := sq.QueryRow(ctx)
		return row.Scan(d...)
	case *[]any:
		row := sq.QueryRow(ctx)
		return row.Scan(*d...)
	default:
		rows, err := sq.Query(ctx)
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

type SubqueryTable struct {
	Query SelectQuery
	Alias string
}

func (st *SubqueryTable) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	querySQL, args := st.Query.ToSQL(dialect, argIndex)
	result := fmt.Sprintf("(%s)", querySQL)
	if st.Alias != "" {
		result = fmt.Sprintf("%s AS %s", result, dialect.QuoteIdentifier(st.Alias))
	}
	return result, args
}

func (st *SubqueryTable) As(alias string) Table {
	return &SubqueryTable{Query: st.Query, Alias: alias}
}

func (st *SubqueryTable) Col(name string) Column {
	tableAlias := st.Alias
	if tableAlias == "" {
		tableAlias = "subquery"
	}
	return &ColumnImpl{Name: name, Table: tableAlias}
}

func (st *SubqueryTable) GetTableName() string {
	return "subquery"
}

func (st *SubqueryTable) GetAlias() string {
	return st.Alias
}

type SubqueryExpression struct {
	Query SelectQuery
	Alias string
}

func (se *SubqueryExpression) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	querySQL, args := se.Query.ToSQL(dialect, argIndex)
	result := fmt.Sprintf("(%s)", querySQL)
	if se.Alias != "" {
		result = fmt.Sprintf("%s AS %s", result, dialect.QuoteIdentifier(se.Alias))
	}
	return result, args
}

func (se *SubqueryExpression) As(alias string) Expression {
	return &SubqueryExpression{Query: se.Query, Alias: alias}
}
