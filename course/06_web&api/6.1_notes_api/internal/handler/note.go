package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"notes-api/internal/domain"
	"notes-api/internal/service"
	"strconv"
)

type createNoteRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type updateNoteRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type NoteHandler struct {
	service *service.NoteService
}

func NewNoteHandler(service *service.NoteService) *NoteHandler {
	return &NoteHandler{
		service: service,
	}
}

func (h *NoteHandler) writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data) //обработка ошибки
}

func (h *NoteHandler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, map[string]string{"error": message})
}

// Create для POST /notes
func (h *NoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body") //400
		return
	}

	//вызов бизнес-логики
	note, err := h.service.Create(req.Title, req.Content)

	//разбор ошибок сервиса
	if errors.Is(err, domain.ErrEmptyTitle) {
		h.writeError(w, http.StatusBadRequest, "title cannot be empty") //400
		return
	}
	//вина сервера
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "internal server error") //500
		return
	}

	//успешный ответ
	h.writeJSON(w, http.StatusCreated, note) //201
}

// GetAll для GET /notes
func (h *NoteHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	notes, err := h.service.GetAll()

	//вина сервера
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "internal server error") //500
		return
	}

	h.writeJSON(w, http.StatusOK, notes) //200
}

// GetByID для GET /notes/{id}
func (h *NoteHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid note id") //400
		return
	}

	//обращение к сервису и маппинг ошибок
	note, err := h.service.GetByID(id)

	if errors.Is(err, domain.ErrNotFound) {
		h.writeError(w, http.StatusNotFound, "note not found") //404
		return
	}
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "internal server error") //500
		return
	}

	h.writeJSON(w, http.StatusOK, note) //200
}

// Update для PUT /notes/{id}
func (h *NoteHandler) Update(w http.ResponseWriter, r *http.Request) {
	//проверь адрес
	id, err := parseID(r)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid note id") //400
		return
	}

	//проверь body
	var req updateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body") //400
		return
	}

	//вызов сервиса
	updatedNote, err := h.service.Update(
		domain.Note{
			ID:      id,
			Title:   req.Title,
			Content: req.Content,
		})

	//разбери результат
	if errors.Is(err, domain.ErrEmptyTitle) {
		h.writeError(w, http.StatusBadRequest, "title cannot be empty") //400
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		h.writeError(w, http.StatusNotFound, "note not found") //404
		return
	}
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "internal server error") //500
		return
	}

	h.writeJSON(w, http.StatusOK, updatedNote)
}

// Delete для DELETE /notes/{id}
func (h *NoteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	//проверь адрес
	id, err := parseID(r)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid note id") //400
		return
	}

	//вызов сервиса
	err = h.service.Delete(id)

	//разбери результат
	if errors.Is(err, domain.ErrNotFound) {
		h.writeError(w, http.StatusNotFound, "id not found") //404
		return
	}
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "internal server error") //500
		return
	}

	w.WriteHeader(http.StatusNoContent) //204
}

// parseID - разбор ID (утилита)
func parseID(r *http.Request) (int64, error) {
	//проверь адрес
	idStr := r.PathValue("id")             //id из нового роутера
	return strconv.ParseInt(idStr, 10, 64) //10-ричн, 64-разрядн-ть
}
