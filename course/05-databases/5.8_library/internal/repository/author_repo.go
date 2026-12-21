package repository

import (
	"context"
	"errors"
	"fmt"

	"library/internal/domain"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type AuthorRepo struct {
	pool *pgxpool.Pool
}

func NewAuthorRepo(pool *pgxpool.Pool) *AuthorRepo {
	return &AuthorRepo{
		pool: pool,
	}
}

func (r *AuthorRepo) Create(ctx context.Context, a *domain.Author) error {
	query := `
		INSERT INTO authors (name, bio)
		VALUES ($1, $2)
		RETURNING id, created_at;
	`
	err := r.pool.QueryRow(ctx, query, a.Name, a.Bio).Scan(&a.ID, &a.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create author: %w", err)
	}
	return nil
}

func (r *AuthorRepo) GetByID(ctx context.Context, id int64) (*domain.Author, error) {
	query := `
		SELECT id, name, COALESCE(bio, ''), created_at
		FROM authors
		WHERE id = $1
	`
	var a domain.Author
	err := r.pool.QueryRow(ctx, query, id).Scan(&a.ID, &a.Name, &a.Bio, &a.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get author by id %d: %w", id, err)
	}
	return &a, nil
}
