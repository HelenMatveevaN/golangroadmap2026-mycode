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

	"user_repo_codegen/internal/db"
)

// ошибки слоя данных
var ErrUserNotFound = errors.New("user not found")

// модель пользователя
type User struct {
	ID        int64
	Email     string
	Name      string
	Age       int
	CreatedAt time.Time
}

// структура репозитория, кот.управляет пулом соед-ний
type UserRepo struct {
	q    *db.Queries
	pool *pgxpool.Pool
}

// конструктор создания репозитория
func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{
		q:    db.New(pool),
		pool: pool,
	}
}

// ==========================================
// МЕТОДЫ CRUD (Практическое задание)
// ==========================================

// CREATE: Создание пользователя
func (r *UserRepo) Create(ctx context.Context, u *User) error {
	dbUser, err := r.q.CreateUser(ctx, db.CreateUserParams{
		Email: u.Email,
		Name:  u.Name,
		Age:   int32(u.Age),
	})
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	u.ID = dbUser.ID
	u.CreatedAt = dbUser.CreatedAt

	return nil
}

// GET BY ID: Поиск пользователя по ID
func (r *UserRepo) GetByID(ctx context.Context, id int64) (*User, error) {
	dbUser, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by id %d: %w", id, err)
	}

	return &User{
		ID:        dbUser.ID,
		Email:     dbUser.Email,
		Name:      dbUser.Name,
		Age:       int(dbUser.Age),
		CreatedAt: dbUser.CreatedAt,
	}, nil
}

// UPDATE: Обновление данных пользователя
func (r *UserRepo) Update(ctx context.Context, u *User) error {
	_, err := r.q.UpdateUser(ctx, db.UpdateUserParams{
		ID:    u.ID,
		Email: u.Email,
		Name:  u.Name,
		Age:   int32(u.Age),
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

// DELETE: Удаление пользователя
func (r *UserRepo) Delete(ctx context.Context, id int64) error {
	rowsAffected, err := r.q.DeleteUser(ctx, id)

	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if rowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

// LIST: Получение списка пользователей с пагинацией
func (r *UserRepo) List(ctx context.Context, limit, offset uint64) ([]User, error) {
	dbUsers, err := r.q.ListUsers(ctx, db.ListUsersParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query users list: %w", err)
	}

	users := make([]User, 0, len(dbUsers))
	for _, dbUser := range dbUsers {
		users = append(users, User{
			ID:        dbUser.ID,
			Email:     dbUser.Email,
			Name:      dbUser.Name,
			Age:       int(dbUser.Age),
			CreatedAt: dbUser.CreatedAt,
		})
	}

	return users, nil
}
