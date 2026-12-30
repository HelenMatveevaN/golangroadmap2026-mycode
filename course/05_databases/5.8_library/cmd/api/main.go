package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"library/internal/handler"
	"library/internal/repository"
	"library/internal/service"

	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	// 1. Подключение к PostgreSQL (pgx/v4)
	dsn := "postgres://sakila:sakila@127.0.0.1:5432/library_v2?sslmode=disable"
	pool, err := pgxpool.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("не удалось подключиться к PostgreSQL: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("PostgreSQL не отвечает на ping: %v", err)
	}

	// 2. Подключение к Redis (go-redis/v9)
	rdb := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Redis не отвечает на ping: %v", err)
	}

	// 3. Сборка слоёв (Dependency Injection снизу вверх)
	authorRepo := repository.NewAuthorRepo(pool)
	bookRepo := repository.NewBookRepo(pool)
	cachedBookRepo := repository.NewCachedBookRepo(bookRepo, rdb, 5*time.Minute)

	libService := service.NewLibraryService(authorRepo, cachedBookRepo)
	libHandler := handler.NewLibraryHandler(libService)

	// 4. Регистрация маршрутов и запуск HTTP-сервера
	mux := http.NewServeMux()
	libHandler.RegisterRoutes(mux)

	log.Println("Сервер library запущен на :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
