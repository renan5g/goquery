package goquery

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEqCondition_Build(t *testing.T) {
	tests := []struct {
		name         string
		column       any
		value        any
		dialect      Dialect
		expected     string
		expectedArgs []any
	}{
		{
			name:         "string column and value",
			column:       "name",
			value:        "John",
			dialect:      Postgres,
			expected:     `"name" = $1`,
			expectedArgs: []any{"John"},
		},
		{
			name:         "string column and value with MySQL",
			column:       "age",
			value:        25,
			dialect:      MySQL,
			expected:     "`age` = ?",
			expectedArgs: []any{25},
		},
		{
			name:         "expression column",
			column:       Raw("LOWER(name)"),
			value:        "john",
			dialect:      Postgres,
			expected:     "LOWER(name) = $1",
			expectedArgs: []any{"john"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			condition := &EqCondition{Column: tt.column, Value: tt.value}
			argIndex := 0
			sql, args := condition.Build(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			assert.Equal(t, tt.expectedArgs, args)
		})
	}
}

func TestNotEqCondition_Build(t *testing.T) {
	tests := []struct {
		name         string
		column       any
		value        any
		dialect      Dialect
		expected     string
		expectedArgs []any
	}{
		{
			name:         "string column and value",
			column:       "status",
			value:        "inactive",
			dialect:      Postgres,
			expected:     `"status" != $1`,
			expectedArgs: []any{"inactive"},
		},
		{
			name:         "numeric comparison",
			column:       "score",
			value:        100,
			dialect:      MySQL,
			expected:     "`score` != ?",
			expectedArgs: []any{100},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			condition := &NotEqCondition{Column: tt.column, Value: tt.value}
			argIndex := 0
			sql, args := condition.Build(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			assert.Equal(t, tt.expectedArgs, args)
		})
	}
}

func TestGtCondition_Build(t *testing.T) {
	condition := &GtCondition{Column: "price", Value: 100}
	argIndex := 0
	sql, args := condition.Build(Postgres, &argIndex)

	expected := `"price" > $1`
	assert.Equal(t, expected, sql)
	assert.Equal(t, []any{100}, args)
}

func TestGteCondition_Build(t *testing.T) {
	condition := &GteCondition{Column: "quantity", Value: 5}
	argIndex := 0
	sql, args := condition.Build(MySQL, &argIndex)

	expected := "`quantity` >= ?"
	assert.Equal(t, expected, sql)
	assert.Equal(t, []any{5}, args)
}

func TestLtCondition_Build(t *testing.T) {
	condition := &LtCondition{Column: "age", Value: 18}
	argIndex := 0
	sql, args := condition.Build(Postgres, &argIndex)

	expected := `"age" < $1`
	assert.Equal(t, expected, sql)
	assert.Equal(t, []any{18}, args)
}

func TestLteCondition_Build(t *testing.T) {
	condition := &LteCondition{Column: "score", Value: 100}
	argIndex := 0
	sql, args := condition.Build(MySQL, &argIndex)

	expected := "`score` <= ?"
	assert.Equal(t, expected, sql)
	assert.Equal(t, []any{100}, args)
}

func TestInCondition_Build(t *testing.T) {
	tests := []struct {
		name         string
		column       any
		values       []any
		dialect      Dialect
		expected     string
		expectedArgs []any
	}{
		{
			name:         "multiple values",
			column:       "status",
			values:       []any{"active", "pending", "completed"},
			dialect:      Postgres,
			expected:     `"status" IN ($1, $2, $3)`,
			expectedArgs: []any{"active", "pending", "completed"},
		},
		{
			name:         "single value",
			column:       "category",
			values:       []any{"electronics"},
			dialect:      MySQL,
			expected:     "`category` IN (?)",
			expectedArgs: []any{"electronics"},
		},
		{
			name:         "empty values",
			column:       "id",
			values:       []any{},
			dialect:      Postgres,
			expected:     "1 = 0",
			expectedArgs: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			condition := &InCondition{Column: tt.column, Values: tt.values}
			argIndex := 0
			sql, args := condition.Build(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			assert.Equal(t, tt.expectedArgs, args)
		})
	}
}

func TestNotInCondition_Build(t *testing.T) {
	tests := []struct {
		name         string
		column       any
		values       []any
		dialect      Dialect
		expected     string
		expectedArgs []any
	}{
		{
			name:         "multiple values",
			column:       "role",
			values:       []any{"admin", "moderator"},
			dialect:      Postgres,
			expected:     `"role" NOT IN ($1, $2)`,
			expectedArgs: []any{"admin", "moderator"},
		},
		{
			name:         "empty values",
			column:       "id",
			values:       []any{},
			dialect:      MySQL,
			expected:     "1 = 1",
			expectedArgs: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			condition := &NotInCondition{Column: tt.column, Values: tt.values}
			argIndex := 0
			sql, args := condition.Build(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			assert.Equal(t, tt.expectedArgs, args)
		})
	}
}

func TestLikeCondition_Build(t *testing.T) {
	condition := &LikeCondition{Column: "name", Value: "%john%"}
	argIndex := 0
	sql, args := condition.Build(Postgres, &argIndex)

	expected := `"name" LIKE $1`
	assert.Equal(t, expected, sql)
	assert.Equal(t, []any{"%john%"}, args)
}

func TestNotLikeCondition_Build(t *testing.T) {
	condition := &NotLikeCondition{Column: "email", Value: "%@spam.com"}
	argIndex := 0
	sql, args := condition.Build(MySQL, &argIndex)

	expected := "`email` NOT LIKE ?"
	assert.Equal(t, expected, sql)
	assert.Equal(t, []any{"%@spam.com"}, args)
}

func TestIsNullCondition_Build(t *testing.T) {
	condition := &IsNullCondition{Column: "deleted_at"}
	argIndex := 0
	sql, args := condition.Build(Postgres, &argIndex)

	expected := `"deleted_at" IS NULL`
	assert.Equal(t, expected, sql)
	assert.Empty(t, args)
}

func TestIsNotNullCondition_Build(t *testing.T) {
	condition := &IsNotNullCondition{Column: "updated_at"}
	argIndex := 0
	sql, args := condition.Build(MySQL, &argIndex)

	expected := "`updated_at` IS NOT NULL"
	assert.Equal(t, expected, sql)
	assert.Empty(t, args)
}

func TestBetweenCondition_Build(t *testing.T) {
	condition := &BetweenCondition{Column: "price", Start: 10, End: 100}
	argIndex := 0
	sql, args := condition.Build(Postgres, &argIndex)

	expected := `"price" BETWEEN $1 AND $2`
	assert.Equal(t, expected, sql)
	assert.Equal(t, []any{10, 100}, args)
}

func TestNotBetweenCondition_Build(t *testing.T) {
	condition := &NotBetweenCondition{Column: "age", Start: 18, End: 65}
	argIndex := 0
	sql, args := condition.Build(MySQL, &argIndex)

	expected := "`age` NOT BETWEEN ? AND ?"
	assert.Equal(t, expected, sql)
	assert.Equal(t, []any{18, 65}, args)
}

func TestNotCondition_Build(t *testing.T) {
	innerCondition := &EqCondition{Column: "status", Value: "active"}
	condition := &NotCondition{Condition: innerCondition}
	argIndex := 0
	sql, args := condition.Build(Postgres, &argIndex)

	expected := `NOT ("status" = $1)`
	assert.Equal(t, expected, sql)
	assert.Equal(t, []any{"active"}, args)
}

func TestOrCondition_Build(t *testing.T) {
	tests := []struct {
		name         string
		conditions   []Condition
		dialect      Dialect
		expected     string
		expectedArgs []any
	}{
		{
			name: "multiple conditions",
			conditions: []Condition{
				&EqCondition{Column: "status", Value: "active"},
				&EqCondition{Column: "role", Value: "admin"},
			},
			dialect:      Postgres,
			expected:     `("status" = $1 OR "role" = $2)`,
			expectedArgs: []any{"active", "admin"},
		},
		{
			name:         "empty conditions",
			conditions:   []Condition{},
			dialect:      MySQL,
			expected:     "1 = 1",
			expectedArgs: []any{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			condition := &OrCondition{Conditions: tt.conditions}
			argIndex := 0
			sql, args := condition.Build(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			assert.Equal(t, tt.expectedArgs, args)
		})
	}
}

func TestAndCondition_Build(t *testing.T) {
	tests := []struct {
		name         string
		conditions   []Condition
		dialect      Dialect
		expected     string
		expectedArgs []any
	}{
		{
			name: "multiple conditions",
			conditions: []Condition{
				&EqCondition{Column: "status", Value: "active"},
				&GtCondition{Column: "age", Value: 18},
			},
			dialect:      Postgres,
			expected:     `("status" = $1 AND "age" > $2)`,
			expectedArgs: []any{"active", 18},
		},
		{
			name:         "empty conditions",
			conditions:   []Condition{},
			dialect:      MySQL,
			expected:     "1 = 1",
			expectedArgs: []any{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			condition := &AndCondition{Conditions: tt.conditions}
			argIndex := 0
			sql, args := condition.Build(tt.dialect, &argIndex)

			assert.Equal(t, tt.expected, sql)
			assert.Equal(t, tt.expectedArgs, args)
		})
	}
}

// Test factory functions
func TestEq(t *testing.T) {
	condition := Eq("name", "John")
	eqCond, ok := condition.(*EqCondition)
	assert.True(t, ok, "Eq() should return *EqCondition")
	assert.Equal(t, "name", eqCond.Column)
	assert.Equal(t, "John", eqCond.Value)
}

func TestNe(t *testing.T) {
	condition := Ne("status", "inactive")
	neCond, ok := condition.(*NotEqCondition)
	assert.True(t, ok, "Ne() should return *NotEqCondition")
	assert.Equal(t, "status", neCond.Column)
	assert.Equal(t, "inactive", neCond.Value)
}

func TestGt(t *testing.T) {
	condition := Gt("age", 18)
	gtCond, ok := condition.(*GtCondition)
	assert.True(t, ok, "Gt() should return *GtCondition")
	assert.Equal(t, "age", gtCond.Column)
	assert.Equal(t, 18, gtCond.Value)
}

func TestGe(t *testing.T) {
	condition := Ge("score", 100)
	geCond, ok := condition.(*GteCondition)
	assert.True(t, ok, "Ge() should return *GteCondition")
	assert.Equal(t, "score", geCond.Column)
	assert.Equal(t, 100, geCond.Value)
}

func TestLt(t *testing.T) {
	condition := Lt("price", 50)
	ltCond, ok := condition.(*LtCondition)
	assert.True(t, ok, "Lt() should return *LtCondition")
	assert.Equal(t, "price", ltCond.Column)
	assert.Equal(t, 50, ltCond.Value)
}

func TestLe(t *testing.T) {
	condition := Le("quantity", 10)
	leCond, ok := condition.(*LteCondition)
	assert.True(t, ok, "Le() should return *LteCondition")
	assert.Equal(t, "quantity", leCond.Column)
	assert.Equal(t, 10, leCond.Value)
}

func TestIn(t *testing.T) {
	condition := In("status", "active", "pending", "completed")
	inCond, ok := condition.(*InCondition)
	assert.True(t, ok, "In() should return *InCondition")
	assert.Equal(t, "status", inCond.Column)
	assert.Equal(t, []any{"active", "pending", "completed"}, inCond.Values)
}

func TestNotIn(t *testing.T) {
	condition := NotIn("role", "admin", "moderator")
	notInCond, ok := condition.(*NotInCondition)
	assert.True(t, ok, "NotIn() should return *NotInCondition")
	assert.Equal(t, "role", notInCond.Column)
	assert.Equal(t, []any{"admin", "moderator"}, notInCond.Values)
}

func TestLike(t *testing.T) {
	condition := Like("name", "%john%")
	likeCond, ok := condition.(*LikeCondition)
	assert.True(t, ok, "Like() should return *LikeCondition")
	assert.Equal(t, "name", likeCond.Column)
	assert.Equal(t, "%john%", likeCond.Value)
}

func TestNotLike(t *testing.T) {
	condition := NotLike("email", "%@spam.com")
	notLikeCond, ok := condition.(*NotLikeCondition)
	assert.True(t, ok, "NotLike() should return *NotLikeCondition")
	assert.Equal(t, "email", notLikeCond.Column)
	assert.Equal(t, "%@spam.com", notLikeCond.Value)
}

func TestIsNull(t *testing.T) {
	condition := IsNull("deleted_at")
	isNullCond, ok := condition.(*IsNullCondition)
	assert.True(t, ok, "IsNull() should return *IsNullCondition")
	assert.Equal(t, "deleted_at", isNullCond.Column)
}

func TestIsNotNull(t *testing.T) {
	condition := IsNotNull("updated_at")
	isNotNullCond, ok := condition.(*IsNotNullCondition)
	assert.True(t, ok, "IsNotNull() should return *IsNotNullCondition")
	assert.Equal(t, "updated_at", isNotNullCond.Column)
}

func TestBetween(t *testing.T) {
	condition := Between("price", 10, 100)
	betweenCond, ok := condition.(*BetweenCondition)
	assert.True(t, ok, "Between() should return *BetweenCondition")
	assert.Equal(t, "price", betweenCond.Column)
	assert.Equal(t, 10, betweenCond.Start)
	assert.Equal(t, 100, betweenCond.End)
}

func TestNotBetween(t *testing.T) {
	condition := NotBetween("age", 18, 65)
	notBetweenCond, ok := condition.(*NotBetweenCondition)
	assert.True(t, ok, "NotBetween() should return *NotBetweenCondition")
	assert.Equal(t, "age", notBetweenCond.Column)
	assert.Equal(t, 18, notBetweenCond.Start)
	assert.Equal(t, 65, notBetweenCond.End)
}

func TestNot(t *testing.T) {
	innerCondition := Eq("status", "active")
	condition := Not(innerCondition)
	notCond, ok := condition.(*NotCondition)
	assert.True(t, ok, "Not() should return *NotCondition")
	assert.Equal(t, innerCondition, notCond.Condition)
}

func TestOr(t *testing.T) {
	condition1 := Eq("status", "active")
	condition2 := Eq("role", "admin")
	condition := Or(condition1, condition2)
	orCond, ok := condition.(*OrCondition)
	assert.True(t, ok, "Or() should return *OrCondition")
	assert.Len(t, orCond.Conditions, 2)
	assert.Equal(t, condition1, orCond.Conditions[0])
	assert.Equal(t, condition2, orCond.Conditions[1])
}

func TestAnd(t *testing.T) {
	condition1 := Eq("status", "active")
	condition2 := Gt("age", 18)
	condition := And(condition1, condition2)
	andCond, ok := condition.(*AndCondition)
	assert.True(t, ok, "And() should return *AndCondition")
	assert.Len(t, andCond.Conditions, 2)
	assert.Equal(t, condition1, andCond.Conditions[0])
	assert.Equal(t, condition2, andCond.Conditions[1])
}

func TestBuildColumnRef(t *testing.T) {
	tests := []struct {
		name     string
		column   any
		dialect  Dialect
		expected string
	}{
		{
			name:     "string column",
			column:   "name",
			dialect:  Postgres,
			expected: `"name"`,
		},
		{
			name:     "string column with MySQL",
			column:   "user_id",
			dialect:  MySQL,
			expected: "`user_id`",
		},
		{
			name:     "expression column",
			column:   Raw("COUNT(*)"),
			dialect:  Postgres,
			expected: "COUNT(*)",
		},
		{
			name:     "other type",
			column:   123,
			dialect:  Postgres,
			expected: `"123"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildColumnRef(tt.column, tt.dialect)
			assert.Equal(t, tt.expected, result)
		})
	}
}
