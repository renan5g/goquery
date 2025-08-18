package goquery

import (
	"fmt"
	"strings"
)

type AggregateFunction struct {
	Function string
	Expr     Expression
	Alias    string
}

func (a *AggregateFunction) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	exprSQL, args := a.Expr.ToSQL(dialect, argIndex)
	result := fmt.Sprintf("%s(%s)", a.Function, exprSQL)

	if a.Alias != "" {
		result = fmt.Sprintf("%s AS %s", result, dialect.QuoteIdentifier(a.Alias))
	}

	return result, args
}

func (a *AggregateFunction) As(alias string) Expression {
	return &AggregateFunction{
		Function: a.Function,
		Expr:     a.Expr,
		Alias:    alias,
	}
}

type SQLFunction struct {
	Function string
	Args     []Expression
	Alias    string
}

func (f *SQLFunction) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	argSQLs := make([]string, len(f.Args))
	allArgs := make([]any, 0)

	for i, arg := range f.Args {
		argSQL, args := arg.ToSQL(dialect, argIndex)
		argSQLs[i] = argSQL
		allArgs = append(allArgs, args...)
	}

	result := fmt.Sprintf("%s(%s)", f.Function, strings.Join(argSQLs, ", "))

	if f.Alias != "" {
		result = fmt.Sprintf("%s AS %s", result, dialect.QuoteIdentifier(f.Alias))
	}

	return result, allArgs
}

func (f *SQLFunction) As(alias string) Expression {
	return &SQLFunction{
		Function: f.Function,
		Args:     f.Args,
		Alias:    alias,
	}
}

type MathExpression struct {
	Left     Expression
	Operator string
	Right    Expression
	Alias    string
}

func (m *MathExpression) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	leftSQL, leftArgs := m.Left.ToSQL(dialect, argIndex)
	rightSQL, rightArgs := m.Right.ToSQL(dialect, argIndex)

	result := fmt.Sprintf("(%s %s %s)", leftSQL, m.Operator, rightSQL)

	if m.Alias != "" {
		result = fmt.Sprintf("%s AS %s", result, dialect.QuoteIdentifier(m.Alias))
	}

	allArgs := append(leftArgs, rightArgs...)
	return result, allArgs
}

func (m *MathExpression) As(alias string) Expression {
	return &MathExpression{
		Left:     m.Left,
		Operator: m.Operator,
		Right:    m.Right,
		Alias:    alias,
	}
}

type OrderByExpression struct {
	Expression Expression
	Direction  string // ASC or DESC
}

func (o *OrderByExpression) ToSQL(dialect Dialect, argIndex *int) (string, []any) {
	exprSQL, args := o.Expression.ToSQL(dialect, argIndex)
	return fmt.Sprintf("%s %s", exprSQL, o.Direction), args
}

func (o *OrderByExpression) As(alias string) Expression {
	return o
}

func Asc(expr any) *OrderByExpression {
	return &OrderByExpression{
		Expression: ToExpression(expr),
		Direction:  "ASC",
	}
}

func Desc(expr any) *OrderByExpression {
	return &OrderByExpression{
		Expression: ToExpression(expr),
		Direction:  "DESC",
	}
}

func Count(expr any) Expression {
	switch e := expr.(type) {
	case Expression:
		return &AggregateFunction{Function: "COUNT", Expr: e}
	case string:
		if e == "*" {
			return &AggregateFunction{Function: "COUNT", Expr: Raw("*")}
		}
		return &AggregateFunction{Function: "COUNT", Expr: ToExpression(e)}
	default:
		return &AggregateFunction{Function: "COUNT", Expr: ToExpression(expr)}
	}
}

func Sum(expr any) Expression {
	return &AggregateFunction{Function: "SUM", Expr: ToExpression(expr)}
}

func Avg(expr any) Expression {
	return &AggregateFunction{Function: "AVG", Expr: ToExpression(expr)}
}

func Min(expr any) Expression {
	return &AggregateFunction{Function: "MIN", Expr: ToExpression(expr)}
}

func Max(expr any) Expression {
	return &AggregateFunction{Function: "MAX", Expr: ToExpression(expr)}
}

func Coalesce(exprs ...any) Expression {
	expressions := make([]Expression, len(exprs))
	for i, expr := range exprs {
		expressions[i] = ToExpression(expr)
	}
	return &SQLFunction{Function: "COALESCE", Args: expressions}
}

func Concat(exprs ...any) Expression {
	expressions := make([]Expression, len(exprs))
	for i, expr := range exprs {
		expressions[i] = ToExpression(expr)
	}
	return &SQLFunction{Function: "CONCAT", Args: expressions}
}

func Upper(expr any) Expression {
	return &SQLFunction{Function: "UPPER", Args: []Expression{ToExpression(expr)}}
}

func Lower(expr any) Expression {
	return &SQLFunction{Function: "LOWER", Args: []Expression{ToExpression(expr)}}
}

func Length(expr any) Expression {
	return &SQLFunction{Function: "LENGTH", Args: []Expression{ToExpression(expr)}}
}

func Substring(expr any, start, length int) Expression {
	startExpr := Raw("?", start)
	lengthExpr := Raw("?", length)
	return &SQLFunction{Function: "SUBSTRING", Args: []Expression{ToExpression(expr), startExpr, lengthExpr}}
}

func Trim(expr any) Expression {
	return &SQLFunction{Function: "TRIM", Args: []Expression{ToExpression(expr)}}
}

func Now() Expression {
	return &SQLFunction{Function: "NOW", Args: []Expression{}}
}

func CurrentDate() Expression {
	return &SQLFunction{Function: "CURRENT_DATE", Args: []Expression{}}
}

func CurrentTime() Expression {
	return &SQLFunction{Function: "CURRENT_TIME", Args: []Expression{}}
}

func CurrentTimestamp() Expression {
	return &SQLFunction{Function: "CURRENT_TIMESTAMP", Args: []Expression{}}
}

func Add(left, right Expression) Expression {
	return &MathExpression{Left: left, Operator: "+", Right: right}
}

func Subtract(left, right Expression) Expression {
	return &MathExpression{Left: left, Operator: "-", Right: right}
}

func Multiply(left, right Expression) Expression {
	return &MathExpression{Left: left, Operator: "*", Right: right}
}

func Divide(left, right Expression) Expression {
	return &MathExpression{Left: left, Operator: "/", Right: right}
}
