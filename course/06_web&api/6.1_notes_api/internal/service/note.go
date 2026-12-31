package service

import (
	"notes-api/internal/domain"
	"strings"
	"time"
)

/*
	1. объявляем интерфейс NoteRepository, структуру NoteService и 5 методов (Create, GetByID, GetAll, Update, Delete).
*/

type NoteRepository interface {
	Create(note domain.Note) (domain.Note, error)
	GetByID(id int64) (domain.Note, error)
	GetAll() ([]domain.Note, error)
	Update(note domain.Note) (domain.Note, error)
	Delete(id int64) error
}

type NoteService struct {
	repo NoteRepository
}

func NewNoteService(repo NoteRepository) *NoteService {
	return &NoteService{
		repo: repo,
	}
}

func (s *NoteService) Create(title, content string) (domain.Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return domain.Note{}, domain.ErrEmptyTitle
	}

	now := time.Now()

	note := domain.Note{
		Title:     title,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	}

	return s.repo.Create(note)
}

func (s *NoteService) GetByID(id int64) (domain.Note, error) {
	return s.repo.GetByID(id)
}

func (s *NoteService) GetAll() ([]domain.Note, error) {
	return s.repo.GetAll()
}

func (s *NoteService) Update(note domain.Note) (domain.Note, error) {
	title := strings.TrimSpace(note.Title)
	if title == "" {
		return domain.Note{}, domain.ErrEmptyTitle
	}

	existing, err := s.repo.GetByID(note.ID)
	if err != nil {
		return domain.Note{}, err
	}

	existing.Title = title
	existing.Content = note.Content
	existing.UpdatedAt = time.Now()

	return s.repo.Update(existing)
}

func (s *NoteService) Delete(id int64) error {
	return s.repo.Delete(id)
}
