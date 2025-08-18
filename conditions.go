package goquery

import (
	"fmt"
	"strings"
)

type RawCondition struct {
	SQL  string
	Args []any
}

type EqCondition struct {
	Column any
	Value  any
}

type NotEqCondition struct {
	Column any
	Value  any
}

type GtCondition struct {
	Column any
	Value  any
}

type GteCondition struct {
	Column any
	Value  any
}

type LtCondition struct {
	Column any
	Value  any
}

type LteCondition struct {
	Column any
	Value  any
}

type InCondition struct {
	Column any
	Values []any
}

type NotInCondition struct {
	Column any
	Values []any
}

type LikeCondition struct {
	Column any
	Value  string
}

type NotLikeCondition struct {
	Column any
	Value  string
}

type IsNullCondition struct {
	Column any
}

type IsNotNullCondition struct {
	Column any
}

type BetweenCondition struct {
	Column any
	Start  any
	End    any
}

type NotBetweenCondition struct {
	Column any
	Start  any
	End    any
}

type ExistsCondition struct {
	Subquery SelectQuery
}

type NotExistsCondition struct {
	Subquery SelectQuery
}

type NotCondition struct {
	Condition Condition
}

type OrCondition struct {
	Conditions []Condition
}

type AndCondition struct {
	Conditions []Condition
}

func (rc *RawCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	*argIndex += len(rc.Args)
	return rc.SQL, rc.Args
}

func (c *EqCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)

	if subq, ok := c.Value.(SelectQuery); ok {
		subQuery, subArgs := subq.Build()
		return fmt.Sprintf("%s = (%s)", columnRef, subQuery), subArgs
	}

	placeholder := dialect.Placeholder(*argIndex)
	*argIndex++
	return fmt.Sprintf("%s = %s", columnRef, placeholder), []any{c.Value}
}

func (c *NotEqCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)

	if subq, ok := c.Value.(SelectQuery); ok {
		subQuery, subArgs := subq.Build()
		return fmt.Sprintf("%s != (%s)", columnRef, subQuery), subArgs
	}

	placeholder := dialect.Placeholder(*argIndex)
	*argIndex++
	return fmt.Sprintf("%s != %s", columnRef, placeholder), []any{c.Value}
}

func (c *GtCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)
	placeholder := dialect.Placeholder(*argIndex)
	*argIndex++
	return fmt.Sprintf("%s > %s", columnRef, placeholder), []any{c.Value}
}

func (c *GteCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)
	placeholder := dialect.Placeholder(*argIndex)
	*argIndex++
	return fmt.Sprintf("%s >= %s", columnRef, placeholder), []any{c.Value}
}

func (c *LtCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)
	placeholder := dialect.Placeholder(*argIndex)
	*argIndex++
	return fmt.Sprintf("%s < %s", columnRef, placeholder), []any{c.Value}
}

func (c *LteCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)
	placeholder := dialect.Placeholder(*argIndex)
	*argIndex++
	return fmt.Sprintf("%s <= %s", columnRef, placeholder), []any{c.Value}
}

func (c *InCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	if len(c.Values) == 0 {
		return "1 = 0", nil
	}

	columnRef := buildColumnRef(c.Column, dialect)

	if len(c.Values) == 1 {
		if subq, ok := c.Values[0].(SelectQuery); ok {
			subQuery, subArgs := subq.Build()
			return fmt.Sprintf("%s IN (%s)", columnRef, subQuery), subArgs
		}
	}

	placeholders := make([]string, len(c.Values))
	for i := range c.Values {
		placeholders[i] = dialect.Placeholder(*argIndex)
		*argIndex++
	}

	return fmt.Sprintf("%s IN (%s)", columnRef, strings.Join(placeholders, ", ")), c.Values
}

func (c *NotInCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	if len(c.Values) == 0 {
		return "1 = 1", nil
	}

	columnRef := buildColumnRef(c.Column, dialect)

	if len(c.Values) == 1 {
		if subq, ok := c.Values[0].(SelectQuery); ok {
			subQuery, subArgs := subq.Build()
			return fmt.Sprintf("%s NOT IN (%s)", columnRef, subQuery), subArgs
		}
	}

	placeholders := make([]string, len(c.Values))
	for i := range c.Values {
		placeholders[i] = dialect.Placeholder(*argIndex)
		*argIndex++
	}

	return fmt.Sprintf("%s NOT IN (%s)", columnRef, strings.Join(placeholders, ", ")), c.Values
}

func (c *LikeCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)
	placeholder := dialect.Placeholder(*argIndex)
	*argIndex++
	return fmt.Sprintf("%s LIKE %s", columnRef, placeholder), []any{c.Value}
}

func (c *NotLikeCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)
	placeholder := dialect.Placeholder(*argIndex)
	*argIndex++
	return fmt.Sprintf("%s NOT LIKE %s", columnRef, placeholder), []any{c.Value}
}

func (c *IsNullCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)
	return fmt.Sprintf("%s IS NULL", columnRef), []any{}
}

func (c *IsNotNullCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)
	return fmt.Sprintf("%s IS NOT NULL", columnRef), []any{}
}

func (c *BetweenCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)
	startPlaceholder := dialect.Placeholder(*argIndex)
	*argIndex++
	endPlaceholder := dialect.Placeholder(*argIndex)
	*argIndex++
	return fmt.Sprintf("%s BETWEEN %s AND %s", columnRef, startPlaceholder, endPlaceholder), []any{c.Start, c.End}
}

func (c *NotBetweenCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	columnRef := buildColumnRef(c.Column, dialect)
	startPlaceholder := dialect.Placeholder(*argIndex)
	*argIndex++
	endPlaceholder := dialect.Placeholder(*argIndex)
	*argIndex++
	return fmt.Sprintf("%s NOT BETWEEN %s AND %s", columnRef, startPlaceholder, endPlaceholder), []any{c.Start, c.End}
}

func (c *ExistsCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	subQuery, subArgs := c.Subquery.Build()
	return fmt.Sprintf("EXISTS (%s)", subQuery), subArgs
}

func (c *NotExistsCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	subQuery, subArgs := c.Subquery.Build()
	return fmt.Sprintf("NOT EXISTS (%s)", subQuery), subArgs
}

func (c *NotCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	condStr, condArgs := c.Condition.Build(dialect, argIndex)
	return fmt.Sprintf("NOT (%s)", condStr), condArgs
}

func (c *OrCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	if len(c.Conditions) == 0 {
		return "1 = 1", []any{}
	}

	parts := make([]string, len(c.Conditions))
	args := make([]any, 0)

	for i, condition := range c.Conditions {
		condStr, condArgs := condition.Build(dialect, argIndex)
		parts[i] = condStr
		args = append(args, condArgs...)
	}

	return fmt.Sprintf("(%s)", strings.Join(parts, " OR ")), args
}

func (c *AndCondition) Build(dialect Dialect, argIndex *int) (string, []any) {
	if len(c.Conditions) == 0 {
		return "1 = 1", []any{}
	}

	parts := make([]string, len(c.Conditions))
	args := make([]any, 0)

	for i, condition := range c.Conditions {
		condStr, condArgs := condition.Build(dialect, argIndex)
		parts[i] = condStr
		args = append(args, condArgs...)
	}

	return fmt.Sprintf("(%s)", strings.Join(parts, " AND ")), args
}

func Eq(column any, value any) Condition {
	return &EqCondition{Column: column, Value: value}
}

func Ne(column any, value any) Condition {
	return &NotEqCondition{Column: column, Value: value}
}

func Gt(column any, value any) Condition {
	return &GtCondition{Column: column, Value: value}
}

func Ge(column any, value any) Condition {
	return &GteCondition{Column: column, Value: value}
}

func Lt(column any, value any) Condition {
	return &LtCondition{Column: column, Value: value}
}

func Le(column any, value any) Condition {
	return &LteCondition{Column: column, Value: value}
}

func In(column any, values ...any) Condition {
	return &InCondition{Column: column, Values: values}
}

func NotIn(column any, values ...any) Condition {
	return &NotInCondition{Column: column, Values: values}
}

func Like(column any, pattern any) Condition {
	patternStr := fmt.Sprintf("%v", pattern)
	return &LikeCondition{Column: column, Value: patternStr}
}

func NotLike(column any, pattern any) Condition {
	patternStr := fmt.Sprintf("%v", pattern)
	return &NotLikeCondition{Column: column, Value: patternStr}
}

func IsNull(column any) Condition {
	return &IsNullCondition{Column: column}
}

func IsNotNull(column any) Condition {
	return &IsNotNullCondition{Column: column}
}

func Between(column any, start, end any) Condition {
	return &BetweenCondition{Column: column, Start: start, End: end}
}

func NotBetween(column any, start, end any) Condition {
	return &NotBetweenCondition{Column: column, Start: start, End: end}
}

func Exists(subquery SelectQuery) Condition {
	return &ExistsCondition{Subquery: subquery}
}

func NotExists(subquery SelectQuery) Condition {
	return &NotExistsCondition{Subquery: subquery}
}

func Not(condition Condition) Condition {
	return &NotCondition{Condition: condition}
}

func Or(conditions ...Condition) Condition {
	return &OrCondition{Conditions: conditions}
}

func And(conditions ...Condition) Condition {
	return &AndCondition{Conditions: conditions}
}

func buildColumnRef(column any, dialect Dialect) string {
	switch col := column.(type) {
	case string:
		return dialect.QuoteIdentifier(col)
	case Expression:
		sql, _ := col.ToSQL(dialect, new(int))
		return sql
	default:
		return dialect.QuoteIdentifier(fmt.Sprintf("%v", column))
	}
}
