package repository

import (
	"notes-api/internal/domain"
	"sync"
)

type MemoryRepository struct {
	mu     sync.RWMutex
	notes  map[int64]domain.Note
	nextID int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		notes:  make(map[int64]domain.Note),
		nextID: 1,
	}
}

func (r *MemoryRepository) Create(note domain.Note) (domain.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	note.ID = r.nextID
	r.nextID++
	r.notes[note.ID] = note

	return note, nil
}

func (r *MemoryRepository) GetByID(id int64) (domain.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	note, ok := r.notes[id]
	if !ok {
		return domain.Note{}, domain.ErrNotFound
	}

	return note, nil
}

func (r *MemoryRepository) GetAll() ([]domain.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	nt := make([]domain.Note, 0, len(r.notes))

	for _, note := range r.notes {
		nt = append(nt, note)
	}

	return nt, nil
}

func (r *MemoryRepository) Update(note domain.Note) (domain.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.notes[note.ID]
	if !ok {
		return domain.Note{}, domain.ErrNotFound
	}
	r.notes[note.ID] = note

	return note, nil
}

func (r *MemoryRepository) Delete(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.notes[id]
	if !ok {
		return domain.ErrNotFound
	}

	delete(r.notes, id)

	return nil
}
