package db

import (
	"context"
	"fmt"
	"ticket_booking/internal/domain"

	"github.com/jackc/pgx/v4/pgxpool"
)

/*
type TicketRepository interface {
	CreateNewBuyRecord(ctx context.Context, ticket *Ticket) error
}

вставка новой записи в tickets (event_id, user_id, status, paid_at).
Убедись, что при статусе paid задается время paid_at,
чтобы проходила проверка tickets_paid_status_consistency.


type Ticket struct {
	ID      int64
	EventID int64
	UserID  int64
	Status  TicketStatus
	PaidAt  *time.Time //*time.Time, чтобы для неоплаченных билетов (pending / cancelled) в БД уходил NULL
}
*/

// структура EventRepository
type TicketRepository struct {
	pool *pgxpool.Pool
}

// функция-конструктор NewEventRepository
func NewTicketRepository(pool *pgxpool.Pool) *TicketRepository {
	return &TicketRepository{
		pool: pool,
	}
}

func (t *TicketRepository) CreateNewBuyRecord(ctx context.Context, ticket *domain.Ticket) error {
	db := GetDBTX(ctx, t.pool)

	query := `
	INSERT INTO public.tickets (event_id, user_id, status, paid_at)
	VALUES ($1, $2, $3, $4) 
	RETURNING id
	`

	err := db.QueryRow(
		ctx,
		query,
		ticket.EventID,
		ticket.UserID,
		ticket.Status,
		ticket.PaidAt,
	).Scan(&ticket.ID)

	if err != nil {
		return fmt.Errorf("failed to create ticket for user %d and event %d: %w", ticket.UserID, ticket.EventID, err)
	}

	return nil
}
