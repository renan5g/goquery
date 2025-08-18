package goquery

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSelectQuery_BasicSelect(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Select("id", "name", "email").From("users")
	sql, args := query.Build()

	expectedSQL := `SELECT "id", "name", "email" FROM "users"`
	assert.Equal(t, expectedSQL, sql)
	assert.Empty(t, args)
}

func TestSelectQuery_SelectAll(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Select("*").From("users")
	sql, args := query.Build()

	expectedSQL := `SELECT * FROM "users"`
	assert.Equal(t, expectedSQL, sql)
	assert.Empty(t, args)
}

func TestSelectQuery_WithWhere(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Select("*").
		From("users").
		Where(Eq("active", true))

	sql, args := query.Build()

	expectedSQL := `SELECT * FROM "users" WHERE "active" = $1`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{true}, args)
}

func TestSelectQuery_WithJoins(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Select("u.name", "p.title").
		From("users u").
		LeftJoin("posts p", "u.id = p.user_id")

	sql, args := query.Build()

	expectedSQL := `SELECT "u.name", "p.title" FROM "users u" LEFT JOIN "posts p" ON u.id = p.user_id`
	assert.Equal(t, expectedSQL, sql)
	assert.Empty(t, args)
}

func TestSelectQuery_WithSubquery(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	posts := NewTable("posts")
	subquery := qb.Select(Count("*")).
		From(posts).
		Where(Eq("user_id", Raw("users.id")))

	query := qb.Select("users.name", subquery.As("post_count")).
		From("users")

	sql, args := query.Build()

	assert.Contains(t, sql, `SELECT "users.name"`)
	assert.Contains(t, sql, `(SELECT COUNT(*) FROM "posts"`)
	assert.Contains(t, sql, `AS "post_count"`)
	assert.Contains(t, sql, `FROM "users"`)
	assert.Len(t, args, 1)
}

func TestSelectQuery_WithDistinct(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Select("name", "email").
		From("users").
		Distinct().
		Where(Eq("active", true))

	sql, args := query.Build()

	expectedSQL := `SELECT DISTINCT "name", "email" FROM "users" WHERE "active" = $1`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{true}, args)
}

func TestSelectQuery_WithOrderBy(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	t.Run("single column ascending", func(t *testing.T) {
		query := qb.Select("*").From("users").OrderBy("name")
		sql, args := query.Build()
		assert.Equal(t, `SELECT * FROM "users" ORDER BY "name" ASC`, sql)
		assert.Empty(t, args)
	})

	t.Run("single column descending", func(t *testing.T) {
		query := qb.Select("*").From("users").OrderBy(Desc("name"))
		sql, args := query.Build()
		assert.Equal(t, `SELECT * FROM "users" ORDER BY "name" DESC`, sql)
		assert.Empty(t, args)
	})

	t.Run("multiple columns mixed", func(t *testing.T) {
		query := qb.Select("*").From("users").OrderBy(Asc("name"), Desc("age"))
		sql, args := query.Build()
		assert.Equal(t, `SELECT * FROM "users" ORDER BY "name" ASC, "age" DESC`, sql)
		assert.Empty(t, args)
	})
}

func TestSelectQuery_WithLimitOffset(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	query := qb.Select("*").
		From("users").
		OrderBy("name").
		Limit(10).
		Offset(20)

	sql, args := query.Build()

	expectedSQL := `SELECT * FROM "users" ORDER BY "name" ASC LIMIT 10 OFFSET 20`
	assert.Equal(t, expectedSQL, sql)
	assert.Empty(t, args)
}

func TestSelectQuery_WithUnion(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	activeUsers := qb.Select("id", "name", "email").
		From("users").
		Where(Eq("active", true))

	adminUsers := qb.Select("id", "name", "email").
		From("users").
		Where(Eq("role", "admin"))

	query := activeUsers.Union(adminUsers)
	sql, args := query.Build()

	expectedSQL := `SELECT "id", "name", "email" FROM "users" WHERE "active" = $1 UNION SELECT "id", "name", "email" FROM "users" WHERE "role" = $2`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{true, "admin"}, args)
}

func TestSelectQuery_WithUnionAll(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	activeUsers := qb.Select("id", "name", "email").
		From("users").
		Where(Eq("active", true))

	adminUsers := qb.Select("id", "name", "email").
		From("users").
		Where(Eq("role", "admin"))

	query := activeUsers.UnionAll(adminUsers)
	sql, args := query.Build()

	expectedSQL := `SELECT "id", "name", "email" FROM "users" WHERE "active" = $1 UNION ALL SELECT "id", "name", "email" FROM "users" WHERE "role" = $2`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{true, "admin"}, args)
}

func TestSelectQuery_Clone(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	original := qb.Select("*").
		From("users").
		Where(Eq("active", true)).
		Distinct().
		OrderBy("name").
		Limit(10)

	cloned := original.Clone()

	originalSQL, _ := original.Build()
	clonedSQL, _ := cloned.Build()
	assert.Equal(t, originalSQL, clonedSQL)

	original.Where(Eq("role", "admin"))

	newOriginalSQL, _ := original.Build()
	newClonedSQL, _ := cloned.Build()

	assert.Contains(t, newOriginalSQL, `"role" = `)
	assert.NotContains(t, newClonedSQL, `"role" = `)
	assert.Equal(t, clonedSQL, newClonedSQL)
}

func TestSelectQuery_Execution(t *testing.T) {
	mockExecutor := &MockExecutor{}
	mockRows := &MockRows{}
	mockRow := &MockRow{}

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})
	query := qb.Select("*").From("users").Where(Eq("active", true))

	t.Run("Query execution", func(t *testing.T) {
		mockExecutor.On("QueryContext", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
			Return(mockRows, nil).Once()

		rows, err := query.Query(context.Background())
		assert.NoError(t, err)
		assert.NotNil(t, rows)
	})

	t.Run("QueryRow execution", func(t *testing.T) {
		mockExecutor.On("QueryRowContext", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
			Return(mockRow).Once()

		row := query.QueryRow(context.Background())
		assert.NotNil(t, row)
	})

	t.Run("Scan execution", func(t *testing.T) {
		mockExecutor.On("QueryRowContext", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
			Return(mockRow).Once()
		mockRow.On("Scan", mock.Anything).Return(nil).Once()

		var id int
		err := query.Scan(context.Background(), &id)
		assert.NoError(t, err)
	})
}

func TestSelectQuery_WhereChaining(t *testing.T) {
	mockExecutor := &MockExecutor{}

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	t.Run("Simple chained WHERE", func(t *testing.T) {
		query := qb.Select("id", "name").
			From("users").
			Where(Eq("active", true)).
			Where(Gt("id", 10))

		sql, args := query.Build()

		assert.Equal(t, `SELECT "id", "name" FROM "users" WHERE ("active" = $1 AND "id" > $2)`, sql)
		assert.Len(t, args, 2)
		assert.Equal(t, true, args[0])
		assert.Equal(t, 10, args[1])
	})

	t.Run("WHERE with multiple conditions in one call", func(t *testing.T) {
		query := qb.Select("id", "name").
			From("users").
			Where(
				Eq("active", true),
				Gt("id", 10),
				Like("name", "John%"),
			)

		sql, args := query.Build()

		assert.Equal(t, `SELECT "id", "name" FROM "users" WHERE ("active" = $1 AND "id" > $2 AND "name" LIKE $3)`, sql)
		assert.Len(t, args, 3)
		assert.Equal(t, true, args[0])
		assert.Equal(t, 10, args[1])
		assert.Equal(t, "John%", args[2])
	})

	t.Run("Chained WHERE with OR", func(t *testing.T) {
		query := qb.Select("id", "name").
			From("users").
			Where(Or(
				Eq("id", 1),
				Eq("id", 2),
			)).
			Where(Eq("active", true))

		sql, args := query.Build()

		assert.Equal(t, `SELECT "id", "name" FROM "users" WHERE (("id" = $1 OR "id" = $2) AND "active" = $3)`, sql)
		assert.Len(t, args, 3)
		assert.Equal(t, 1, args[0])
		assert.Equal(t, 2, args[1])
		assert.Equal(t, true, args[2])
	})

	t.Run("Complex chained WHERE", func(t *testing.T) {
		query := qb.Select("id", "name").
			From("users").
			Where(Eq("active", true)).
			Where(Gt("id", 5)).
			Where(Or(
				Like("name", "John%"),
				Like("name", "Jane%"),
			)).
			Where(Not(Eq("deleted", true)))

		sql, args := query.Build()

		assert.Equal(t, `SELECT "id", "name" FROM "users" WHERE ((("active" = $1 AND "id" > $2) AND ("name" LIKE $3 OR "name" LIKE $4)) AND NOT ("deleted" = $5))`, sql)
		assert.Len(t, args, 5)
		assert.Equal(t, true, args[0])
		assert.Equal(t, 5, args[1])
		assert.Equal(t, "John%", args[2])
		assert.Equal(t, "Jane%", args[3])
		assert.Equal(t, true, args[4])
	})

	t.Run("WHERE with chained IN", func(t *testing.T) {
		query := qb.Select("id", "name").
			From("users").
			Where(In("id", 1, 2, 3)).
			Where(Eq("active", true))

		sql, args := query.Build()

		assert.Equal(t, `SELECT "id", "name" FROM "users" WHERE ("id" IN ($1, $2, $3) AND "active" = $4)`, sql)
		assert.Len(t, args, 4)
		assert.Equal(t, 1, args[0])
		assert.Equal(t, 2, args[1])
		assert.Equal(t, 3, args[2])
		assert.Equal(t, true, args[3])
	})

	t.Run("WHERE with chained BETWEEN", func(t *testing.T) {
		query := qb.Select("id", "name").
			From("users").
			Where(Between("id", 1, 10)).
			Where(Eq("active", true))

		sql, args := query.Build()

		assert.Equal(t, `SELECT "id", "name" FROM "users" WHERE ("id" BETWEEN $1 AND $2 AND "active" = $3)`, sql)
		assert.Len(t, args, 3)
		assert.Equal(t, 1, args[0])
		assert.Equal(t, 10, args[1])
		assert.Equal(t, true, args[2])
	})
}

func TestUpdateQuery_WhereChaining(t *testing.T) {
	mockExecutor := &MockExecutor{}

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	t.Run("UPDATE with chained WHERE", func(t *testing.T) {
		query := qb.Update("users").
			Set("name", "Updated").
			Where(Eq("id", 1)).
			Where(Eq("active", true))

		sql, args := query.Build()

		assert.Equal(t, `UPDATE "users" SET "name" = $2 WHERE ("id" = $2 AND "active" = $3)`, sql)
		assert.Len(t, args, 3) // name, id, active
		assert.Equal(t, "Updated", args[0])
		assert.Equal(t, 1, args[1])
		assert.Equal(t, true, args[2])
	})
}

func TestDeleteQuery_WhereChaining(t *testing.T) {
	mockExecutor := &MockExecutor{}

	qb := NewQueryBuilder(mockExecutor, &PostgreSQLDialect{})

	t.Run("DELETE with chained WHERE", func(t *testing.T) {
		query := qb.Delete().
			From("users").
			Where(Eq("id", 1)).
			Where(Eq("active", false))

		sql, args := query.Build()

		assert.Equal(t, `DELETE FROM "users" WHERE ("id" = $1 AND "active" = $2)`, sql)
		assert.Len(t, args, 2)
		assert.Equal(t, 1, args[0])
		assert.Equal(t, false, args[1])
	})
}
