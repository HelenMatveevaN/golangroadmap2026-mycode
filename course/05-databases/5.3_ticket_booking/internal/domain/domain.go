package domain

import (
	"context"
	"time"
)

type Account struct {
	ID        int64
	UserID    int64
	Balance   int64  //в копейках
	Currency  string // Код валюты (например, "RUB", "USD")
	UpdatedAt time.Time
}

type Event struct {
	ID                int64
	Name              string
	Cost              int64 //стоимость билета (в копейках)
	CntAvailableSeats int64 //количество оставшихся мест; CHECK (available_seats >= 0)
}

type Ticket struct {
	ID      int64
	EventID int64
	UserID  int64
	Status  TicketStatus
	Cost    int64
	PaidAt  *time.Time //*time.Time, чтобы для неоплаченных билетов (pending / cancelled) в БД уходил NULL
}

// типизированные статусы
type TicketStatus string

const (
	TicketStatusPending   TicketStatus = "pending" //в ожидании
	TicketStatusPaid      TicketStatus = "paid"    //оплачено
	TicketStatusCancelled TicketStatus = "cancelled"
)

// Контракты репозиториев
// AccountRepository описывает атомарные операции со счетами в БД
type AccountRepository interface {
	GetByUserID(ctx context.Context, userID int64, forUpdate bool) (*Account, error)
	UpdateBalance(ctx context.Context, id int64, newBalance int64) error
}

// EventRepository описывает атомарные операции с мероприятиями в БД
type EventRepository interface {
	GetByID(ctx context.Context, eventID int64, forUpdate bool) (*Event, error)
	UpdateCntAvailable(ctx context.Context, eventID int64, newCnt int64) error
}

// TicketRepository описывает атомарные операции с билетами в БД
type TicketRepository interface {
	CreateNewBuyRecord(ctx context.Context, ticket *Ticket) error
}

// TransactionManager описывает контракт для управления транзакциями на уровне бизнес-логики
type TransactionManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
