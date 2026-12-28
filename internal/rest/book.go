package rest

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"ddd/model"
)

type BookService interface {
	Create(b model.Book) model.Book
	GetById(id int) (model.Book, error)
	Deletebyid(id int) (bool, error)
	Update(id int, b model.Book) (model.Book, error)
}

type BookHandler struct {
	svc BookService
}

func NewBookHandler(svc BookService) *BookHandler {
	return &BookHandler{svc: svc}
}

func (h *BookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var b model.Book
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeError(w, http.StatusBadRequest, "noto'g'ri JSON")
		return
	}
	writeJSON(w, http.StatusCreated, h.svc.Create(b))

}
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (h *BookHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id kerak", http.StatusBadRequest)
		return
	}
	book, err := h.svc.GetById(id)
	if errors.Is(err, model.ErrNotFound) {
		http.Error(w, "kitob topilmadi", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, book)
}
func (h *BookHandler) DeleteByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id kerak", http.StatusBadRequest)
		return
	}
	book, err := h.svc.Deletebyid(id)
	if errors.Is(err, model.ErrNotFound) {
		http.Error(w, "kitob topilmadi", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, book)
}

func (h *BookHandler) Updateid(w http.ResponseWriter, r *http.Request) {
	var b model.Book
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeError(w, http.StatusBadRequest, "noto'g'ri JSON")
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "idda xato")
		return
	}

	book, err := h.svc.Update(id, b)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			writeError(w, http.StatusNotFound, "kitob topilmadi")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, book)
}
