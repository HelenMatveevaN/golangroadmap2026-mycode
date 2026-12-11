package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

// Менеджер транзакций под драйвер pgx/v4

// Приватный тип ключа, чтобы никто снаружи не мог перезаписать данные в контексте
type txKeyType struct{}

var txKey = txKeyType{}

// DBTX — общий интерфейс для *pgxpool.Pool и pgx.Tx
type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// InjectTx упаковывает транзакцию в контекст
func InjectTx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, txKey, tx)
}

// ExtractTx извлекает транзакцию из контекста
func ExtractTx(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(txKey).(pgx.Tx)
	return tx, ok
}

// GetDBTX возвращает активную транзакцию из контекста или пула соединений.
func GetDBTX(ctx context.Context, pool *pgxpool.Pool) DBTX {
	if tx, ok := ExtractTx(ctx); ok {
		return tx
	}
	return pool
}

// TransactionManager управляет жизненным циклом транзакций pgx
type TransactionManager struct {
	pool *pgxpool.Pool
}

// NewTransactionManager - Конструктор
func NewTransactionManager(pool *pgxpool.Pool) *TransactionManager {
	return &TransactionManager{pool: pool}
}

// WithinTransaction оборачивает выполнение функции в транзакцию.
func (tm *TransactionManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	// Если транзакция уже открыта выше по стеку вызовов, просто выполняем функцию в ней.
	if _, ok := ExtractTx(ctx); ok {
		return fn(ctx)
	}

	// Стартуем транзакцию в пуле соединений
	tx, err := tm.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin tx: %w", err)
	}

	// Гарантированный откат транзакции при панике или возврате ошибки.
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Упаковываем открытую транзакцию в контекст
	txCtx := InjectTx(ctx, tx)

	// Вызываем переданную бизнес-логику, передавая ей обновленный контекст
	if err := fn(txCtx); err != nil {
		return err
	}

	// Если все шаги функции прошли успешно, фиксируем изменения в БД
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit tx: %w", err)
	}

	return nil
}
