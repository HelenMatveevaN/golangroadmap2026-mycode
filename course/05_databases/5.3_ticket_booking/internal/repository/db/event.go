package db

import (
	"context"
	"errors"
	"fmt"
	"ticket_booking/internal/domain"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

/*
type EventRepository interface {
	GetByID(ctx context.Context, eventID int64, forUpdate bool) (*Event, error)
	UpdateCntAvailable(ctx context.Context, eventID int64, newCnt int64) error
}*/

// структура EventRepository
type EventRepository struct {
	pool *pgxpool.Pool
}

// функция-конструктор NewEventRepository
func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{
		pool: pool,
	}
}

// GetByID возвращает мероприятие по его ID
func (e *EventRepository) GetByID(ctx context.Context, eventID int64, forUpdate bool) (*domain.Event, error) {
	db := GetDBTX(ctx, e.pool)

	query := `
	SELECT id, name, cost, cnt_available
	FROM public.events
	WHERE id = $1
	`
	if forUpdate {
		query += ` FOR UPDATE`
	}

	var event domain.Event
	err := db.QueryRow(ctx, query, eventID).Scan(
		&event.ID,
		&event.Name,
		&event.Cost,
		&event.CntAvailableSeats,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrEventNotFound
		}
		return nil, fmt.Errorf("failed to get event by id %d: %w", eventID, err)
	}

	return &event, nil
}

// UpdateCntAvailable обновляет количество доступных мест на мероприятие
func (e *EventRepository) UpdateCntAvailable(ctx context.Context, eventID int64, newCnt int64) error {
	db := GetDBTX(ctx, e.pool)

	query := `
	UPDATE public.events
	SET cnt_available = $1
	WHERE id = $2
	`
	cmdTag, err := db.Exec(ctx, query, newCnt, eventID)
	if err != nil {
		return fmt.Errorf("failed to update cnt_available for event %d: %w", eventID, err)
	}

	if cmdTag.RowsAffected() == 0 {
		return domain.ErrEventNotFound
	}

	return nil
}

/*
• EventRepository (event.go):
	• GetByID(ctx, eventID, forUpdate) — выборка мероприятия по id (с учетом FOR UPDATE), перевод pgx.ErrNoRows в domain.ErrEventNotFound.
 	• UpdateCntAvailable(ctx, eventID, newCnt) — обновление cnt_available по id мероприятия.
*/
