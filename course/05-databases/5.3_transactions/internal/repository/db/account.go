package db

// repository/db/ Слой Данных (Инфраструктура / SQL)
/*Только здесь появляются SQL-запросы 
(UPDATE, SELECT FOR UPDATE) и импортируется драйвер pgx. 
Репозиторий реализует интерфейсы, которые требует сервис.
*/

// Реализация методов базы данных (UpdateBalance, GetByID)

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgconn"	

	"go_project/internal/domain"
)

// DBTX — общий интерфейс для *pgxpool.Pool и pgx.Tx
type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type AccountRepository struct {
	pool *pgxpool.Pool
}

func NewAccountRepository(pool *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{pool: pool}
}

// getExecutor выбирает транзакцию из контекста или возвращает обычный пул
func (r *AccountRepository) getExecutor(ctx context.Context) DBTX {
	if tx, ok := ExtractTx(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *AccountRepository) GetByID(ctx context.Context, id int64, forUpdate bool) (*domain.Account, error) {
	query := `SELECT id, user_id, balance, currency, updated_at FROM account WHERE id = $1`
	if forUpdate {
		query += ` FOR UPDATE`
	}

	var acc domain.Account
	err := r.getExecutor(ctx).QueryRow(ctx, query, id).Scan(
		&acc.ID,
		&acc.UserID,
		&acc.Balance,
		&acc.Currency,
		&acc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, fmt.Errorf("failed to get account by id: %w", err)
	}

	return &acc, nil
}

func (r *AccountRepository) UpdateBalance(ctx context.Context, id int64, newBalance int64) error {
	query := `UPDATE account SET balance = $1, updated_at = NOW() WHERE id = $2`

	res, err := r.getExecutor(ctx).Exec(ctx, query, newBalance, id)
	if err != nil {
		return fmt.Errorf("failed to update account balance: %w", err)
	}

	if res.RowsAffected() == 0 {
		return domain.ErrAccountNotFound
	}

	return nil
}


