package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"parking-mvp/internal/domain"
)

// код ошибки PostgreSQL для нарушения уникальности
const pgUniqueViolation = "23505"

// isUniqueViolation проверяет, что err — нарушение ограничения constraint
func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == constraint
}

// DB представляет подключение к базе данных
type DB struct {
	pool *pgxpool.Pool
}

// создание подключения к БД
func NewDB(pool *pgxpool.Pool) *DB {
	return &DB{pool: pool}
}

// пул соединений
func (db *DB) Pool() *pgxpool.Pool {
	return db.pool
}

// Exec запрос без возврата строк
func (db *DB) Exec(ctx context.Context, query string, args ...interface{}) (int64, error) {
	result, err := db.pool.Exec(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("exec: %w", err)
	}
	return result.RowsAffected(), nil
}

// запрос с одной строкой результата
func (db *DB) QueryRow(ctx context.Context, query string, args ...interface{}) RowScanner {
	return &pgxRow{row: db.pool.QueryRow(ctx, query, args...)}
}

// запрос с множеством строк
func (db *DB) Query(ctx context.Context, query string, args ...interface{}) (RowsScanner, error) {
	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	return &pgxRowsScanner{rows: rows}, nil
}

// интерфейс для сканирования одной строки
type RowScanner interface {
	Scan(dest ...interface{}) error
}

type pgxRow struct {
	row interface {
		Scan(...interface{}) error
	}
}

// Scan переводит pgx.ErrNoRows в domain.ErrNotFound, чтобы слои выше не зависели от драйвера
func (r *pgxRow) Scan(dest ...interface{}) error {
	err := r.row.Scan(dest...)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// интерфейс для сканирования множества строк
type RowsScanner interface {
	Scan(dest ...interface{}) error
	Next() bool
	Close()
	Err() error
}

type pgxRowsScanner struct {
	rows interface {
		Scan(...interface{}) error
		Next() bool
		Close()
		Err() error
	}
}

func (r *pgxRowsScanner) Scan(dest ...interface{}) error {
	return r.rows.Scan(dest...)
}

func (r *pgxRowsScanner) Next() bool {
	return r.rows.Next()
}

func (r *pgxRowsScanner) Close() {
	r.rows.Close()
}

func (r *pgxRowsScanner) Err() error {
	return r.rows.Err()
}
