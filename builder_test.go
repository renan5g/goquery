package goquery

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockExecutor para testes
type MockExecutor struct {
	mock.Mock
}

func (m *MockExecutor) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	mockArgs := m.Called(ctx, query, args)
	return mockArgs.Get(0).(Rows), mockArgs.Error(1)
}

func (m *MockExecutor) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	mockArgs := m.Called(ctx, query, args)
	return mockArgs.Get(0).(Row)
}

func (m *MockExecutor) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	mockArgs := m.Called(ctx, query, args)
	return mockArgs.Get(0).(Result), mockArgs.Error(1)
}

// MockRows para testes
type MockRows struct {
	mock.Mock
}

func (m *MockRows) Next() bool {
	args := m.Called()
	return args.Bool(0)
}

func (m *MockRows) Scan(dest ...any) error {
	args := m.Called(dest)
	return args.Error(0)
}

func (m *MockRows) Close() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockRows) Columns() ([]string, error) {
	args := m.Called()
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockRows) Err() error {
	args := m.Called()
	return args.Error(0)
}

// MockRow para testes
type MockRow struct {
	mock.Mock
}

func (m *MockRow) Scan(dest ...any) error {
	args := m.Called(dest)
	return args.Error(0)
}

// MockResult para testes
type MockResult struct {
	mock.Mock
}

func (m *MockResult) LastInsertId() (int64, error) {
	args := m.Called()
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockResult) RowsAffected() (int64, error) {
	args := m.Called()
	return args.Get(0).(int64), args.Error(1)
}

func TestNewQueryBuilder(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	assert.NotNil(t, qb)
	assert.IsType(t, &QueryBuilderImpl{}, qb)
}

func TestQueryBuilder_Table(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	table := qb.Table("users")
	assert.NotNil(t, table)
	assert.IsType(t, &TableImpl{}, table)
	assert.Equal(t, "users", table.GetTableName())
}

func TestQueryBuilder_Select(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	// Test SELECT *
	query := qb.Select("*")
	assert.NotNil(t, query)
	assert.IsType(t, &SelectQueryImpl{}, query)

	// Test SELECT with columns
	query = qb.Select("id", "name", "email")
	assert.NotNil(t, query)

	// Test SELECT with expressions
	query = qb.Select(Count("*"), Sum("price"))
	assert.NotNil(t, query)
}

func TestQueryBuilder_Insert(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Insert("users")
	assert.NotNil(t, query)
	assert.IsType(t, &InsertQueryImpl{}, query)
}

func TestQueryBuilder_Update(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Update("users")
	assert.NotNil(t, query)
	assert.IsType(t, &UpdateQueryImpl{}, query)
}

func TestQueryBuilder_Delete(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Delete()
	assert.NotNil(t, query)
	assert.IsType(t, &DeleteQueryImpl{}, query)
}

func TestQueryBuilder_Raw(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Raw("SELECT * FROM users WHERE id = ?", 1)
	assert.NotNil(t, query)
	assert.IsType(t, &RawQueryImpl{}, query)

	sql, args := query.Build()
	assert.Equal(t, "SELECT * FROM users WHERE id = ?", sql)
	assert.Equal(t, []any{1}, args)
}

func TestQueryBuilder_With(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	cteQuery := qb.Select("id").From("temp_users")
	query := qb.With("temp_users", cteQuery)
	assert.NotNil(t, query)
	assert.IsType(t, &SelectQueryImpl{}, query)
}

func TestSelectQuery_BasicSelect(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Select("id", "name", "email").
		From("users").
		Where(Eq("active", true)).
		OrderBy("name").
		Limit(10)

	sql, args := query.Build()
	expectedSQL := `SELECT "id", "name", "email" FROM "users" WHERE "active" = $1 ORDER BY "name" ASC LIMIT 10`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{true}, args)
}

func TestSelectQuery_SelectAll(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Select().
		From("users")

	sql, args := query.Build()
	expectedSQL := `SELECT * FROM "users"`
	assert.Equal(t, expectedSQL, sql)
	assert.Empty(t, args)
}

func TestSelectQuery_WithJoins(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	users := qb.Table("users")
	posts := qb.Table("posts")

	query := qb.Select(users.Col("name"), Count(posts.Col("id")).As("post_count")).
		From(users).
		LeftJoin(posts, "users.id = posts.user_id").
		GroupBy(users.Col("id")).
		Having(Gt(Count(posts.Col("id")), 0))

	sql, args := query.Build()
	expectedSQL := `SELECT "users"."name", COUNT("posts"."id") AS "post_count" FROM "users" LEFT JOIN "posts" ON users.id = posts.user_id GROUP BY "users"."id" HAVING COUNT("posts"."id") > $1`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{0}, args)
}

func TestSelectQuery_WithSubquery(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	subquery := qb.Select(Count("*")).
		From("posts").
		Where(Eq("user_id", qb.Table("users").Col("id")))

	query := qb.Select("name", subquery.As("post_count")).
		From("users")

	sql, args := query.Build()
	expectedSQL := `SELECT "name", (SELECT COUNT(*) FROM "posts" WHERE "user_id" = $1) AS "post_count" FROM "users"`
	assert.Equal(t, expectedSQL, sql)
	assert.NotEmpty(t, args)
}

func TestSelectQuery_WithCTE(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	cteQuery := qb.Select("user_id", Count("*").As("post_count")).
		From("posts").
		GroupBy("user_id").
		Having(Gt(Count("*"), 5))

	// Criar a query principal
	mainQuery := qb.Select("name", "post_count").
		From("users").
		Join("active_users", "users.id = active_users.user_id")

	// Adicionar o CTE
	query := mainQuery.With("active_users", cteQuery)

	sql, args := query.Build()
	expectedSQL := `WITH "active_users" AS (SELECT "user_id", COUNT(*) AS "post_count" FROM "posts" GROUP BY "user_id" HAVING COUNT(*) > $1) SELECT "name", "post_count" FROM "users" INNER JOIN "active_users" ON users.id = active_users.user_id`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{5}, args)
}

func TestSelectQuery_WithUnion(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	activeUsers := qb.Select("id", "name", "email").
		From("users").
		Where(Eq("active", true))

	adminUsers := qb.Select("id", "name", "email").
		From("users").
		Where(Eq("role", "admin"))

	query := activeUsers.Union(adminUsers).OrderBy("name").Limit(100)

	sql, args := query.Build()
	expectedSQL := `SELECT "id", "name", "email" FROM "users" WHERE "active" = $1 UNION SELECT "id", "name", "email" FROM "users" WHERE "role" = $2 ORDER BY "name" ASC LIMIT 100`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{true, "admin"}, args)
}

func TestSelectQuery_WithUnionAll(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	activeUsers := qb.Select("id", "name", "email").
		From("users").
		Where(Eq("active", true))

	moderators := qb.Select("id", "name", "email").
		From("users").
		Where(Eq("role", "moderator"))

	query := activeUsers.UnionAll(moderators).OrderBy("name")

	sql, args := query.Build()
	expectedSQL := `SELECT "id", "name", "email" FROM "users" WHERE "active" = $1 UNION ALL SELECT "id", "name", "email" FROM "users" WHERE "role" = $2 ORDER BY "name" ASC`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{true, "moderator"}, args)
}

func TestSelectQuery_ComplexConditions(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Select("*").
		From("users").
		Where(
			And(
				Eq("active", true),
				Or(
					In("role", "admin", "moderator"),
					Gt("score", 100),
				),
				IsNotNull("email"),
				Between("age", 18, 65),
			),
		)

	sql, args := query.Build()
	// Verificar estrutura da query sem depender da ordem exata
	assert.Contains(t, sql, `SELECT * FROM "users" WHERE`)
	assert.Contains(t, sql, `"active" = $`)
	assert.Contains(t, sql, `"role" IN ($`)
	assert.Contains(t, sql, `"score" > $`)
	assert.Contains(t, sql, `"email" IS NOT NULL`)
	assert.Contains(t, sql, `"age" BETWEEN $`)
	assert.Contains(t, args, true)
	assert.Contains(t, args, "admin")
	assert.Contains(t, args, "moderator")
	assert.Contains(t, args, 100)
	assert.Contains(t, args, 18)
	assert.Contains(t, args, 65)
	assert.Len(t, args, 6)
}

func TestSelectQuery_Clone(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	original := qb.Select("id", "name").
		From("users").
		Where(Eq("active", true)).
		OrderBy("name").
		Limit(10)

	cloned := original.Clone()

	// Modificar o clone não deve afetar o original
	cloned.Where(Eq("role", "admin"))

	originalSQL, originalArgs := original.Build()
	clonedSQL, clonedArgs := cloned.Build()

	assert.NotEqual(t, originalSQL, clonedSQL)
	assert.NotEqual(t, len(originalArgs), len(clonedArgs))
}

func TestSelectQuery_Execution(t *testing.T) {
	mockExecutor := &MockExecutor{}
	mockRows := &MockRows{}
	mockRow := &MockRow{}

	qb := NewQueryBuilder(mockExecutor, Postgres)
	query := qb.Select("*").From("users")

	// Test Query
	mockExecutor.On("QueryContext", mock.Anything, mock.Anything, mock.Anything).Return(mockRows, nil)
	rows, err := query.Query(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, mockRows, rows)

	// Test QueryRow
	mockExecutor.On("QueryRowContext", mock.Anything, mock.Anything, mock.Anything).Return(mockRow)
	row := query.QueryRow(context.Background())
	assert.Equal(t, mockRow, row)

	// Test Scan
	mockRow.On("Scan", mock.Anything).Return(nil)
	err = query.Scan(context.Background(), "test")
	assert.NoError(t, err)

	// Test ScanOne
	err = query.ScanOne(context.Background(), "test")
	assert.NoError(t, err)

	// Test ScanInto
	mockRows.On("Next").Return(false)
	mockRows.On("Close").Return(nil)
	mockRows.On("Columns").Return([]string{"id", "name"}, nil)
	mockRows.On("Err").Return(nil)
	var result []struct{}
	err = query.ScanInto(context.Background(), &result)
	assert.NoError(t, err)
}

func TestInsertQuery_BasicInsert(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Insert("users").
		Values(map[string]any{
			"name":  "João",
			"email": "joao@test.com",
			"age":   25,
		})

	sql, args := query.Build()
	// A ordem dos campos pode variar devido ao uso de map
	assert.Contains(t, sql, `INSERT INTO "users"`)
	assert.Contains(t, sql, `"name"`)
	assert.Contains(t, sql, `"email"`)
	assert.Contains(t, sql, `"age"`)
	assert.Contains(t, sql, `VALUES`)
	assert.Contains(t, args, "João")
	assert.Contains(t, args, "joao@test.com")
	assert.Contains(t, args, 25)
	assert.Len(t, args, 3)
}

func TestInsertQuery_InsertMultipleRows(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Insert("users").
		Columns("name", "email").
		ValuesRow("João", "joao@test.com").
		ValuesRow("Maria", "maria@test.com").
		ValuesRow("Pedro", "pedro@test.com")

	sql, args := query.Build()
	expectedSQL := `INSERT INTO "users" ("name", "email") VALUES ($1, $2), ($3, $4), ($5, $6)`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{"João", "joao@test.com", "Maria", "maria@test.com", "Pedro", "pedro@test.com"}, args)
}

func TestInsertQuery_InsertWithReturning(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Insert("users").
		Values(map[string]any{
			"name":  "João",
			"email": "joao@test.com",
		}).
		Returning("id", "created_at")

	sql, args := query.Build()
	// A ordem dos campos pode variar devido ao uso de map
	assert.Contains(t, sql, `INSERT INTO "users"`)
	assert.Contains(t, sql, `"name"`)
	assert.Contains(t, sql, `"email"`)
	assert.Contains(t, sql, `VALUES`)
	assert.Contains(t, sql, `RETURNING "id", "created_at"`)
	assert.Contains(t, args, "João")
	assert.Contains(t, args, "joao@test.com")
	assert.Len(t, args, 2)
}

func TestInsertQuery_InsertFromStruct(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	type User struct {
		Name  string `db:"name"`
		Email string `db:"email"`
		Age   int    `db:"age"`
	}

	user := User{
		Name:  "João",
		Email: "joao@test.com",
		Age:   25,
	}

	query := qb.Insert("users").ValuesFromStruct(user)

	sql, args := query.Build()
	// A ordem dos campos pode variar devido ao uso de map
	assert.Contains(t, sql, `INSERT INTO "users"`)
	assert.Contains(t, sql, `"name"`)
	assert.Contains(t, sql, `"email"`)
	assert.Contains(t, sql, `"age"`)
	assert.Contains(t, sql, `VALUES`)
	assert.Contains(t, args, "João")
	assert.Contains(t, args, "joao@test.com")
	assert.Contains(t, args, 25)
	assert.Len(t, args, 3)
}

func TestUpdateQuery_BasicUpdate(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Update("users").
		Set("name", "João Updated").
		Set("email", "novo@email.com").
		Where(Eq("id", 1))

	sql, args := query.Build()
	expectedSQL := `UPDATE "users" SET "name" = $1, "email" = $2 WHERE "id" = $3`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{"João Updated", "novo@email.com", 1}, args)
}

func TestUpdateQuery_UpdateWithSetMap(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Update("users").
		SetMap(map[string]any{
			"name":       "João Updated",
			"email":      "novo@email.com",
			"updated_at": "2023-01-01",
			"active":     true,
		}).
		Where(Eq("id", 1))

	sql, args := query.Build()
	assert.Contains(t, sql, `UPDATE "users" SET`)
	assert.Contains(t, sql, `WHERE "id" = $`)
	assert.Contains(t, sql, `"name" = $`)
	assert.Contains(t, sql, `"email" = $`)
	assert.Contains(t, sql, `"updated_at" = $`)
	assert.Contains(t, sql, `"active" = $`)
	assert.Contains(t, args, "João Updated")
	assert.Contains(t, args, "novo@email.com")
	assert.Contains(t, args, "2023-01-01")
	assert.Contains(t, args, true)
	assert.Contains(t, args, 1)
}

func TestUpdateQuery_UpdateWithReturning(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Update("users").
		Set("name", "João Updated").
		Where(Eq("id", 1)).
		Returning("id", "name", "updated_at")

	sql, args := query.Build()
	expectedSQL := `UPDATE "users" SET "name" = $1 WHERE "id" = $2 RETURNING "id", "name", "updated_at"`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{"João Updated", 1}, args)
}

func TestDeleteQuery_BasicDelete(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Delete().
		From("users").
		Where(Eq("id", 1))

	sql, args := query.Build()
	expectedSQL := `DELETE FROM "users" WHERE "id" = $1`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{1}, args)
}

func TestDeleteQuery_DeleteWithReturning(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Delete().
		From("users").
		Where(Eq("id", 1)).
		Returning("id", "name")

	sql, args := query.Build()
	expectedSQL := `DELETE FROM "users" WHERE "id" = $1 RETURNING "id", "name"`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{1}, args)
}

func TestDeleteQuery_DeleteWithComplexWhere(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	query := qb.Delete().
		From("users").
		Where(
			And(
				Eq("active", false),
				Lt("last_login", "2023-01-01"),
			),
		)

	sql, args := query.Build()
	expectedSQL := `DELETE FROM "users" WHERE ("active" = $1 AND "last_login" < $2)`
	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, []any{false, "2023-01-01"}, args)
}

func TestQueryBuilder_DifferentDialects(t *testing.T) {
	mockExecutor := &MockExecutor{}

	qbPostgres := NewQueryBuilder(mockExecutor, Postgres)
	queryPostgres := qbPostgres.Select("name").From("users").Where(Eq("id", 1))
	sqlPostgres, argsPostgres := queryPostgres.Build()
	assert.Equal(t, `SELECT "name" FROM "users" WHERE "id" = $1`, sqlPostgres)
	assert.Equal(t, []any{1}, argsPostgres)

	qbMySQL := NewQueryBuilder(mockExecutor, MySQL)
	queryMySQL := qbMySQL.Select("name").From("users").Where(Eq("id", 1))
	sqlMySQL, argsMySQL := queryMySQL.Build()
	assert.Equal(t, "SELECT `name` FROM `users` WHERE `id` = ?", sqlMySQL)
	assert.Equal(t, []any{1}, argsMySQL)

	qbSQLite := NewQueryBuilder(mockExecutor, SQLite)
	querySQLite := qbSQLite.Select("name").From("users").Where(Eq("id", 1))
	sqlSQLite, argsSQLite := querySQLite.Build()
	assert.Equal(t, `SELECT "name" FROM "users" WHERE "id" = ?`, sqlSQLite)
	assert.Equal(t, []any{1}, argsSQLite)
}

func TestQueryBuilder_ComplexQueries(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	users := qb.Table("users").As("u")
	posts := qb.Table("posts").As("p")
	comments := qb.Table("comments").As("c")

	subquery := qb.Select(Count("*")).
		From(comments).
		Where(Eq(comments.Col("post_id"), posts.Col("id")))

	query := qb.Select(
		users.Col("name"),
		Count(posts.Col("id")).As("post_count"),
		subquery.As("comment_count"),
	).
		From(users).
		LeftJoin(posts, "u.id = p.user_id").
		Where(
			And(
				Eq(users.Col("active"), true),
				Gt(Count(posts.Col("id")), 0),
			),
		).
		GroupBy(users.Col("id"), users.Col("name")).
		Having(Gt(Count(posts.Col("id")), 5)).
		OrderBy(Count(posts.Col("id")), true).
		Limit(10)

	sql, args := query.Build()
	expectedSQL := `SELECT "u"."name", COUNT("p"."id") AS "post_count", (SELECT COUNT(*) FROM "comments" AS "c" WHERE "c"."post_id" = $1) AS "comment_count" FROM "users" AS "u" LEFT JOIN "posts" AS "p" ON u.id = p.user_id WHERE ("u"."active" = $1 AND COUNT("p"."id") > $2) GROUP BY "u"."id", "u"."name" HAVING COUNT("p"."id") > $3 ORDER BY COUNT("p"."id") DESC LIMIT 10`
	assert.Equal(t, expectedSQL, sql)
	assert.Contains(t, args, true)
	assert.Contains(t, args, 0)
	assert.Contains(t, args, 5)
}

func TestQueryBuilder_ErrorHandling(t *testing.T) {
	mockExecutor := &MockExecutor{}
	qb := NewQueryBuilder(mockExecutor, Postgres)

	assert.Panics(t, func() {
		qb.Select("*").From(123)
	})

	assert.Panics(t, func() {
		qb.Update("users").Set(123, "value")
	})

	assert.Panics(t, func() {
		qb.Delete().From(123)
	})
}
