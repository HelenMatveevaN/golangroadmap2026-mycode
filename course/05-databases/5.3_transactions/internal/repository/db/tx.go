package db

// repository/postgres/ Слой Данных (Инфраструктура / SQL)
/*Только здесь появляются SQL-запросы 
(UPDATE, SELECT FOR UPDATE) и импортируется драйвер pgx. 
Репозиторий реализует интерфейсы, которые требует сервис.
*/

// Менеджер транзакций (InjectTx, ExtractTx, Begin/Commit/Rollback)

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/jackc/pgx/v4"
)

// Приватный тип ключа, чтобы никто снаружи не мог перезаписать данные в контексте
type txKeyType struct{}
var txKey = txKeyType{}

// TransactionManager управляет жизненным циклом транзакций pgx
type TransactionManager struct {
	pool *pgxpool.Pool
}

// NewTransactionManager - Конструктор
func NewTransactionManager(pool *pgxpool.Pool) *TransactionManager {
	return &TransactionManager{pool: pool}
}

// WithinTransaction оборачивает выполнение функции в транзакцию.
// Именно этот метод будет вызывать наш Сервис бэкенда!
func (tm *TransactionManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	// 1. Стартуем транзакцию в пуле соединений
	tx, err := tm.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin tx: %w", err)
	}

	// 2. Гарантируем откат в случае паники или ошибки
	defer func() {
		// Игнорируем ошибку закрытой транзакции, так как она возникает после успешного Commit
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
		}
	}()

	// 3. Упаковываем открытую транзакцию в контекст
	txCtx := InjextTx(ctx, tx)

	// 4. Вызываем переданную бизнес-логику, передавая ей обновленный контекст
	if err := fn(txCtx); err != nil {
		return err
	}

	// 5. Если все шаги функции прошли успешно, фиксируем изменения в БД
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit tx: %w", err)
	}

	return nil
}

// InjectTx упаковывает открытую транзакцию pgx.Tx в контекст.
// Эту функцию будет вызывать наш сервис (или менеджер транзакций).
func InjextTx(ctx context.Context, tx pgx.Tx) context.Context {
	//context.WithValue(parent, key, value)
	return context.WithValue(ctx, txKey, tx)
}

// ExtractTx пытается достать транзакцию pgx.Tx из контекста.
// Эту функцию будет вызывать репозиторий.
func ExtractTx(ctx context.Context) (pgx.Tx, bool) {
	//ctx.Value(txKey) => any / interface{}
	//.(pgx.Tx) — это утверждение типа (type assertion)
	//tx, ok := ... — безопасная форма утверждения типа 
	// (запись nil, false, в случае неуспеха)
	tx, ok := ctx.Value(txKey).(pgx.Tx)
	return tx, ok
}