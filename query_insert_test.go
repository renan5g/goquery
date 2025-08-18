package goquery

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestInsertQuery_BasicInsert(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Insert("users").Values(map[string]any{
		"name":  "John",
		"email": "john@example.com",
	})

	sql, args := query.Build()

	assert.Contains(t, sql, `INSERT INTO "users"`)
	assert.Contains(t, sql, `VALUES`)
	assert.Len(t, args, 2)
	assert.Contains(t, args, "John")
	assert.Contains(t, args, "john@example.com")
}

func TestInsertQuery_WithColumns(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Insert("users").
		Columns("name", "email").
		Values([]any{"John", "john@example.com"})

	sql, args := query.Build()

	assert.Equal(t, `INSERT INTO "users" ("email", "name") VALUES ($2, $3)`, sql)
	assert.Equal(t, []any{"John", "john@example.com"}, args)
}

func TestInsertQuery_FromStruct(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	user := struct {
		Name  string `db:"name"`
		Email string `db:"email"`
	}{
		Name:  "John",
		Email: "john@example.com",
	}

	query := qb.Insert("users").Values(user)
	sql, args := query.Build()

	assert.Contains(t, sql, `INSERT INTO "users"`)
	assert.Contains(t, sql, `VALUES`)
	assert.Len(t, args, 2)
}

func TestInsertQuery_WithReturning(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Insert("users").
		Values(map[string]any{"name": "John"}).
		Returning("id", "created_at")

	sql, args := query.Build()

	expectedSQL := `INSERT INTO "users" ("name") VALUES ($2) RETURNING "id", "created_at"`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{"John"}, args)
}

func TestInsertQuery_WithOnConflict(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Insert("users").
		Values(map[string]any{"name": "John"}).
		OnConflict("DO NOTHING")

	sql, args := query.Build()

	expectedSQL := `INSERT INTO "users" ("name") VALUES ($2) ON CONFLICT DO NOTHING`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{"John"}, args)
}

func TestInsertQuery_Exec(t *testing.T) {
	mockExecutor := &MockExecutor{}
	mockResult := &MockResult{}

	mockExecutor.On("ExecContext", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
		Return(mockResult, nil)
	mockResult.On("RowsAffected").Return(int64(1), nil)

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})
	query := qb.Insert("users").Values(map[string]any{"name": "John"})

	result, err := query.Exec(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, result)

	affected, _ := result.RowsAffected()
	assert.Equal(t, int64(1), affected)

	mockExecutor.AssertExpectations(t)
	mockResult.AssertExpectations(t)
}

func TestInsertQuery_Scan(t *testing.T) {
	mockExecutor := &MockExecutor{}
	mockRow := &MockRow{}

	mockExecutor.On("QueryRowContext", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
		Return(mockRow)
	mockRow.On("Scan", mock.Anything).Return(nil)

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})
	query := qb.Insert("users").
		Values(map[string]any{"name": "John"}).
		Returning("id")

	var id int64
	err := query.Scan(context.Background(), &id)
	assert.NoError(t, err)

	mockExecutor.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestInsertQuery_SortedKeys(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	t.Run("INSERT with sorted keys", func(t *testing.T) {
		values := map[string]any{
			"zebra":  "value1",
			"apple":  "value2",
			"banana": "value3",
			"cherry": "value4",
			"dragon": "value5",
		}

		query := qb.Insert("users").Values(values)
		sql, args := query.Build()

		assert.Contains(t, sql, "INSERT INTO \"users\"")
		assert.Contains(t, sql, "(\"apple\", \"banana\", \"cherry\", \"dragon\", \"zebra\")")
		assert.Contains(t, sql, "VALUES ($2, $3, $4, $5, $6)")

		assert.Len(t, args, 5)
		assert.Equal(t, "value2", args[0])
		assert.Equal(t, "value3", args[1])
		assert.Equal(t, "value4", args[2])
		assert.Equal(t, "value5", args[3])
		assert.Equal(t, "value1", args[4])
	})

	t.Run("INSERT with sorted Columns()", func(t *testing.T) {
		query := qb.Insert("users").
			Columns("zebra", "apple", "banana", "cherry", "dragon").
			Values([]any{"value1", "value2", "value3", "value4", "value5"})

		sql, args := query.Build()

		assert.Contains(t, sql, "(\"apple\", \"banana\", \"cherry\", \"dragon\", \"zebra\")")
		assert.Contains(t, sql, "VALUES ($2, $3, $4, $5, $6)")

		assert.Len(t, args, 5)
		assert.Equal(t, "value1", args[0])
		assert.Equal(t, "value2", args[1])
		assert.Equal(t, "value3", args[2])
		assert.Equal(t, "value4", args[3])
		assert.Equal(t, "value5", args[4])
	})

	t.Run("INSERT with multiple rows maintains consistent order", func(t *testing.T) {
		values1 := map[string]any{
			"zebra": "value1",
			"apple": "value2",
		}
		values2 := map[string]any{
			"apple": "value4",
			"zebra": "value3",
		}

		query := qb.Insert("users").
			Values(values1).
			Values(values2)

		sql, args := query.Build()

		assert.Contains(t, sql, "(\"apple\", \"zebra\")")
		assert.Contains(t, sql, "VALUES ($2, $3), ($4, $5)")

		assert.Len(t, args, 4)
		assert.Equal(t, "value2", args[0])
		assert.Equal(t, "value1", args[1])
		assert.Equal(t, "value4", args[2])
		assert.Equal(t, "value3", args[3])
	})

	t.Run("INSERT with struct maintains consistent order", func(t *testing.T) {
		type TestStruct struct {
			Zebra  string `db:"zebra"`
			Apple  string `db:"apple"`
			Banana string `db:"banana"`
		}

		data := TestStruct{
			Zebra:  "value1",
			Apple:  "value2",
			Banana: "value3",
		}

		query := qb.Insert("users").Values(data)
		sql, args := query.Build()

		assert.Contains(t, sql, "(\"apple\", \"banana\", \"zebra\")")
		assert.Contains(t, sql, "VALUES ($2, $3, $4)")

		assert.Len(t, args, 3)
		assert.Equal(t, "value2", args[0])
		assert.Equal(t, "value3", args[1])
		assert.Equal(t, "value1", args[2])
	})
}
