package domain

import "errors"

var (
	ErrAccountNotFound = errors.New("user account not found") //счет пользователя не найден
	ErrEventNotFound = errors.New("event not found")   //мероприятие не найдено
	ErrNotEnoughMoney = errors.New("insufficient funds in the account") //недостаточно средств на балансе
	ErrNoAvailablePlaces = errors.New("no spots left for the event") //свободные места на мероприятие закончились
)