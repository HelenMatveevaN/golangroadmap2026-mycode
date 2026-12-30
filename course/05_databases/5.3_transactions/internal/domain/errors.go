package domain

// domain/ Слой Бизнес-сущностей (Чистые структуры и ошибки)
/*
1. Не знает ни про какой Postgres, ни про pgx, ни про сеть. 
Здесь лежат простые Go-структуры данных 
и глобальные ошибки бизнеса. 
Этот слой никогда ничего не импортирует из других внутренних папок.
*/

// Единые ошибки (ErrInsufficientFunds, ErrAccountNotFound)

import "errors"

//чистые бизнес-ошибки, которые поймет и сервис, и фронтенд, 
//без привязки к SQL
var (
	ErrAccountNotFound   = errors.New("account not found")
	ErrInsufficientFunds = errors.New("insufficient funds") //недостаточно средств
	ErrSameAccount       = errors.New("cannot transfer money to the same account")
	ErrInvalidAmount     = errors.New("transfer amount must be positive")
	ErrCurrencyMismatch  = errors.New("account currencies do not match") // несовпадение валют счетов
)