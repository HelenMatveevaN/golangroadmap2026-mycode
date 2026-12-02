package db

import (
	"context"
	"errors"
	"fmt"
	"ticket_booking/internal/domain"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

/*type AccountRepository interface {
	GetByUserID(ctx context.Context, userID int64, forUpdate bool) (*Account, error)
	UpdateBalance(ctx context.Context, id int64, newBalance int64) error
}*/

type AccountRepository struct {
	pool *pgxpool.Pool
}

func NewAccountRepository(pool *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{
		pool: pool,
	}
}

// GetByUserID возвращает счет пользователя по user_id.
// Если forUpdate == true, строка блокируется в рамках текущей транзакции (FOR UPDATE).
func (r *AccountRepository) GetByUserID(ctx context.Context, userID int64, forUpdate bool) (*domain.Account, error) {
	db := GetDBTX(ctx, r.pool)

	query := `
		SELECT id, user_id, balance, currency, updated_at
		FROM public.accounts
		WHERE user_id = $1
	`
	if forUpdate {
		query += ` FOR UPDATE`
	}

	var acc domain.Account
	err := db.QueryRow(ctx, query, userID).Scan(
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
		return nil, fmt.Errorf("failed to get account by user_id %d: %w", userID, err)
	}

	return &acc, nil
}

func (r *AccountRepository) UpdateBalance(ctx context.Context, id int64, newBalance int64) error {
	db := GetDBTX(ctx, r.pool)

	query := `
		UPDATE public.accounts
		SET balance = $1, updated_at = now()
		WHERE id = $2
	`

	cmdTag, err := db.Exec(ctx, query, newBalance, id)
	if err != nil {
		return fmt.Errorf("failed to update balance for account %d: %w", id, err)
	}

	if cmdTag.RowsAffected() == 0 {
		return domain.ErrAccountNotFound
	}

	return nil
}
