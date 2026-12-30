package service

import (
	"context"
	"errors"
	"library/internal/domain"
	"library/internal/repository"
	"strings"
)

type AuthorRepository interface {
	Create(ctx context.Context, a *domain.Author) error
	GetByID(ctx context.Context, id int64) (*domain.Author, error)
}

type LibraryService struct {
	authors AuthorRepository
	books   repository.BookRepository
}

func NewLibraryService(authors AuthorRepository, books repository.BookRepository) *LibraryService {
	return &LibraryService{
		authors: authors,
		books:   books,
	}
}

func (s *LibraryService) CreateAuthor(ctx context.Context, a *domain.Author) error {
	if a == nil {
		return errors.New("author is nil")
	}
	if strings.TrimSpace(a.Name) == "" {
		return errors.New("author name cannot be empty")
	}
	return s.authors.Create(ctx, a)
}

func (s *LibraryService) GetAuthorByID(ctx context.Context, id int64) (*domain.Author, error) {
	return s.authors.GetByID(ctx, id)
}

func (s *LibraryService) CreateBook(ctx context.Context, b *domain.Book) error {
	if b == nil {
		return errors.New("book is nil")
	}
	if strings.TrimSpace(b.Title) == "" {
		return errors.New("book title cannot be empty")
	}

	author, err := s.authors.GetByID(ctx, b.AuthorID)
	if err != nil {
		return err
	}
	b.AuthorName = author.Name

	return s.books.Create(ctx, b)
}

func (s *LibraryService) GetBookByID(ctx context.Context, id int64) (*domain.Book, error) {
	return s.books.GetByID(ctx, id)
}

func (s *LibraryService) UpdateBook(ctx context.Context, b *domain.Book) error {
	if b == nil {
		return errors.New("book is nil")
	}
	if strings.TrimSpace(b.Title) == "" {
		return errors.New("book title cannot be empty")
	}

	return s.books.Update(ctx, b)
}

func (s *LibraryService) DeleteBook(ctx context.Context, id int64) error {
	return s.books.Delete(ctx, id)
}

func (s *LibraryService) ListBooks(ctx context.Context, search string, cursor int64, limit int) ([]domain.Book, int64, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	books, err := s.books.List(ctx, search, cursor, limit)
	if err != nil {
		return nil, 0, err
	}

	var nextCursor int64
	if len(books) > 0 {
		nextCursor = books[len(books)-1].ID
	}

	return books, nextCursor, nil
}
