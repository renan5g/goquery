package goquery

import (
	"context"

	"github.com/stretchr/testify/mock"
)

// Mock objects for testing - shared across test files
// MockExecutor implements both Executor and DialectExecutor interfaces

type MockExecutor struct {
	mock.Mock
}

func (m *MockExecutor) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	arguments := m.Called(ctx, query, args)
	return arguments.Get(0).(Rows), arguments.Error(1)
}

func (m *MockExecutor) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	arguments := m.Called(ctx, query, args)
	return arguments.Get(0).(Row)
}

func (m *MockExecutor) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	arguments := m.Called(ctx, query, args)
	return arguments.Get(0).(Result), arguments.Error(1)
}

func (m *MockExecutor) GetDialect() Dialect {
	return &PostgreSQLDialect{} // Default to PostgreSQL for tests
}

type MockRows struct {
	mock.Mock
}

func (m *MockRows) Next() bool {
	arguments := m.Called()
	return arguments.Bool(0)
}

func (m *MockRows) Scan(dest ...any) error {
	arguments := m.Called(dest)
	return arguments.Error(0)
}

func (m *MockRows) Close() error {
	arguments := m.Called()
	return arguments.Error(0)
}

func (m *MockRows) Columns() ([]string, error) {
	arguments := m.Called()
	return arguments.Get(0).([]string), arguments.Error(1)
}

func (m *MockRows) Err() error {
	arguments := m.Called()
	return arguments.Error(0)
}

type MockRow struct {
	mock.Mock
}

func (m *MockRow) Scan(dest ...any) error {
	arguments := m.Called(dest)
	return arguments.Error(0)
}

type MockResult struct {
	mock.Mock
}

func (m *MockResult) LastInsertId() (int64, error) {
	arguments := m.Called()
	return arguments.Get(0).(int64), arguments.Error(1)
}

func (m *MockResult) RowsAffected() (int64, error) {
	arguments := m.Called()
	return arguments.Get(0).(int64), arguments.Error(1)
}
