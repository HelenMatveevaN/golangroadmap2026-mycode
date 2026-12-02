package domain

// domain/ Слой Бизнес-сущностей (Чистые структуры и ошибки)
/*
1. Не знает ни про какой Postgres, ни про pgx, ни про сеть. 
Здесь лежат простые Go-структуры данных 
и глобальные ошибки бизнеса. 
Этот слой никогда ничего не импортирует из других внутренних папок.
*/

// Структура Account (ID, UserID, Balance)

import (
	"context"
	"time"
)

// Account представляет банковский счет пользователя
type Account struct {
	ID 			int64		`json:"id"`
	UserID		int64		`json:"user_id"`
	Balance		int64 		`json:"balance"`    // Баланс в копейках/центах (100 = 1 рубль/доллар)
	Currency	string 		`json:"currency"`	// Код валюты (например, "RUB", "USD")
	UpdatedAt	time.Time 	`json:"updated_at"`
}

// Слой Данных (Инфраструктура / SQL)
// Интерфейсы репозиториев (чтобы сервис не зависел от Postgres)

//опишем интерфейс, от которого будет зависеть наш будущий сервис.

// AccountRepository описывает атомарные операции со счетами в БД
type AccountRepository interface {
	GetByID(ctx context.Context, id int64, forUpdate bool) (*Account, error) // GetByID получает счет по его ID.
	UpdateBalance(ctx context.Context, id int64, newBalance int64) error // UpdateBalance обновляет баланс конкретного счета
}

// TransactionManager описывает контракт для управления транзакциями на уровне бизнес-логики
type TransactionManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}