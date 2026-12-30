package handler

import (
	"encoding/json"
	"errors"
	"library/internal/domain"
	"library/internal/service"
	"net/http"
	"strconv"
)

type LibraryHandler struct {
	svc *service.LibraryService
}

func NewLibraryHandler(svc *service.LibraryService) *LibraryHandler {
	return &LibraryHandler{
		svc: svc,
	}
}

func (h *LibraryHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /authors", h.CreateAuthor)
	mux.HandleFunc("GET /authors/{id}", h.GetAuthorByID)
	mux.HandleFunc("POST /books", h.CreateBook)
	mux.HandleFunc("GET /books/{id}", h.GetBookByID)
	mux.HandleFunc("PUT /books/{id}", h.UpdateBook)
	mux.HandleFunc("DELETE /books/{id}", h.DeleteBook)
	mux.HandleFunc("GET /books", h.ListBooks)
}

// --- Авторы ---

func (h *LibraryHandler) CreateAuthor(w http.ResponseWriter, r *http.Request) {
	var a domain.Author
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	if err := h.svc.CreateAuthor(r.Context(), &a); err != nil {
		mapError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, a)
}

func (h *LibraryHandler) GetAuthorByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid author id"})
		return
	}

	author, err := h.svc.GetAuthorByID(r.Context(), id)
	if err != nil {
		mapError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, author)
}

// --- Книги ---

func (h *LibraryHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var b domain.Book
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	if err := h.svc.CreateBook(r.Context(), &b); err != nil {
		mapError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, b)
}

func (h *LibraryHandler) GetBookByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid book id"})
		return
	}

	book, err := h.svc.GetBookByID(r.Context(), id)
	if err != nil {
		mapError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, book)
}

func (h *LibraryHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid book id"})
		return
	}

	var b domain.Book
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	b.ID = id

	if err := h.svc.UpdateBook(r.Context(), &b); err != nil {
		mapError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, b)
}

func (h *LibraryHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid book id"})
		return
	}

	if err := h.svc.DeleteBook(r.Context(), id); err != nil {
		mapError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *LibraryHandler) ListBooks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	search := q.Get("search")
	cursor, _ := strconv.ParseInt(q.Get("cursor"), 10, 64)
	limit, _ := strconv.Atoi(q.Get("limit"))

	books, nextCursor, err := h.svc.ListBooks(r.Context(), search, cursor, limit)
	if err != nil {
		mapError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":       books,
		"next_cursor": nextCursor,
	})
}

// --- Хелперы ---

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func mapError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}
