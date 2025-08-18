package goquery

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUpdateQuery_BasicUpdate(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Update("users").
		Set("name", "John Updated").
		Where(Eq("id", 1))

	sql, args := query.Build()

	assert.Contains(t, sql, `UPDATE "users" SET "name" = `)
	assert.Contains(t, sql, `WHERE "id" = `)
	assert.Equal(t, []any{"John Updated", 1}, args)
}

func TestUpdateQuery_SetMap(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	updates := map[string]any{
		"name":  "John Updated",
		"email": "john.updated@example.com",
	}

	query := qb.Update("users").
		Values(updates).
		Where(Eq("id", 1))

	sql, args := query.Build()

	assert.Contains(t, sql, `UPDATE "users" SET`)
	assert.Contains(t, sql, `"name" = `)
	assert.Contains(t, sql, `"email" = `)
	assert.Contains(t, sql, `WHERE "id" = `)
	assert.Len(t, args, 3)
	assert.Contains(t, args, "John Updated")
	assert.Contains(t, args, "john.updated@example.com")
	assert.Contains(t, args, 1)
}

func TestUpdateQuery_SetFromStruct(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	user := struct {
		Name  string `db:"name"`
		Email string `db:"email"`
	}{
		Name:  "John Updated",
		Email: "john.updated@example.com",
	}

	query := qb.Update("users").
		Values(user).
		Where(Eq("id", 1))

	sql, args := query.Build()

	assert.Contains(t, sql, `UPDATE "users" SET`)
	assert.Contains(t, sql, `WHERE "id" = `)
	assert.Len(t, args, 3)
}

func TestUpdateQuery_WithReturning(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Update("users").
		Set("name", "John Updated").
		Where(Eq("id", 1)).
		Returning("id", "name", "updated_at")

	sql, args := query.Build()

	assert.Contains(t, sql, `UPDATE "users" SET "name" = `)
	assert.Contains(t, sql, `WHERE "id" = `)
	assert.Contains(t, sql, `RETURNING "id", "name", "updated_at"`)
	assert.Equal(t, []any{"John Updated", 1}, args)
}

func TestUpdateQuery_MultipleConditions(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Update("users").
		Set("active", false).
		Where(Eq("role", "admin"), Gt("last_login", "2023-01-01"))

	sql, args := query.Build()

	assert.Contains(t, sql, `UPDATE "users" SET "active" = `)
	assert.Contains(t, sql, `WHERE (`)
	assert.Contains(t, sql, `"role" = `)
	assert.Contains(t, sql, `"last_login" > `)
	assert.Equal(t, []any{false, "admin", "2023-01-01"}, args)
}

func TestUpdateQuery_Exec(t *testing.T) {
	mockExecutor := &MockExecutor{}
	mockResult := &MockResult{}

	mockExecutor.On("ExecContext", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
		Return(mockResult, nil)
	mockResult.On("RowsAffected").Return(int64(1), nil)

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})
	query := qb.Update("users").
		Set("name", "John Updated").
		Where(Eq("id", 1))

	result, err := query.Exec(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, result)

	affected, _ := result.RowsAffected()
	assert.Equal(t, int64(1), affected)

	mockExecutor.AssertExpectations(t)
	mockResult.AssertExpectations(t)
}

func TestUpdateQuery_Scan(t *testing.T) {
	mockExecutor := &MockExecutor{}
	mockRow := &MockRow{}

	mockExecutor.On("QueryRowContext", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
		Return(mockRow)
	mockRow.On("Scan", mock.Anything).Return(nil)

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})
	query := qb.Update("users").
		Set("name", "John Updated").
		Where(Eq("id", 1)).
		Returning("id", "name")

	var id int64
	var name string
	err := query.Scan(context.Background(), []any{&id, &name})
	assert.NoError(t, err)

	mockExecutor.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestUpdateQuery_SortedKeys(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	t.Run("UPDATE with sorted SetMap()", func(t *testing.T) {
		values := map[string]any{
			"zebra":  "value1",
			"apple":  "value2",
			"banana": "value3",
			"cherry": "value4",
			"dragon": "value5",
		}

		query := qb.Update("users").Values(values)
		sql, args := query.Build()

		assert.Contains(t, sql, "UPDATE \"users\"")
		assert.Contains(t, sql, "SET \"apple\" = $2, \"banana\" = $3, \"cherry\" = $4, \"dragon\" = $5, \"zebra\" = $6")

		assert.Len(t, args, 5)
		assert.Equal(t, "value2", args[0])
		assert.Equal(t, "value3", args[1])
		assert.Equal(t, "value4", args[2])
		assert.Equal(t, "value5", args[3])
		assert.Equal(t, "value1", args[4])
	})

	t.Run("UPDATE with individual Set() maintains order", func(t *testing.T) {
		query := qb.Update("users").
			Set("zebra", "value1").
			Set("apple", "value2").
			Set("banana", "value3")

		sql, args := query.Build()

		assert.Contains(t, sql, "SET \"apple\" = $2, \"banana\" = $3, \"zebra\" = $4")

		assert.Len(t, args, 3)
		assert.Equal(t, "value2", args[0])
		assert.Equal(t, "value3", args[1])
		assert.Equal(t, "value1", args[2])
	})

	t.Run("UPDATE with sorted SetFromStruct()", func(t *testing.T) {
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

		query := qb.Update("users").Values(data)
		sql, args := query.Build()

		assert.Contains(t, sql, "SET \"apple\" = $2, \"banana\" = $3, \"zebra\" = $4")

		assert.Len(t, args, 3)
		assert.Equal(t, "value2", args[0])
		assert.Equal(t, "value3", args[1])
		assert.Equal(t, "value1", args[2])
	})

	t.Run("UPDATE with chained WHERE and sorted keys", func(t *testing.T) {
		values := map[string]any{
			"zebra": "value1",
			"apple": "value2",
		}

		query := qb.Update("users").
			Values(values).
			Where(Eq("id", 1)).
			Where(Eq("active", true))

		sql, args := query.Build()

		assert.Contains(t, sql, "SET \"apple\" = $2, \"zebra\" = $3")
		assert.Contains(t, sql, "WHERE (\"id\" = $3 AND \"active\" = $4)")

		assert.Len(t, args, 4)
		assert.Equal(t, "value2", args[0])
		assert.Equal(t, "value1", args[1])
		assert.Equal(t, 1, args[2])
		assert.Equal(t, true, args[3])
	})

	t.Run("UPDATE with RETURNING and sorted keys", func(t *testing.T) {
		values := map[string]any{
			"zebra": "value1",
			"apple": "value2",
		}

		query := qb.Update("users").
			Values(values).
			Where(Eq("id", 1)).
			Returning("zebra", "apple")

		sql, args := query.Build()

		assert.Contains(t, sql, "SET \"apple\" = $2, \"zebra\" = $3")
		assert.Contains(t, sql, "WHERE \"id\" = $3")
		assert.Contains(t, sql, "RETURNING \"zebra\", \"apple\"")

		assert.Len(t, args, 3)
		assert.Equal(t, "value2", args[0])
		assert.Equal(t, "value1", args[1])
		assert.Equal(t, 1, args[2])
	})

	t.Run("Consistency between multiple executions", func(t *testing.T) {
		values := map[string]any{
			"zebra":  "value1",
			"apple":  "value2",
			"banana": "value3",
			"cherry": "value4",
			"dragon": "value5",
		}

		results := make([]string, 3)
		for i := 0; i < 3; i++ {
			query := qb.Update("users").Values(values)
			sql, _ := query.Build()
			results[i] = sql
		}

		for i := 1; i < len(results); i++ {
			assert.Equal(t, results[0], results[i], "SQL deve ser consistente entre execuções")
		}

		expectedSQL := "UPDATE \"users\" SET \"apple\" = $2, \"banana\" = $3, \"cherry\" = $4, \"dragon\" = $5, \"zebra\" = $6"
		assert.Contains(t, results[0], expectedSQL)
	})
}
