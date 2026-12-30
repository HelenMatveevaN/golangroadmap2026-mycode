package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/redis/go-redis/v9"

	"redis_practice/internal/repository"
)

func main() {
	// Контекст с таймаутом на 5 секунд специально для инициализации пула
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. Подключаемся к PostgreSQL через pgx/v4
	pgDSN := "postgres://sakila:sakila@127.0.0.1:5432/sakila?sslmode=disable"
	pool, err := pgxpool.Connect(ctx, pgDSN)
	if err != nil {
		log.Fatalf("не удалось подключиться к PostgreSQL: %v\n", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("PostgreSQL не отвечает на Ping: %v\n", err)
	}
	log.Println("Успешное подключение к PostgreSQL!")

	// 2. Подключаемся к Redis и проверяем Ping
	rdb := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
	})
	defer func() {
		if err := rdb.Close(); err != nil {
			log.Printf("ошибка при закрытии клиента Redis: %v", err)
		}
	}()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Redis не отвечает на Ping: %v\n", err)
	}
	log.Println("Успешное подключение к Redis!")

	// Очищаем возможный старый кэш перед запуском теста для чистоты эксперимента
	rdb.FlushDB(ctx)

	// 3. Инициализируем базовый репозиторий и кэширующий декоратор с TTL = 5 минут
	baseRepo := repository.NewUserRepo(pool)
	cachedRepo := repository.NewCachedUserRepo(baseRepo, rdb, 5*time.Minute)

	_ = cachedRepo
	fmt.Println("Инфраструктура готова к запуску тестового сценария!")

	// --- ПОКАЗАТЕЛЬНЫЙ СЦЕНАРИЙ CACHE-ASIDE ---

	// Шаг 1: Создаём нового пользователя (используем уникальный email через UnixNano)
	user := &repository.User{
		Email: fmt.Sprintf("alice_%d@example.com", time.Now().UnixNano()),
		Name:  "Alice",
		Age:   28,
	}
	if err := cachedRepo.Create(ctx, user); err != nil {
		log.Fatalf("ошибка Create: %v", err)
	}
	log.Printf("=== 1. Создан пользователь: ID=%d, Name=%s, Age=%d ===\n", user.ID, user.Name, user.Age)

	// Шаг 2: 1-й вызов GetByID -> Cache Miss (идёт в PostgreSQL и сохраняет в Redis)
	log.Println("=== 2. 1-й вызов GetByID (ожидаем Cache Miss -> запрос в БД) ===")
	u1, err := cachedRepo.GetByID(ctx, user.ID)
	if err != nil {
		log.Fatalf("ошибка 1-го GetByID: %v", err)
	}
	log.Printf("Получен пользователь: %+v\n", u1)

	// Шаг 3: 2-й вызов GetByID -> Cache Hit (берёт из Redis, в логе появится [CACHE HIT])
	log.Println("=== 3. 2-й вызов GetByID (ожидаем [CACHE HIT] из Redis) ===")
	u2, err := cachedRepo.GetByID(ctx, user.ID)
	if err != nil {
		log.Fatalf("ошибка 2-го GetByID: %v", err)
	}
	log.Printf("Получен пользователь: %+v\n", u2)

	// Шаг 4: Вызов Update -> обновляет в БД и удаляет ключ из Redis ([CACHE INVALIDATE])
	log.Println("=== 4. Вызов Update (ожидаем [CACHE INVALIDATE]) ===")
	user.Name = "Alice Updated"
	user.Age = 29
	if err := cachedRepo.Update(ctx, user); err != nil {
		log.Fatalf("ошибка Update: %v", err)
	}

	// Шаг 5: 3-й вызов GetByID -> снова Cache Miss (идёт в БД за свежими данными и заново кэширует)
	log.Println("=== 5. 3-й вызов GetByID (ожидаем Cache Miss и свежие данные из БД) ===")
	u3, err := cachedRepo.GetByID(ctx, user.ID)
	if err != nil {
		log.Fatalf("ошибка 3-го GetByID: %v", err)
	}
	log.Printf("Получен обновлённый пользователь: %+v\n", u3)
}
