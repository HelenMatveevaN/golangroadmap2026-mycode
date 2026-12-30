package service

// service/ Слой Бизнес-логики (Use Cases)
/*
Здесь живет метод TransferMoney. 
Он не пишет SQL-запросы. 
Он знает только правила: 
проверить баланс, 
упорядочить ID для защиты от дедлока, 
запустить транзакцию, 
вызвать репозиторий для списания, 
вызвать для начисления. 
Он общается с базой только через интерфейсы.
*/

// Логика перевода денег с одного счета на другой (управляет Tx)

import (
	"context"
	
	"go_project/internal/domain"
)

// TransferService отвечает за бизнес-логику переводов
type TransferService struct {
	accountRepo domain.AccountRepository
	txManager   domain.TransactionManager
}

func NewTransferService(accountRepo domain.AccountRepository, txManager domain.TransactionManager) *TransferService {
	return &TransferService{
		accountRepo:  accountRepo,
		txManager:	  txManager,
	}
}

/*
сервис откроет транзакцию через менеджер, 
передаст контекст с транзакцией вниз 
и выполнит перевод денег по всем правилам безопасности
*/

func (s *TransferService) TransferMoney(ctx context.Context, fromID, toID int64, amount int64) error {
	// 1. Валидация входных данных до похода в БД
	if amount <= 0 {
		return domain.ErrInvalidAmount
	}
	if fromID == toID {
		return domain.ErrSameAccount
	}

	// 2. Запускаем бизнес-логику внутри безопасной обертки транзакции
	result := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		var fromAcc, toAcc *domain.Account 
		var err error

		// 3. Блокируем счета строго в порядке возрастания их ID для защиты от Deadlock
		if fromID < toID {
			fromAcc, err = s.accountRepo.GetByID(txCtx, fromID, true)
			if err != nil {
				return err
			}
			toAcc, err = s.accountRepo.GetByID(txCtx, toID, true)
			if err != nil {
				return err
			}
		} else {
			toAcc, err = s.accountRepo.GetByID(txCtx, toID, true)
			if err != nil {
				return err
			}
			fromAcc, err = s.accountRepo.GetByID(txCtx, fromID, true)
			if err != nil {
				return err
			}
		}

		// 4. Проверяем бизнес-правила (валюта и достаточность средств)
		if fromAcc.Currency != toAcc.Currency {
			return domain.ErrCurrencyMismatch
		}
		if fromAcc.Balance < amount {
			return domain.ErrInsufficientFunds
		}

		// 5. Выполняем списание и начисление через передачу контекста txCtx
		if err := s.accountRepo.UpdateBalance(txCtx, fromAcc.ID, fromAcc.Balance-amount); err != nil {
			return err
		}
		if err := s.accountRepo.UpdateBalance(txCtx, toAcc.ID, toAcc.Balance+amount); err != nil {
			return err
		}
		
		return nil	
	})

	return result
}