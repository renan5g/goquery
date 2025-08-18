package goquery

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewQueryBuilder(t *testing.T) {
	mockExecutor := &MockExecutor{}

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})
	assert.NotNil(t, qb)

	impl, ok := qb.(*QueryBuilderImpl)
	assert.True(t, ok)
	assert.Equal(t, mockExecutor, impl.executor)
	assert.NotNil(t, impl.dialect)
	assert.IsType(t, &PostgreSQLDialect{}, impl.dialect)
}

func TestQueryBuilder_Table(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	table := qb.Table("users")
	assert.NotNil(t, table)

	tableImpl, ok := table.(*TableImpl)
	assert.True(t, ok)
	assert.Equal(t, "users", tableImpl.TableName)
	assert.Equal(t, "", tableImpl.Alias)
}

func TestQueryBuilder_Select(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Select("id", "name")
	assert.NotNil(t, query)

	selectImpl, ok := query.(*SelectQueryImpl)
	assert.True(t, ok)
	assert.Len(t, selectImpl.selectCols, 2)
}

func TestQueryBuilder_Insert(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Insert("users")
	assert.NotNil(t, query)

	_, ok := query.(*InsertQueryImpl)
	assert.True(t, ok)
}

func TestQueryBuilder_Update(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Update("users")
	assert.NotNil(t, query)

	_, ok := query.(*UpdateQueryImpl)
	assert.True(t, ok)
}

func TestQueryBuilder_Delete(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Delete()
	assert.NotNil(t, query)

	_, ok := query.(*DeleteQueryImpl)
	assert.True(t, ok)
}

func TestQueryBuilder_Raw(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Raw("SELECT 1")
	assert.NotNil(t, query)

	rawImpl, ok := query.(*RawQueryImpl)
	assert.True(t, ok)
	assert.Equal(t, "SELECT 1", rawImpl.sql)
	assert.Empty(t, rawImpl.args)
}

func TestQueryBuilder_With(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	subquery := qb.Select("*").From("posts")
	query := qb.With("recent_posts", subquery)

	assert.NotNil(t, query)

	selectImpl, ok := query.(*SelectQueryImpl)
	assert.True(t, ok)
	assert.Len(t, selectImpl.ctes, 1)
	assert.Contains(t, selectImpl.ctes, "recent_posts")
}

func TestQueryBuilderCreation(t *testing.T) {
	mockExecutor := &MockExecutor{}

	t.Run("NewQueryBuilder with explicit dialect", func(t *testing.T) {
		qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

		assert.NotNil(t, qb)

		query := qb.Select("id").From("users")
		sql, _ := query.Build()
		assert.Contains(t, sql, "SELECT")
		assert.Contains(t, sql, "FROM")
	})

	t.Run("NewQueryBuilderWithDialect with DialectExecutor", func(t *testing.T) {
		qb := NewQueryBuilderWithDialect(mockExecutor)

		assert.NotNil(t, qb)

		query := qb.Select("id").From("users")
		sql, _ := query.Build()
		assert.Contains(t, sql, "SELECT")
		assert.Contains(t, sql, "FROM")
	})

	t.Run("NewQueryBuilderWithDialect with simple executor", func(t *testing.T) {
		simpleExecutor := &SimpleExecutor{}

		qb := NewQueryBuilderWithDialect(simpleExecutor)

		assert.NotNil(t, qb)

		query := qb.Select("id").From("users")
		sql, _ := query.Build()
		assert.Contains(t, sql, "SELECT")
		assert.Contains(t, sql, "FROM")
	})
}

type SimpleExecutor struct{}

func (s *SimpleExecutor) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	return nil, nil
}

func (s *SimpleExecutor) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	return nil
}

func (s *SimpleExecutor) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	return nil, nil
}
