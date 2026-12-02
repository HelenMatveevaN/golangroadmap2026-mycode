package main 

//Практика: перевод денег между счетами в транзакции 
//с rollback при ошибке.

//# Точка входа: инициализация пула БД, репозиториев, сервисов

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"

	"go_project/internal/repository/db"
	"go_project/internal/service"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. Строка подключения к контейнеру postgres-sakila
	dsn := "postgres://sakila:secret@localhost:5432/sakila?sslmode=disable"

	pool, err := pgxpool.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("ошибка создания пула: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("база данных не отвечает: %v", err)
	}
	fmt.Println("✅ Успешное подключение к БД!")

	// 2. Собираем слои приложения (Dependency Injection)
	txManager := db.NewTransactionManager(pool)     //менеджер транзакций
	accountRepo := db.NewAccountRepository(pool)	//репозиторий аккаунтов (запросы к бд)
	transferService := service.NewTransferService(accountRepo, txManager) //сервис переводов с основной бизнес-логикой

	// Вспомогательная функция для красивого вывода текущих балансов
	printBalances := func(label string) {
		acc1, err := accountRepo.GetByID(ctx, 1, false)
		if err != nil {
			log.Fatalf("ошибка получения счета 1: %v", err)
		}
		acc2, err := accountRepo.GetByID(ctx, 2, false)
		if err != nil {
			log.Fatalf("ошибка получения счета 2: %v", err)
		}		
		fmt.Printf("[%s] Счет 1: %d | Счет 2: %d\n", label, acc1.Balance, acc2.Balance)
	}

	// Сначала сбрасываем балансы в БД
	_, _ = pool.Exec(ctx, "UPDATE account SET balance = 1000 WHERE id = 1")
	_, _ = pool.Exec(ctx, "UPDATE account SET balance = 500 WHERE id = 2")


	printBalances("Старт")


	// 3. Тест 1: Успешный перевод 300 со счета 1 на счет 2
	fmt.Println("\n--- Тест 1: Перевод 300 (Успех) ---")
	if err := transferService.TransferMoney(ctx, 1, 2, 300); err != nil {
		log.Printf("Неожиданная ошибка перевода: %v\n", err)
	} else {
		fmt.Println("✅ Перевод выполнен успешно!")
	}
	printBalances("После Теста 1")

	// 4. Тест 2: Попытка перевести 5000 (Недостаточно средств -> Rollback)
	fmt.Println("\n--- Тест 2: Перевод 5000 (Ожидаем ошибку и Rollback) ---")
	if err := transferService.TransferMoney(ctx, 1, 2, 5000); err != nil {
		fmt.Printf("✅ Ожидаемая ошибка поймана: %v\n", err)
	}
	printBalances("После Теста 2")

	
	fmt.Println("\n--- Тест 3: Конкурентные встречные переводы (Проверка Deadlock) ---")
	var wg sync.WaitGroup

	testCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Запускаем 10 переводов 1 -> 2 по 10 единиц
	// и 10 встречных переводов 2 -> 1 по 10 единиц
	for i := 0; i < 10; i++ {
		wg.Add(2)

		go func(){
			defer wg.Done()
			if err := transferService.TransferMoney(testCtx, 1, 2, 10); err != nil {
				fmt.Printf("Ошибка 1 -> 2: %v\n", err)
			}
		}()
		go func(){
			defer wg.Done()
			if err := transferService.TransferMoney(testCtx, 2, 1, 10); err != nil {
				fmt.Printf("Ошибка 2 -> 1: %v\n", err)
			}
		}()
	}

	wg.Wait() // Ждем завершения всех 20 горутин
	printBalances("После Теста 3 (должны остаться 700 и 800)")
}