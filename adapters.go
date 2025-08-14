package goquery

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Adapter implementations for different database drivers

// PgxAdapter wraps pgx connection to implement Executor
type PgxAdapter struct {
	conn *pgx.Conn
}

// PgxPoolAdapter wraps pgx pool to implement Executor
type PgxPoolAdapter struct {
	pool *pgxpool.Pool
}

// PgxTxAdapter wraps pgx transaction to implement Executor
type PgxTxAdapter struct {
	tx pgx.Tx
}

// SQLAdapter wraps database/sql.DB to implement Executor
type SQLAdapter struct {
	db *sql.DB
}

// SQLTxAdapter wraps database/sql.Tx to implement Executor
type SQLTxAdapter struct {
	tx *sql.Tx
}

// Factory functions

// NewPgxAdapter creates a new pgx connection adapter
func NewPgxAdapter(conn *pgx.Conn) Executor {
	return &PgxAdapter{conn: conn}
}

// NewPgxPoolAdapter creates a new pgx pool adapter
func NewPgxPoolAdapter(pool *pgxpool.Pool) Executor {
	return &PgxPoolAdapter{pool: pool}
}

// NewPgxTxAdapter creates a new pgx transaction adapter
func NewPgxTxAdapter(tx pgx.Tx) Executor {
	return &PgxTxAdapter{tx: tx}
}

// NewSQLAdapter creates a new SQL database adapter
func NewSQLAdapter(db *sql.DB) Executor {
	return &SQLAdapter{db: db}
}

// NewSQLTxAdapter creates a new SQL transaction adapter
func NewSQLTxAdapter(tx *sql.Tx) Executor {
	return &SQLTxAdapter{tx: tx}
}

// PgxAdapter methods
func (a *PgxAdapter) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	commandTag, err := a.conn.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &PgxResult{rowsAffected: commandTag.RowsAffected()}, nil
}

func (a *PgxAdapter) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := a.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &PgxRows{rows: rows}, nil
}

func (a *PgxAdapter) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	row := a.conn.QueryRow(ctx, query, args...)
	return &PgxRow{row: row}
}

// PgxPoolAdapter methods
func (a *PgxPoolAdapter) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	commandTag, err := a.pool.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &PgxResult{rowsAffected: commandTag.RowsAffected()}, nil
}

func (a *PgxPoolAdapter) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := a.pool.Query(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &PgxRows{rows: rows}, nil
}

func (a *PgxPoolAdapter) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	row := a.pool.QueryRow(ctx, query, args...)
	return &PgxRow{row: row}
}

// PgxTxAdapter methods
func (a *PgxTxAdapter) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	commandTag, err := a.tx.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &PgxResult{rowsAffected: commandTag.RowsAffected()}, nil
}

func (a *PgxTxAdapter) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := a.tx.Query(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &PgxRows{rows: rows}, nil
}

func (a *PgxTxAdapter) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	row := a.tx.QueryRow(ctx, query, args...)
	return &PgxRow{row: row}
}

// SQLAdapter methods
func (a *SQLAdapter) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	result, err := a.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &SQLResult{result: result}, nil
}

func (a *SQLAdapter) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := a.db.QueryContext(ctx, query, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &SQLRows{rows: rows}, nil
}

func (a *SQLAdapter) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	row := a.db.QueryRowContext(ctx, query, args...)
	return &SQLRow{row: row}
}

// SQLTxAdapter methods
func (a *SQLTxAdapter) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	result, err := a.tx.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &SQLResult{result: result}, nil
}

func (a *SQLTxAdapter) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := a.tx.QueryContext(ctx, query, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &SQLRows{rows: rows}, nil
}

func (a *SQLTxAdapter) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	row := a.tx.QueryRowContext(ctx, query, args...)
	return &SQLRow{row: row}
}

// Result implementations

// PgxResult implements Result
type PgxResult struct {
	rowsAffected int64
}

func (r *PgxResult) LastInsertId() (int64, error) {
	// PostgreSQL doesn't support LastInsertId, use RETURNING clause instead
	return 0, nil
}

func (r *PgxResult) RowsAffected() (int64, error) {
	return r.rowsAffected, nil
}

// SQLResult implements Result
type SQLResult struct {
	result sql.Result
}

func (r *SQLResult) LastInsertId() (int64, error) {
	return r.result.LastInsertId()
}

func (r *SQLResult) RowsAffected() (int64, error) {
	return r.result.RowsAffected()
}

// Rows implementations

// PgxRows implements Rows
type PgxRows struct {
	rows pgx.Rows
}

func (r *PgxRows) Next() bool {
	return r.rows.Next()
}

func (r *PgxRows) Scan(dest ...any) error {
	return r.rows.Scan(dest...)
}

func (r *PgxRows) Close() error {
	r.rows.Close()
	return nil
}

func (r *PgxRows) Columns() ([]string, error) {
	fieldDescriptions := r.rows.FieldDescriptions()
	columns := make([]string, len(fieldDescriptions))
	for i, fd := range fieldDescriptions {
		columns[i] = string(fd.Name)
	}
	return columns, nil
}

func (r *PgxRows) Err() error {
	return r.rows.Err()
}

// SQLRows implements Rows
type SQLRows struct {
	rows *sql.Rows
}

func (r *SQLRows) Next() bool {
	return r.rows.Next()
}

func (r *SQLRows) Scan(dest ...any) error {
	return r.rows.Scan(dest...)
}

func (r *SQLRows) Close() error {
	return r.rows.Close()
}

func (r *SQLRows) Columns() ([]string, error) {
	return r.rows.Columns()
}

func (r *SQLRows) Err() error {
	return r.rows.Err()
}

// Row implementations

// PgxRow implements Row
type PgxRow struct {
	row pgx.Row
}

func (r *PgxRow) Scan(dest ...any) error {
	return r.row.Scan(dest...)
}

// SQLRow implements Row
type SQLRow struct {
	row *sql.Row
}

func (r *SQLRow) Scan(dest ...any) error {
	return r.row.Scan(dest...)
}
