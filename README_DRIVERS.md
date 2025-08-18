# GoQuery Driver System

O sistema de drivers do GoQuery fornece uma abstração robusta para trabalhar com diferentes bancos de dados de forma consistente.

## Recursos do Sistema de Drivers

### 🔧 **Interface Driver Melhorada**
```go
type Driver interface {
    Name() string
    CreateExecutor(conn any) (goquery.Executor, error)
    CreateDialect() goquery.Dialect
    SupportedFeatures() []string
    ConnectionString(config map[string]string) string
}
```

### 📦 **Drivers Disponíveis**

#### PostgreSQL (pgx)
- **Pacote**: `github.com/renan5g/goquery/drivers/pgx`
- **Recursos**: RETURNING, UPSERT, Window Functions, CTE, Arrays, JSON, UUID, Full-text Search
- **Conexões suportadas**: `*pgx.Conn`, `*pgxpool.Pool`, `pgx.Tx`

#### SQL Genérico
- **Pacote**: `github.com/renan5g/goquery/drivers/sql`  
- **Recursos**: Transações, Prepared Statements, SQL básico, JOINs, Subqueries
- **Conexões suportadas**: `*sql.DB`, `*sql.Tx`

## 🚀 **Como Usar**

### Registro Automático
```go
import (
    "github.com/renan5g/goquery/drivers"
    _ "github.com/renan5g/goquery/drivers/pgx" // Auto-register
    _ "github.com/renan5g/goquery/drivers/sql" // Auto-register
)

// Drivers são registrados automaticamente no init()
fmt.Println("Drivers disponíveis:", drivers.List())
// Output: [pgx sql]
```

### Descoberta de Recursos
```go
// Verificar recursos suportados
features, _ := drivers.GetFeatures("pgx")
fmt.Printf("PostgreSQL suporta: %v\n", features)

// Verificar recurso específico
for _, feature := range features {
    if feature == "RETURNING" {
        fmt.Println("✅ RETURNING suportado!")
    }
}
```

### Informações do Driver
```go
info, _ := drivers.GetInfo("pgx")
fmt.Printf("Driver: %s\n", info.Name)
fmt.Printf("Recursos: %v\n", info.Features)
```

### Configuração de Conexão
```go
config := map[string]string{
    "host":     "localhost",
    "port":     "5432",
    "dbname":   "myapp",
    "user":     "postgres",
    "password": "secret",
    "sslmode":  "disable",
}

driver, _ := drivers.Get("pgx")
connStr := driver.ConnectionString(config)
// connStr: "postgres://host=localhost port=5432 dbname=myapp..."
```

### Criação de Dialeto
```go
driver, _ := drivers.Get("pgx")
dialect := driver.CreateDialect()

// Usar com QueryBuilder
qb := goquery.NewQueryBuilder(executor, dialect)
```

## 🔍 **Exemplo Completo**

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/renan5g/goquery"
    "github.com/renan5g/goquery/drivers"
    _ "github.com/renan5g/goquery/drivers/pgx"
)

func main() {
    // 1. Verificar drivers disponíveis
    fmt.Println("Drivers:", drivers.List())
    
    // 2. Verificar recursos do PostgreSQL
    if features, err := drivers.GetFeatures("pgx"); err == nil {
        fmt.Printf("PostgreSQL recursos: %v\n", features)
    }
    
    // 3. Configurar conexão
    config := map[string]string{
        "host":   "localhost",
        "dbname": "myapp",
        "user":   "postgres",
    }
    
    // 4. Obter driver e gerar string de conexão
    driver, exists := drivers.Get("pgx")
    if !exists {
        log.Fatal("Driver pgx não encontrado")
    }
    
    connStr := driver.ConnectionString(config)
    fmt.Printf("Connection string: %s\n", connStr)
    
    // 5. Usar dialeto apropriado
    dialect := driver.CreateDialect()
    
    // Em uma aplicação real, você conectaria ao banco aqui
    // conn, _ := pgxpool.Connect(context.Background(), connStr)
    // executor := pgx.NewPoolAdapter(conn)
    // qb := goquery.NewQueryBuilder(executor, dialect)
}
```

## ⚡ **Benefícios do Sistema Melhorado**

1. **Descoberta Automática**: Drivers se registram automaticamente
2. **Verificação de Recursos**: Saber quais features estão disponíveis
3. **Configuração Consistente**: Interface padronizada para conexões
4. **Flexibilidade**: Suporte a múltiplos tipos de conexão por driver
5. **Extensibilidade**: Fácil adição de novos drivers
6. **Informações Rica**: Metadata completa sobre cada driver

## 🔧 **Tratamento de Erros**

```go
// Driver não encontrado
_, err := drivers.GetInfo("inexistente")
if err != nil {
    if errors.Is(err, drivers.ErrDriverNotFound{}) {
        fmt.Println("Driver não encontrado!")
    }
}

// Tipo de conexão inválido  
driver, _ := drivers.Get("pgx")
_, err = driver.CreateExecutor("string_inválida")
if err != nil {
    if errors.Is(err, drivers.ErrInvalidConnection{}) {
        fmt.Println("Tipo de conexão inválido!")
    }
}
```

## 📈 **Extensão Custom**

Para criar um driver customizado:

```go
type MyDriver struct{}

func (d *MyDriver) Name() string {
    return "mydb"
}

func (d *MyDriver) CreateExecutor(conn any) (goquery.Executor, error) {
    // Implementar adaptação da conexão
}

func (d *MyDriver) CreateDialect() goquery.Dialect {
    return &MyCustomDialect{}
}

func (d *MyDriver) SupportedFeatures() []string {
    return []string{"FEATURE1", "FEATURE2"}
}

func (d *MyDriver) ConnectionString(config map[string]string) string {
    // Gerar string de conexão específica
}

// Registrar o driver
func init() {
    drivers.Register("mydb", &MyDriver{})
}
```

O sistema de drivers fornece uma base sólida e extensível para suporte a múltiplos bancos de dados no GoQuery.