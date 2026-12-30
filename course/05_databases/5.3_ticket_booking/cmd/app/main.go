package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"

	"ticket_booking/internal/domain"
	"ticket_booking/internal/repository/db"
	"ticket_booking/internal/service"
)

func main() {
	// Строка подключения к контейнеру postgres-sakila
	dsn := "postgres://sakila:sakila@localhost:5432/sakila?sslmode=disable"

	// Создаём контекст с таймаутом на этап инициализации подключения
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Создаём пул соединений (сигнатура pgx/v4)
	pool, err := pgxpool.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("не удалось создать пул соединений с БД: %v", err)
	}
	defer pool.Close()

	// Проверяем реальную доступность базы данных
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("база данных недоступна (ping failed): %v", err)
	}
	log.Printf("Успешное подключение к базе данных!")

	// Собираем слои приложения (Dependency Injection)
	txManager := db.NewTransactionManager(pool)  //менеджер транзакций
	accountRepo := db.NewAccountRepository(pool) //репозиторий аккаунтов (запросы к бд)
	eventRepo := db.NewEventRepository(pool)
	ticketRepo := db.NewTicketRepository(pool)

	bookService := service.NewBookingService(accountRepo, eventRepo, ticketRepo, txManager)

	// Автоматический сброс тестовых данных перед запуском сценариев
	if err := resetTestData(context.Background(), pool); err != nil {
		log.Fatalf("не удалось сбросить тестовые данные: %v", err)
	}
	log.Println("Тестовые данные успешно сброшены в исходное состояние.")

	// --- СЦЕНАРИЙ 1: Успешная покупка билета ---
	log.Println("=== Запуск Сценария 1 (Успех) ===")

	var userID int64 = 1
	var eventID int64 = 1

	ticket, err := bookService.BuyTicket(context.Background(), userID, eventID)
	if err != nil {
		log.Fatalf("Ошибка при покупке билета: %v", err)
	}
	// Выводим данные созданного билета (%+v выведет имена всех полей и их значения)
	log.Printf("Билет успешно создан: %+v\n", ticket)

	// Проверяем обновлённый баланс пользователя и остаток мест
	updatedAccount, err := accountRepo.GetByUserID(context.Background(), userID, false)
	if err != nil {
		log.Fatalf("Не удалось получить аккаунт: %v", err)
	}
	updatedEvent, err := eventRepo.GetByID(context.Background(), eventID, false)
	if err != nil {
		log.Fatalf("Не удалось получить мероприятие: %v", err)
	}

	log.Printf("Проверка результата -> Баланс пользователя: %d (ожидалось 850000), Осталось мест: %d (ожидалось 4)\n",
		updatedAccount.Balance,
		updatedEvent.CntAvailableSeats, // замените на имя вашего поля количества мест (например, AvailableSeats)
	)

	// --- СЦЕНАРИЙ 2: Rollback при нехватке денег ---
	log.Println("=== Запуск Сценария 2 (Rollback при нехватке денег) ===")

	var poorUserID int64 = 2

	_, err = bookService.BuyTicket(context.Background(), poorUserID, eventID)
	if err != nil {
		if errors.Is(err, domain.ErrNotEnoughMoney) {
			log.Printf("Поймана ожидаемая ошибка: %v\n", err)
		} else {
			log.Printf("Поймана неожиданная ошибка (ожидалось ErrNotEnoughMoney): %v\n", err)
		}
	} else {
		log.Fatalf("Ожидалась ошибка нехватки денег, но покупка прошла успешно!")
	}

	// Проверяем, что транзакция откатилась и количество мест не изменилось
	eventAfterRollback, err := eventRepo.GetByID(context.Background(), eventID, false)
	if err != nil {
		log.Fatalf("Не удалось получить мероприятие после отката: %v", err)
	}

	log.Printf("Проверка результата после Rollback -> Осталось мест: %d (ожидалось 4)\n",
		eventAfterRollback.CntAvailableSeats,
	)

	// --- СЦЕНАРИЙ 3: Rollback при нехватке мест ---
	log.Println("=== Запуск Сценария 3 (Rollback при нехватке мест) ===")

	var soldOutEventID int64 = 2

	_, err = bookService.BuyTicket(context.Background(), userID, soldOutEventID)
	if err != nil {
		if errors.Is(err, domain.ErrNoAvailablePlaces) {
			log.Printf("Поймана ожидаемая ошибка: %v\n", err)
		} else {
			log.Printf("Поймана неожиданная ошибка (ожидалось ErrNoAvailablePlaces): %v\n", err)
		}
	} else {
		log.Fatalf("Ожидалась ошибка при отсутствии мест, но покупка прошла успешно!")
	}

	// Проверяем, что транзакция откатилась и деньги с баланса пользователя 1 не списались
	accountAfterSoldOut, err := accountRepo.GetByUserID(context.Background(), userID, false)
	if err != nil {
		log.Fatalf("Не удалось получить аккаунт после отката: %v", err)
	}

	log.Printf("Проверка результата после Rollback -> Баланс пользователя 1: %d (ожидалось 850000)\n",
		accountAfterSoldOut.Balance,
	)

}

func resetTestData(ctx context.Context, pool *pgxpool.Pool) error {
	queries := []string{
		"TRUNCATE TABLE tickets RESTART IDENTITY;",
		"UPDATE accounts SET balance = 1000000 WHERE user_id = 1;",
		"UPDATE accounts SET balance = 0 WHERE user_id = 2;",
		"UPDATE events SET cnt_available = 5 WHERE id = 1;",
		`INSERT INTO events (id, name, cost, cnt_available) 
		 VALUES (2, 'Sold Out Rock Concert', 100000, 0) 
		 ON CONFLICT (id) DO UPDATE SET name = 'Sold Out Rock Concert', cnt_available = 0;`,
	}

	for _, query := range queries {
		if _, err := pool.Exec(ctx, query); err != nil {
			return fmt.Errorf("ошибка при выполнении запроса %q: %w", query, err)
		}
	}

	return nil
}
