# GoQuery

Uma biblioteca Go para construção de queries SQL de forma fluente e type-safe.

## Características

- **Query Builder Fluente**: API encadeada para construir queries SQL
- **Suporte a Múltiplos Dialetores**: PostgreSQL, MySQL, SQLite, etc.
- **WHERE Encadeado**: Suporte completo a condições encadeadas
- **Keys Ordenadas**: Consistência nas queries INSERT e UPDATE
- **Arquitetura Simples**: Executores e dialetores separados

## Instalação

```bash
go get github.com/renan5g/goquery
```

## Uso Básico

### Criando um QueryBuilder

```go
import "github.com/renan5g/goquery"

// Opção 1: Com dialector explícito (recomendado)
executor := &MyExecutor{}
dialect := &goquery.PostgreSQLDialect{}
qb := goquery.NewQueryBuilder(executor, dialect)

// Opção 2: Detecção automática de dialector
executor := &MyDialectExecutor{} // implementa DialectExecutor
qb := goquery.NewQueryBuilderWithDialect(executor)
```

### WHERE Encadeado

```go
// WHERE encadeado simples
query := qb.Select("id", "name").
    From("users").
    Where(goquery.Eq("active", true)).
    Where(goquery.Gt("id", 10)).
    Where(goquery.Like("name", "John%"))

// WHERE com múltiplas condições
query := qb.Select("id", "name").
    From("users").
    Where(
        goquery.Eq("active", true),
        goquery.Gt("id", 10),
        goquery.Like("name", "John%"),
    )

// WHERE complexo com OR
query := qb.Select("id", "name").
    From("users").
    Where(goquery.Or(
        goquery.Eq("id", 1),
        goquery.Eq("id", 2),
        goquery.Eq("id", 3),
    ))
```

### INSERT com Keys Ordenadas

```go
// Keys sempre ordenadas alfabeticamente
values := map[string]any{
    "zebra":  "value1",
    "apple":  "value2",
    "banana": "value3",
}

query := qb.Insert("users").Values(values)
// Sempre gera: INSERT INTO users (apple, banana, zebra) VALUES ($1, $2, $3)
```

### UPDATE com Keys Ordenadas

```go
// Campos SET sempre ordenados
values := map[string]any{
    "zebra":  "value1",
    "apple":  "value2",
    "banana": "value3",
}

query := qb.Update("users").
    SetMap(values).
    Where(goquery.Eq("id", 1))
// Sempre gera: UPDATE users SET apple = $1, banana = $2, zebra = $3 WHERE id = $4
```

## Arquitetura

### Interfaces

```go
// Executor básico
type Executor interface {
    QueryContext(ctx context.Context, query string, args ...any) (Rows, error)
    QueryRowContext(ctx context.Context, query string, args ...any) Row
    ExecContext(ctx context.Context, query string, args ...any) (Result, error)
}

// Executor com dialector (opcional)
type DialectExecutor interface {
    Executor
    GetDialect() Dialect
}

// Dialector
type Dialect interface {
    Name() string
    QuoteIdentifier(name string) string
    Placeholder(index int) string
    SupportsReturning() bool
    SupportsUpsert() bool
    LimitClause(limit, offset int) string
}
```

### Implementando um Executor

```go
type MyExecutor struct {
    db *sql.DB
}

func (e *MyExecutor) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
    rows, err := e.db.QueryContext(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    return &MyRows{rows: rows}, nil
}

func (e *MyExecutor) QueryRowContext(ctx context.Context, query string, args ...any) Row {
    row := e.db.QueryRowContext(ctx, query, args...)
    return &MyRow{row: row}
}

func (e *MyExecutor) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
    result, err := e.db.ExecContext(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    return &MyResult{result: result}, nil
}
```

### Implementando um DialectExecutor

```go
type MyDialectExecutor struct {
    db      *sql.DB
    dialect Dialect
}

// Implementa Executor
func (e *MyDialectExecutor) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
    // implementação...
}

func (e *MyDialectExecutor) QueryRowContext(ctx context.Context, query string, args ...any) Row {
    // implementação...
}

func (e *MyDialectExecutor) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
    // implementação...
}

// Implementa DialectExecutor
func (e *MyDialectExecutor) GetDialect() Dialect {
    return e.dialect
}
```

## Exemplo Prático com PostgreSQL

```go
import (
    "context"
    "database/sql"
    "github.com/renan5g/goquery"
    _ "github.com/lib/pq"
)

// Executor para database/sql
type SQLExecutor struct {
    db *sql.DB
}

func (e *SQLExecutor) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
    rows, err := e.db.QueryContext(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    return &SQLRows{rows: rows}, nil
}

func (e *SQLExecutor) QueryRowContext(ctx context.Context, query string, args ...any) Row {
    row := e.db.QueryRowContext(ctx, query, args...)
    return &SQLRow{row: row}
}

func (e *SQLExecutor) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
    result, err := e.db.ExecContext(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    return &SQLResult{result: result}, nil
}

// Uso
func main() {
    db, err := sql.Open("postgres", "postgres://user:pass@localhost/dbname?sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    executor := &SQLExecutor{db: db}
    qb := goquery.NewQueryBuilder(executor, &goquery.PostgreSQLDialect{})

    // Query simples
    query := qb.Select("id", "name", "email").
        From("users").
        Where(goquery.Eq("active", true)).
        OrderBy("name")

    var users []User
    err = query.ScanInto(context.Background(), &users)
    if err != nil {
        log.Fatal(err)
    }

    // INSERT
    err = qb.Insert("users").
        Values(map[string]any{
            "name":  "João Silva",
            "email": "joao@example.com",
            "active": true,
        }).
        Exec(context.Background())

    // UPDATE
    err = qb.Update("users").
        Set("name", "João Silva Updated").
        Where(goquery.Eq("id", 1)).
        Exec(context.Background())
}
```

## Benefícios da Arquitetura

1. **Simplicidade**: Sem complexidade desnecessária de drivers
2. **Flexibilidade**: Pode usar qualquer executor com qualquer dialector
3. **Testabilidade**: Fácil de mockar e testar
4. **Extensibilidade**: Fácil de adicionar novos executores e dialetores
5. **Consistência**: Keys ordenadas garantem SQL previsível

## Exemplos Completos

Veja os arquivos de teste para exemplos mais detalhados:

- `query_select_test.go` - Exemplos de SELECT
- `query_insert_test.go` - Exemplos de INSERT
- `query_update_test.go` - Exemplos de UPDATE
- `query_delete_test.go` - Exemplos de DELETE
