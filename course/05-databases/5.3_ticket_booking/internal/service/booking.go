package service

//бизнес-логика покупки билета

import (
	"context"
	"ticket_booking/internal/domain"
	"time"
)

type BookingService struct {
	accountRepo domain.AccountRepository
	eventRepo   domain.EventRepository
	ticketRepo  domain.TicketRepository
	txManager   domain.TransactionManager
}

// NewBookingService - конструктор
func NewBookingService(
	accountRepo domain.AccountRepository,
	eventRepo domain.EventRepository,
	ticketRepo domain.TicketRepository,
	txManager domain.TransactionManager,
) *BookingService {
	return &BookingService{
		accountRepo: accountRepo,
		eventRepo:   eventRepo,
		ticketRepo:  ticketRepo,
		txManager:   txManager,
	}
}

func (s *BookingService) BuyTicket(ctx context.Context, userID, eventID int64) (*domain.Ticket, error) {
	var createdTicket *domain.Ticket

	err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		// 1. Получаем мероприятие (внутри репозитория желателен FOR UPDATE)
		event, err := s.eventRepo.GetByID(txCtx, eventID, true)
		if err != nil {
			return err
		}
		if event.CntAvailableSeats <= 0 {
			return domain.ErrNoAvailablePlaces
		}

		// 2. Получаем аккаунт пользователя (внутри репозитория желателен FOR UPDATE)
		account, err := s.accountRepo.GetByUserID(txCtx, userID, true)
		if err != nil {
			return err
		}
		if account.Balance < event.Cost {
			return domain.ErrNotEnoughMoney
		}

		// 3. Обновляем количество мест на мероприятии
		event.CntAvailableSeats--
		if err := s.eventRepo.UpdateCntAvailable(txCtx, eventID, event.CntAvailableSeats); err != nil {
			return err
		}

		// 4. Списываем средства с баланса пользователя
		account.Balance -= event.Cost
		if err := s.accountRepo.UpdateBalance(txCtx, account.ID, account.Balance); err != nil {
			return err
		}

		// 5. Создаём и сохраняем билет
		now := time.Now()
		ticket := &domain.Ticket{
			UserID:  userID,
			EventID: eventID,
			Status:  domain.TicketStatusPaid,
			PaidAt:  &now,
			Cost:    event.Cost,
		}
		if err := s.ticketRepo.CreateNewBuyRecord(txCtx, ticket); err != nil {
			return err
		}

		createdTicket = ticket
		return nil
	})

	if err != nil {
		return nil, err
	}

	return createdTicket, nil
}
