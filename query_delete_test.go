package goquery

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestDeleteQuery_BasicDelete(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Delete().
		From("users").
		Where(Eq("id", 1))

	sql, args := query.Build()

	expectedSQL := `DELETE FROM "users" WHERE "id" = $1`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{1}, args)
}

func TestDeleteQuery_WithMultipleConditions(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Delete().
		From("users").
		Where(Eq("active", false), Lt("last_login", "2023-01-01"))

	sql, args := query.Build()

	expectedSQL := `DELETE FROM "users" WHERE ("active" = $1 AND "last_login" < $2)`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{false, "2023-01-01"}, args)
}

func TestDeleteQuery_WithReturning(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Delete().
		From("users").
		Where(Eq("id", 1)).
		Returning("id", "name")

	sql, args := query.Build()

	expectedSQL := `DELETE FROM "users" WHERE "id" = $1 RETURNING "id", "name"`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{1}, args)
}

func TestDeleteQuery_FromTableType(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	usersTable := NewTable("users")
	query := qb.Delete().
		From(usersTable).
		Where(Eq("active", false))

	sql, args := query.Build()

	expectedSQL := `DELETE FROM "users" WHERE "active" = $1`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{false}, args)
}

func TestDeleteQuery_WithoutWhere(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Delete().From("temp_data")
	sql, args := query.Build()

	expectedSQL := `DELETE FROM "temp_data"`
	assert.Equal(t, expectedSQL, sql)
	assert.Empty(t, args)
}

func TestDeleteQuery_Exec(t *testing.T) {
	mockExecutor := &MockExecutor{}
	mockResult := &MockResult{}

	mockExecutor.On("ExecContext", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
		Return(mockResult, nil)
	mockResult.On("RowsAffected").Return(int64(3), nil)

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})
	query := qb.Delete().
		From("users").
		Where(Eq("active", false))

	result, err := query.Exec(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, result)

	affected, _ := result.RowsAffected()
	assert.Equal(t, int64(3), affected)

	mockExecutor.AssertExpectations(t)
	mockResult.AssertExpectations(t)
}

func TestDeleteQuery_Scan(t *testing.T) {
	mockExecutor := &MockExecutor{}
	mockRow := &MockRow{}

	mockExecutor.On("QueryRowContext", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
		Return(mockRow)
	mockRow.On("Scan", mock.Anything).Return(nil)

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})
	query := qb.Delete().
		From("users").
		Where(Eq("id", 1)).
		Returning("name")

	var names []any
	err := query.Scan(context.Background(), &names)
	assert.NoError(t, err)

	mockExecutor.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestDeleteQuery_ScanInto(t *testing.T) {
	mockExecutor := &MockExecutor{}
	mockRows := &MockRows{}

	mockExecutor.On("QueryContext", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
		Return(mockRows, nil)
	mockRows.On("Close").Return(nil)
	mockRows.On("Columns").Return([]string{"id", "name"}, nil)
	mockRows.On("Next").Return(true).Once()
	mockRows.On("Next").Return(false)
	mockRows.On("Scan", mock.Anything).Return(nil)
	mockRows.On("Err").Return(nil)
	mockRows.On("Scan", mock.Anything).Return(nil)

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})
	query := qb.Delete().
		From("users").
		Where(Eq("active", false)).
		Returning("id", "name")

	var users []struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}

	err := query.Scan(context.Background(), &users)
	assert.NoError(t, err)

	mockExecutor.AssertExpectations(t)
	mockRows.AssertExpectations(t)
}
