# goquery - Query Builder para Go

Um query builder limpo e sem ciclos de importação para construir queries SQL de forma type-safe.

## Características

✅ **Sem Ciclos de Importação** - Estrutura limpa e organizadas
✅ **ScanInto Completo** - Mapeia resultados automaticamente em structs usando reflection
✅ **Múltiplos Dialetos** - Suporte para PostgreSQL, MySQL e SQLite
✅ **Múltiplos Adaptadores** - Suporte para pgx e database/sql
✅ **Condições Completas** - Todas as condições SQL implementadas
✅ **Funções SQL** - Agregações, strings, matemática e data/hora
✅ **Type-Safe** - Interfaces bem definidas
✅ **Reflection** - ValuesFromStruct e SetFromStruct

## Uso Básico

```go
import "github.com/renan5g/goquery"

// Configurar conexão e query builder
db := goquery.NewPgxPool(pool)
qb := goquery.NewQueryBuilder(db, goquery.PostgresDialect)

// Criar tabela
users := goquery.NewTable("users")

// SELECT com condições
query := qb.Select("*").
    From(users).
    Where(
        goquery.And(
            goquery.Eq("active", true),
            goquery.In("role", "admin", "user"),
            goquery.IsNotNull("email"),
        ),
    ).
    OrderBy("created_at", true).
    Limit(10)

// Executar e mapear para structs
var userList []User
err := query.ScanInto(ctx, &userList)
```

## Exemplos Avançados

### INSERT com struct

```go
user := User{Name: "João", Email: "joao@test.com"}
err := qb.Insert("users").
    ValuesFromStruct(user).
    Exec(ctx)
```

### UPDATE com condições

```go
err := qb.Update("users").
    Set("name", "João Updated").
    SetMap(map[string]any{
        "email": "novo@email.com",
        "updated_at": time.Now(),
    }).
    Where(goquery.Eq("id", 1)).
    Exec(ctx)
```

### JOINs e Subqueries

```go
posts := goquery.NewTable("posts")
subquery := qb.Select(goquery.Count("*")).
    From(posts).
    Where(goquery.Eq("user_id", users.Col("id")))

query := qb.Select(users.Col("name"), subquery.As("post_count")).
    From(users).
    LeftJoin(posts, "users.id = posts.user_id").
    GroupBy("users.id")
```

### UNION e UNION ALL

```go
// Query para usuários ativos
activeUsers := qb.Select("id", "name", "email").
    From("users").
    Where(goquery.Eq("active", true))

// Query para usuários admin (mesmo se inativos)
adminUsers := qb.Select("id", "name", "email").
    From("users").
    Where(goquery.Eq("role", "admin"))

// UNION - remove duplicatas
allUsers := activeUsers.Union(adminUsers).
    OrderBy("name").
    Limit(100)

// UNION ALL - mantém duplicatas (mais rápido)
allUsersWithDuplicates := activeUsers.UnionAll(adminUsers).
    OrderBy("name")

// Múltiplas UNIONs
moderators := qb.Select("id", "name", "email").
    From("users").
    Where(goquery.Eq("role", "moderator"))

combinedUsers := activeUsers.
    Union(adminUsers).
    UnionAll(moderators).
    OrderBy("name")
```

### Funções e Agregações

```go
query := qb.Select(
    users.Col("status"),
    goquery.Count("*"),
    goquery.Avg("age"),
    goquery.Concat("first_name", " ", "last_name").As("full_name"),
).From(users).
GroupBy("status").
Having(goquery.Gt(goquery.Count("*"), 5))
```

## Dialetos Suportados

```go
// PostgreSQL
qb := goquery.NewQueryBuilder(db, goquery.PostgresDialect)

// MySQL
qb := goquery.NewQueryBuilder(db, goquery.MySQL)

// SQLite
qb := goquery.NewQueryBuilder(db, goquery.SQLite)
```

## Adaptadores Disponíveis

```go
// PostgreSQL com pgx
db := goquery.NewPgxPoolAdapter(pool)
db := goquery.NewPgxAdapter(conn)
db := goquery.NewPgxTxAdapter(tx)

// MySQL/SQLite com database/sql
db := goquery.NewSQLAdapter(sqlDB)
db := goquery.NewSQLTxAdapter(sqlTx)
```

## Condições Disponíveis

- `Eq`, `Ne` - Igualdade e diferença
- `Lt`, `Le`, `Gt`, `Ge` - Comparações numéricas
- `In`, `NotIn` - Inclusão em listas
- `Like`, `NotLike` - Padrões de texto
- `IsNull`, `IsNotNull` - Verificação de nulidade
- `Between`, `NotBetween` - Intervalos
- `Exists`, `NotExists` - Subqueries
- `And`, `Or`, `Not` - Operadores lógicos

## Funções SQL

### Agregações

- `Count`, `Sum`, `Avg`, `Min`, `Max`

### Strings

- `Concat`, `Upper`, `Lower`, `Length`, `Trim`, `Substring`

### Matemática

- `Add`, `Subtract`, `Multiply`, `Divide`

### Data/Hora

- `Now`, `CurrentDate`, `CurrentTime`, `CurrentTimestamp`

## Estrutura de Projeto

```
goquery/
├── interfaces.go    # Interfaces principais
├── types.go        # Tipos básicos (Table, Column, etc.)
├── conditions.go   # Implementação de condições
├── functions.go    # Funções SQL
├── dialects.go     # Dialetos de banco
├── adapters.go     # Adaptadores de conexão
├── builder.go      # Query builder principal
├── queries.go      # INSERT, UPDATE, DELETE
└── scanner.go      # Reflection e ScanInto
```

Este pacote resolve todos os problemas de ciclo de importação e fornece uma API limpa e completa para construção de queries SQL.
