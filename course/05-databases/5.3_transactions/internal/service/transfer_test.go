package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v4/pgxpool"

	"go_project/internal/domain"
	"go_project/internal/repository/db"
	"go_project/internal/service"
)

func setupTestService(t *testing.T) (*service.TransferService, *db.AccountRepository, *pgxpool.Pool) {
	t.Helper()

	dsn := "postgres://sakila:secret@localhost:5432/sakila?sslmode=disable"
	ctx := context.Background()

	pool, err := pgxpool.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("не удалось подключиться к БД: %v", err)
	}

	// Автоматически закроем пул после завершения теста
	t.Cleanup(func() {
		pool.Close()
	})

	// Сбрасываем тестовые данные перед каждым запуском
	_, err = pool.Exec(ctx, `
		INSERT INTO account (id, user_id, balance, currency) VALUES 
			(1, 101, 1000, 'USD'),
			(2, 102, 500, 'USD')
		ON CONFLICT (id) DO UPDATE SET 
			balance = EXCLUDED.balance,
			currency = EXCLUDED.currency
	`)
	if err != nil {
		t.Fatalf("не удалось подготовить тестовые счета: %v", err)
	}

	txManager := db.NewTransactionManager(pool)
	accountRepo := db.NewAccountRepository(pool)
	transferService := service.NewTransferService(accountRepo, txManager)

	return transferService, accountRepo, pool
}

func TestTransferMoney_Integration(t *testing.T) {
	ctx := context.Background()
	svc, repo, _ := setupTestService(t)

	// 1. Успешный перевод
	t.Run("Успешный перевод 300", func(t *testing.T) {
		err := svc.TransferMoney(ctx, 1, 2, 300)
		if err != nil {
			t.Fatalf("ожидался успех, получена ошибка: %v", err)
		}

		acc1, _ := repo.GetByID(ctx, 1, false)
		acc2, _ := repo.GetByID(ctx, 2, false)

		if acc1.Balance != 700 || acc2.Balance != 800 {
			t.Errorf("неверные балансы: получили %d и %d, ожидали 700 и 800", acc1.Balance, acc2.Balance)
		}
	})

	// 2. Откат при нехватке средств
	t.Run("Откат при нехватке средств", func(t *testing.T) {
		err := svc.TransferMoney(ctx, 1, 2, 5000)
		if !errors.Is(err, domain.ErrInsufficientFunds) {
			t.Fatalf("ожидалась ошибка ErrInsufficientFunds, получили: %v", err)
		}

		acc1, _ := repo.GetByID(ctx, 1, false)
		acc2, _ := repo.GetByID(ctx, 2, false)

		if acc1.Balance != 700 || acc2.Balance != 800 {
			t.Errorf("балансы изменились после отката: %d и %d", acc1.Balance, acc2.Balance)
		}
	})

	// 3. Конкурентные встречные переводы (проверка на Deadlock и Race Condition)
	t.Run("Конкурентные встречные переводы без Deadlock", func(t *testing.T) {
		var wg sync.WaitGroup
		errCh := make(chan error, 20)

		for i := 0; i < 10; i++ {
			wg.Add(2)

			go func() {
				defer wg.Done()
				if err := svc.TransferMoney(ctx, 1, 2, 10); err != nil {
					errCh <- err
				}
			}()

			go func() {
				defer wg.Done()
				if err := svc.TransferMoney(ctx, 2, 1, 10); err != nil {
					errCh <- err
				}
			}()
		}

		wg.Wait()
		close(errCh)

		for err := range errCh {
			t.Errorf("ошибка в конкурентной горутине: %v", err)
		}

		acc1, _ := repo.GetByID(ctx, 1, false)
		acc2, _ := repo.GetByID(ctx, 2, false)

		if acc1.Balance != 700 || acc2.Balance != 800 {
			t.Errorf("потеряны средства при гонке: получили %d и %d, ожидали 700 и 800", acc1.Balance, acc2.Balance)
		}
	})
}
