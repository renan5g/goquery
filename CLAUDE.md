# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is `goquery`, a type-safe SQL query builder for Go that eliminates import cycles. The library provides a fluent API for building SQL queries with support for multiple database dialects (PostgreSQL, MySQL, SQLite) and a modular driver system that allows database adapters to be installed as separate packages.

## Core Architecture

The codebase is organized around several key components:

- **interfaces.go** - Core interfaces (Executor, QueryBuilder, SelectQuery, etc.)
- **types.go** - Basic types (Table, Column, Expression implementations)
- **builder.go** - Main QueryBuilder implementation and query execution
- **queries.go** - INSERT, UPDATE, DELETE query implementations
- **conditions.go** - SQL condition builders (Eq, In, Like, And, Or, etc.)
- **functions.go** - SQL functions (Count, Sum, Concat, etc.)
- **dialects.go** - Database dialect implementations for query formatting
- **scanner.go** - Reflection-based struct mapping and ScanInto functionality
- **drivers/** - Modular driver system:
  - **drivers/driver.go** - Driver interface and registry system
  - **drivers/pgx/** - PostgreSQL driver using pgx
  - **drivers/sql/** - Generic SQL driver using database/sql

## Common Development Commands

### Running Tests
```bash
go test -v
```

### Running Specific Tests
```bash
go test -v -run TestFunctionName
```

### Build and Verify Module
```bash
go mod tidy
go build
```

### Format Code
```bash
go fmt ./...
```

### Vet Code
```bash
go vet ./...
```

## Testing

The project has comprehensive test coverage with files following the `*_test.go` pattern. Tests are organized by component:
- `builder_test.go` - Query builder and execution tests
- `conditions_test.go` - Condition builder tests
- `functions_test.go` - SQL function tests
- `dialects_test.go` - Dialect-specific formatting tests
- `scanner_test.go` - Struct scanning and reflection tests
- `types_test.go` - Basic type tests

Note: There is currently one failing test in `TestUpdateQuery_BasicUpdate` related to parameter ordering in UPDATE queries.

## Key Design Patterns

### Expression Interface
All query elements (columns, tables, functions, conditions) implement the `Expression` interface with `ToSQL(dialect)` method for SQL generation.

### Builder Pattern
Fluent API using method chaining:
```go
qb.Select("*").From("users").Where(Eq("active", true)).Distinct().Limit(10)
```

### Driver System
Modular driver architecture where drivers are separate packages that register themselves automatically via `init()` functions. Use `drivers.Open(driverName, connection)` to create executors.

### Dialect System
SQL generation is dialect-aware, allowing the same query builder code to generate appropriate SQL for different databases.

### Reflection-Based Mapping
The `scanner.go` provides automatic struct-to-SQL mapping with `ValuesFromStruct()` and `ScanInto()` methods.

## Recent Features

### DISTINCT Support
The SelectQuery interface now supports DISTINCT via the `Distinct()` method:
```go
query := qb.Select("name", "email").From("users").Distinct()
```

## Database Support

- **PostgreSQL**: Uses pgx driver with parameter placeholders ($1, $2, ...)
- **MySQL**: Uses backtick identifiers with ? placeholders
- **SQLite**: Similar to MySQL with quoted identifiers

## Dependencies

- `github.com/jackc/pgx/v5` - PostgreSQL driver
- `github.com/stretchr/testify` - Testing framework

The module requires Go 1.24.2 or later.