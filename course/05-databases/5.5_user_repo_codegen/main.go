package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"

	"user_repo_codegen/internal/repository"
)

func main() {
	ctx := context.Background()

	connString := "postgres://postgres:secret@localhost:5432/postgres?sslmode=disable"

	log.Println("Подключение к базе данных...")

	// Контекст с таймаутом на 5 секунд специально для инициализации пула
	initCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Открываем пул соединений
	pool, err := pgxpool.Connect(initCtx, connString)
	if err != nil {
		log.Fatalf("не удалось настроить пул БД: %v\n", err)
	}
	defer pool.Close()

	log.Println("Успешно подключено к PostgreSQL через pgxpool!")

	// Простая проверка соединения
	var version string
	err = pool.QueryRow(ctx, "SELECT version()").Scan(&version)
	if err != nil {
		log.Fatalf("ошибка при запросе версии БД: %v", err)
	}
	fmt.Println("✅ Пул подключён успешно!")
	fmt.Println("Версия PostgreSQL:", version)

	// Автоматически создаем таблицу users, если её еще нет (для удобства практики)
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS users (
		id BIGSERIAL PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		age INT NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	);`

	_, err = pool.Exec(ctx, createTableQuery)
	if err != nil {
		log.Fatalf("Не удалось создать таблицу: %v\n", err)
	}

	// Инициализируем наш репозиторий, передавая туда пул
	repo := repository.NewUserRepo(pool)

	// =================================================================
	// ТЕСТИРОВАНИЕ CRUD-МЕТОДОВ
	// =================================================================

	// А. Тестируем CREATE
	log.Println("--- Тест CREATE ---")
	newUser := &repository.User{
		Email: fmt.Sprintf("test-%d@example.com", time.Now().UnixNano()), // генерируем уникальный email
		Name:  "Алексей",
		Age:   28,
	}

	err = repo.Create(ctx, newUser)
	if err != nil {
		log.Fatalf("Ошибка при создании пользователя: %v\n", err)
	}
	fmt.Printf("Пользователь успешно создан! ID: %d, Время: %v\n", newUser.ID, newUser.CreatedAt)

	// Б. Тестируем GET BY ID
	log.Println("--- Тест GET BY ID ---")
	fetchedUser, err := repo.GetByID(ctx, newUser.ID)
	if err != nil {
		log.Fatalf("Ошибка при поиске пользователя: %v\n", err)
	}
	fmt.Printf("Найден пользователь: %s (%s), возраст: %d\n", fetchedUser.Name, fetchedUser.Email, fetchedUser.Age)

	// В. Тестируем UPDATE
	log.Println("--- Тест UPDATE ---")
	fetchedUser.Name = "Алексей Обновленный"
	fetchedUser.Age = 29
	err = repo.Update(ctx, fetchedUser)
	if err != nil {
		log.Fatalf("Ошибка при обновлении пользователя: %v\n", err)
	}
	log.Println("Данные пользователя успешно обновлены!")

	// Г. Тестируем LIST
	log.Println("--- Тест LIST ---")
	users, err := repo.List(ctx, 10, 0) // Лимит 10, смещение 0
	if err != nil {
		log.Fatalf("Ошибка при получении списка: %v\n", err)
	}
	fmt.Printf("Всего пользователей в выборке: %d\n", len(users))
	for _, u := range users {
		fmt.Printf("- ID: %d, Name: %s, Age: %d\n", u.ID, u.Name, u.Age)
	}

	// Д. Тестируем DELETE
	log.Println("--- Тест DELETE ---")
	err = repo.Delete(ctx, newUser.ID)
	if err != nil {
		log.Fatalf("Ошибка при удалении пользователя: %v\n", err)
	}
	log.Println("Пользователь успешно удален!")

	// Е. Проверяем, что пользователя действительно больше нет
	_, err = repo.GetByID(ctx, newUser.ID)
	if errors.Is(err, repository.ErrUserNotFound) {
		log.Println("Проверка успешна: метод GetByID вернул ErrUserNotFound после удаления!")
	} else {
		log.Fatalf("Что-то пошло не так, вместо ошибки найдено: %v\n", err)
	}

	log.Println("🎉 Все тесты CRUD репозитория успешно пройдены!")
}
