package repository

//1. Структура (type User struct) — это «слепок» строки из базы данных. Каждое поле в структуре соответствует колонке в таблице PostgreSQL.
//2. Структура репозитория (type UserRepo struct) и его конструктор — объект, который хранит внутри себя пул соединений (pgxpool.Pool) и знает, как с ним общаться.
//3. Методы CRUD — функции, привязанные к UserRepo, которые пишут, читают, обновляют и удаляют данные через SQL-запросы (Create, GetByID, Update, Delete, List).

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

// ошибки слоя данных
var ErrUserNotFound = errors.New("user not found")

// модель пользователя
type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Age       int       `json:"age"`
	CreatedAt time.Time `json:"created_at"`
}

// структура репозитория, кот.управляет пулом соед-ний
type UserRepo struct {
	pool *pgxpool.Pool
}

// конструктор создания репозитория
func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{
		pool: pool,
	}
}

// ==========================================
// МЕТОДЫ CRUD (Практическое задание)
// ==========================================

// CREATE: Создание пользователя
func (r *UserRepo) Create(ctx context.Context, u *User) error {
	query := `
		INSERT INTO users (email, name, age)
		VALUES ($1, $2, $3)
		RETURNING id, created_at;
	`

	// Выполняем запрос и сразу сканируем сгенерированные БД ID и дату
	err := r.pool.QueryRow(ctx, query, u.Email, u.Name, u.Age).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

// GET BY ID: Поиск пользователя по ID
func (r *UserRepo) GetByID(ctx context.Context, id int64) (*User, error) {
	query := `SELECT id, email, name, age, created_at FROM users WHERE id = $1;`

	var u User
	err := r.pool.QueryRow(ctx, query, id).Scan(&u.ID, &u.Email, &u.Name, &u.Age, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by id %d: %w", id, err)
	}
	return &u, nil
}

// UPDATE: Обновление данных пользователя
func (r *UserRepo) Update(ctx context.Context, u *User) error {
	query := `
		UPDATE users
		   SET email = $1, name = $2, age = $3
		 WHERE id = $4;
	`

	// Exec используется для запросов, которые не возвращают строки данных
	cmdTag, err := r.pool.Exec(ctx, query, u.Email, u.Name, u.Age, u.ID)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// DELETE: Удаление пользователя
func (r *UserRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE id = $1;`

	cmdTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// LIST: Получение списка пользователей с пагинацией
func (r *UserRepo) List(ctx context.Context, limit, offset uint64) ([]User, error) {
	query := `SELECT id, email, name, age, created_at 
	          FROM users 
	          ORDER BY id DESC
	          LIMIT $1 OFFSET $2;
	`

	// Query возвращает rows (множество строк)
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query users list: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.Age, &u.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}
		users = append(users, u)
	}

	// Проверяем, не прервался ли цикл из-за ошибки (например, проблемы с сетью)
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return users, nil
}
