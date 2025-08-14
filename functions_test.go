package goquery

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAggregateFunction_ToSQL(t *testing.T) {
	tests := []struct {
		name         string
		function     string
		expr         Expression
		alias        string
		dialect      Dialect
		expected     string
		expectedArgs []any
	}{
		{
			name:         "COUNT without alias",
			function:     "COUNT",
			expr:         NewColumn("id"),
			alias:        "",
			dialect:      Postgres,
			expected:     `COUNT("id")`,
			expectedArgs: nil,
		},
		{
			name:         "COUNT with alias",
			function:     "COUNT",
			expr:         Raw("*"),
			alias:        "total",
			dialect:      Postgres,
			expected:     `COUNT(*) AS "total"`,
			expectedArgs: nil,
		},
		{
			name:         "SUM with MySQL",
			function:     "SUM",
			expr:         NewColumn("price"),
			alias:        "total_price",
			dialect:      MySQL,
			expected:     "SUM(`price`) AS `total_price`",
			expectedArgs: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agg := &AggregateFunction{Function: tt.function, Expr: tt.expr, Alias: tt.alias}
			argIndex := 0
			sql, args := agg.ToSQL(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			assert.Equal(t, tt.expectedArgs, args)
		})
	}
}

func TestAggregateFunction_As(t *testing.T) {
	agg := &AggregateFunction{Function: "COUNT", Expr: NewColumn("id")}
	newAgg := agg.As("total")

	assert.IsType(t, &AggregateFunction{}, newAgg)
	aggFunc := newAgg.(*AggregateFunction)
	assert.Equal(t, "COUNT", aggFunc.Function)
	assert.Equal(t, NewColumn("id"), aggFunc.Expr)
	assert.Equal(t, "total", aggFunc.Alias)
}

func TestSQLFunction_ToSQL(t *testing.T) {
	tests := []struct {
		name         string
		function     string
		args         []Expression
		alias        string
		dialect      Dialect
		expected     string
		expectedArgs []any
	}{
		{
			name:         "COALESCE without alias",
			function:     "COALESCE",
			args:         []Expression{NewColumn("name"), Raw("'Unknown'")},
			alias:        "",
			dialect:      Postgres,
			expected:     `COALESCE("name", 'Unknown')`,
			expectedArgs: nil,
		},
		{
			name:         "CONCAT with alias",
			function:     "CONCAT",
			args:         []Expression{NewColumn("first_name"), Raw("' '"), NewColumn("last_name")},
			alias:        "full_name",
			dialect:      Postgres,
			expected:     `CONCAT("first_name", ' ', "last_name") AS "full_name"`,
			expectedArgs: nil,
		},
		{
			name:         "UPPER with MySQL",
			function:     "UPPER",
			args:         []Expression{NewColumn("name")},
			alias:        "upper_name",
			dialect:      MySQL,
			expected:     "UPPER(`name`) AS `upper_name`",
			expectedArgs: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fn := &SQLFunction{Function: tt.function, Args: tt.args, Alias: tt.alias}
			argIndex := 0
			sql, args := fn.ToSQL(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			if tt.expectedArgs == nil {
				assert.Empty(t, args)
			} else {
				assert.Equal(t, tt.expectedArgs, args)
			}
		})
	}
}

func TestSQLFunction_As(t *testing.T) {
	fn := &SQLFunction{Function: "UPPER", Args: []Expression{NewColumn("name")}}
	newFn := fn.As("upper_name")

	assert.IsType(t, &SQLFunction{}, newFn)
	sqlFn := newFn.(*SQLFunction)
	assert.Equal(t, "UPPER", sqlFn.Function)
	assert.Equal(t, []Expression{NewColumn("name")}, sqlFn.Args)
	assert.Equal(t, "upper_name", sqlFn.Alias)
}

func TestMathExpression_ToSQL(t *testing.T) {
	tests := []struct {
		name         string
		left         Expression
		operator     string
		right        Expression
		alias        string
		dialect      Dialect
		expected     string
		expectedArgs []any
	}{
		{
			name:         "addition without alias",
			left:         NewColumn("price"),
			operator:     "+",
			right:        NewColumn("tax"),
			alias:        "",
			dialect:      Postgres,
			expected:     `("price" + "tax")`,
			expectedArgs: nil,
		},
		{
			name:         "multiplication with alias",
			left:         NewColumn("quantity"),
			operator:     "*",
			right:        NewColumn("price"),
			alias:        "total",
			dialect:      Postgres,
			expected:     `("quantity" * "price") AS "total"`,
			expectedArgs: nil,
		},
		{
			name:         "subtraction with MySQL",
			left:         NewColumn("total"),
			operator:     "-",
			right:        NewColumn("discount"),
			alias:        "final_price",
			dialect:      MySQL,
			expected:     "(`total` - `discount`) AS `final_price`",
			expectedArgs: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			math := &MathExpression{Left: tt.left, Operator: tt.operator, Right: tt.right, Alias: tt.alias}
			argIndex := 0
			sql, args := math.ToSQL(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			assert.Equal(t, tt.expectedArgs, args)
		})
	}
}

func TestMathExpression_As(t *testing.T) {
	math := &MathExpression{Left: NewColumn("price"), Operator: "+", Right: NewColumn("tax")}
	newMath := math.As("total")

	assert.IsType(t, &MathExpression{}, newMath)
	mathExpr := newMath.(*MathExpression)
	assert.Equal(t, NewColumn("price"), mathExpr.Left)
	assert.Equal(t, "+", mathExpr.Operator)
	assert.Equal(t, NewColumn("tax"), mathExpr.Right)
	assert.Equal(t, "total", mathExpr.Alias)
}

func TestCount(t *testing.T) {
	tests := []struct {
		name     string
		expr     any
		expected string
	}{
		{
			name:     "column expression",
			expr:     NewColumn("id"),
			expected: "COUNT",
		},
		{
			name:     "string wildcard",
			expr:     "*",
			expected: "COUNT",
		},
		{
			name:     "string column",
			expr:     "name",
			expected: "COUNT",
		},
		{
			name:     "integer",
			expr:     42,
			expected: "COUNT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agg := Count(tt.expr)
			assert.IsType(t, &AggregateFunction{}, agg)
			aggFunc := agg.(*AggregateFunction)
			assert.Equal(t, tt.expected, aggFunc.Function)
			assert.NotNil(t, aggFunc.Expr)
		})
	}
}

func TestSum(t *testing.T) {
	agg := Sum("price")
	assert.IsType(t, &AggregateFunction{}, agg)
	aggFunc := agg.(*AggregateFunction)
	assert.Equal(t, "SUM", aggFunc.Function)
}

func TestAvg(t *testing.T) {
	agg := Avg("score")
	assert.IsType(t, &AggregateFunction{}, agg)
	aggFunc := agg.(*AggregateFunction)
	assert.Equal(t, "AVG", aggFunc.Function)
}

func TestMin(t *testing.T) {
	agg := Min("price")
	assert.IsType(t, &AggregateFunction{}, agg)
	aggFunc := agg.(*AggregateFunction)
	assert.Equal(t, "MIN", aggFunc.Function)
}

func TestMax(t *testing.T) {
	agg := Max("price")
	assert.IsType(t, &AggregateFunction{}, agg)
	aggFunc := agg.(*AggregateFunction)
	assert.Equal(t, "MAX", aggFunc.Function)
}

func TestCoalesce(t *testing.T) {
	fn := Coalesce("name", "email", "'Unknown'")
	assert.IsType(t, &SQLFunction{}, fn)
	sqlFn := fn.(*SQLFunction)
	assert.Equal(t, "COALESCE", sqlFn.Function)
	assert.Len(t, sqlFn.Args, 3)
}

func TestConcat(t *testing.T) {
	fn := Concat("first_name", "' '", "last_name")
	assert.IsType(t, &SQLFunction{}, fn)
	sqlFn := fn.(*SQLFunction)
	assert.Equal(t, "CONCAT", sqlFn.Function)
	assert.Len(t, sqlFn.Args, 3)
}

func TestUpper(t *testing.T) {
	fn := Upper("name")
	assert.IsType(t, &SQLFunction{}, fn)
	sqlFn := fn.(*SQLFunction)
	assert.Equal(t, "UPPER", sqlFn.Function)
	assert.Len(t, sqlFn.Args, 1)
}

func TestLower(t *testing.T) {
	fn := Lower("name")
	assert.IsType(t, &SQLFunction{}, fn)
	sqlFn := fn.(*SQLFunction)
	assert.Equal(t, "LOWER", sqlFn.Function)
	assert.Len(t, sqlFn.Args, 1)
}

func TestLength(t *testing.T) {
	fn := Length("name")
	assert.IsType(t, &SQLFunction{}, fn)
	sqlFn := fn.(*SQLFunction)
	assert.Equal(t, "LENGTH", sqlFn.Function)
	assert.Len(t, sqlFn.Args, 1)
}

func TestSubstring(t *testing.T) {
	fn := Substring("name", 1, 10)
	assert.IsType(t, &SQLFunction{}, fn)
	sqlFn := fn.(*SQLFunction)
	assert.Equal(t, "SUBSTRING", sqlFn.Function)
	assert.Len(t, sqlFn.Args, 3)
}

func TestTrim(t *testing.T) {
	fn := Trim("name")
	assert.IsType(t, &SQLFunction{}, fn)
	sqlFn := fn.(*SQLFunction)
	assert.Equal(t, "TRIM", sqlFn.Function)
	assert.Len(t, sqlFn.Args, 1)
}

func TestNow(t *testing.T) {
	fn := Now()
	assert.IsType(t, &SQLFunction{}, fn)
	sqlFn := fn.(*SQLFunction)
	assert.Equal(t, "NOW", sqlFn.Function)
	assert.Empty(t, sqlFn.Args)
}

func TestCurrentDate(t *testing.T) {
	fn := CurrentDate()
	assert.IsType(t, &SQLFunction{}, fn)
	sqlFn := fn.(*SQLFunction)
	assert.Equal(t, "CURRENT_DATE", sqlFn.Function)
	assert.Empty(t, sqlFn.Args)
}

func TestCurrentTime(t *testing.T) {
	fn := CurrentTime()
	assert.IsType(t, &SQLFunction{}, fn)
	sqlFn := fn.(*SQLFunction)
	assert.Equal(t, "CURRENT_TIME", sqlFn.Function)
	assert.Empty(t, sqlFn.Args)
}

func TestCurrentTimestamp(t *testing.T) {
	fn := CurrentTimestamp()
	assert.IsType(t, &SQLFunction{}, fn)
	sqlFn := fn.(*SQLFunction)
	assert.Equal(t, "CURRENT_TIMESTAMP", sqlFn.Function)
	assert.Empty(t, sqlFn.Args)
}

func TestAdd(t *testing.T) {
	math := Add(NewColumn("price"), NewColumn("tax"))
	assert.IsType(t, &MathExpression{}, math)
	mathExpr := math.(*MathExpression)
	assert.Equal(t, "+", mathExpr.Operator)
}

func TestSubtract(t *testing.T) {
	math := Subtract(NewColumn("total"), NewColumn("discount"))
	assert.IsType(t, &MathExpression{}, math)
	mathExpr := math.(*MathExpression)
	assert.Equal(t, "-", mathExpr.Operator)
}

func TestMultiply(t *testing.T) {
	math := Multiply(NewColumn("quantity"), NewColumn("price"))
	assert.IsType(t, &MathExpression{}, math)
	mathExpr := math.(*MathExpression)
	assert.Equal(t, "*", mathExpr.Operator)
}

func TestDivide(t *testing.T) {
	math := Divide(NewColumn("total"), NewColumn("quantity"))
	assert.IsType(t, &MathExpression{}, math)
	mathExpr := math.(*MathExpression)
	assert.Equal(t, "/", mathExpr.Operator)
}
