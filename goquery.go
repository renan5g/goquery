// Package goquery provides a type-safe SQL query builder for Go.
//
// goquery eliminates import cycles and provides a fluent API for building SQL queries
// with support for multiple database dialects (PostgreSQL, MySQL, SQLite) and a
// modular driver system.
//
// Basic usage:
//
//	import "github.com/renan5g/goquery"
//	import _ "github.com/renan5g/goquery/drivers/pgx"
//
//	// Create executor using driver system
//	executor, err := drivers.Open("pgx", pool)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// Create query builder
//	qb := goquery.NewQueryBuilder(executor, &goquery.PostgreSQLDialect{})
//
//	// Build and execute queries
//	users := goquery.NewTable("users")
//	query := qb.Select("*").
//		From(users).
//		Where(goquery.Eq("active", true)).
//		OrderBy("name").
//		Limit(10)
//
//	var userList []User
//	err = query.ScanInto(ctx, &userList)
package goquery

// Package info
const (
	Version = "1.0.0"
	Name    = "goquery"
)
