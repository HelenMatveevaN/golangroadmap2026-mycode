package repository

import (
	"context"
	"errors"
	"fmt"
	"library/internal/domain"
	"strings"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type BookRepo struct {
	pool *pgxpool.Pool
}

func NewBookRepo(pool *pgxpool.Pool) *BookRepo {
	return &BookRepo{
		pool: pool,
	}
}

func (r *BookRepo) Create(ctx context.Context, b *domain.Book) error {
	query := `
		INSERT INTO books (author_id, title, description, published_year)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at;
	`
	err := r.pool.QueryRow(
		ctx,
		query,
		b.AuthorID,
		b.Title,
		b.Description,
		b.PublishedYear,
	).Scan(&b.ID, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create book: %w", err)
	}
	return nil
}

func (r *BookRepo) GetByID(ctx context.Context, id int64) (*domain.Book, error) {
	query := `
		SELECT b.id, 
			   b.author_id,
			   a.name AS author_name,
			   b.title, 
		       COALESCE(b.description, ''), 
			   COALESCE(b.published_year, 0),   
			   b.updated_at,
			   b.created_at
		FROM books b
		JOIN authors a ON a.id = b.author_id
		WHERE b.id = $1
	`
	var b domain.Book
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&b.ID,
		&b.AuthorID,
		&b.AuthorName,
		&b.Title,
		&b.Description,
		&b.PublishedYear,
		&b.UpdatedAt,
		&b.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get book by id %d: %w", id, err)
	}
	return &b, nil
}

func (r *BookRepo) Update(ctx context.Context, b *domain.Book) error {
	query := `
		UPDATE books
		   SET author_id = $1, 
		       title = $2,
			   description = $3,
			   published_year = $4,
			   updated_at = NOW()
		WHERE id = $5
	`
	cmdTag, err := r.pool.Exec(
		ctx,
		query,
		b.AuthorID,
		b.Title,
		b.Description,
		b.PublishedYear,
		b.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update book %d: %w", b.ID, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *BookRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM books WHERE id = $1;`
	cmdTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete book %d: %w", id, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *BookRepo) List(ctx context.Context, search string, cursor int64, limit int) ([]domain.Book, error) {
	if limit <= 0 {
		limit = 10
	}

	var conditions []string
	var args []interface{}

	if search != "" {
		args = append(args, search)
		conditions = append(conditions, fmt.Sprintf("b.search_vector @@ plainto_tsquery('russian', $%d)", len(args)))
	}
	if cursor > 0 {
		args = append(args, cursor)
		conditions = append(conditions, fmt.Sprintf("b.id < $%d", len(args)))
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	args = append(args, limit)

	query := fmt.Sprintf(`
		SELECT b.id, b.author_id, a.name AS author_name, b.title,
			   COALESCE(b.description, ''), COALESCE(b.published_year, 0),
			   b.updated_at, b.created_at
		email, name, age, created_at 
		FROM books b
		JOIN authors a ON a.id = b.author_id
		%s 
		ORDER BY b.id DESC
		LIMIT $%d;
	`, whereClause, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query books list: %w", err)
	}
	defer rows.Close()

	var books []domain.Book
	for rows.Next() {
		var b domain.Book
		err := rows.Scan(
			&b.ID,
			&b.AuthorID,
			&b.AuthorName,
			&b.Title,
			&b.Description,
			&b.PublishedYear,
			&b.UpdatedAt,
			&b.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan book row: %w", err)
		}
		books = append(books, b)
	}

	// Проверяем, не прервался ли цикл из-за ошибки (например, проблемы с сетью)
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}
	return books, nil
}
