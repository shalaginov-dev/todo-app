package handler

import (
	"encoding/json"
	"net/http"
	"todo-app/internal"
)

type Handler struct {
	storage *internal.TaskStorage
}

func NewTaskHandler(storage *internal.TaskStorage) *Handler {
	return &Handler{storage: storage}
}

func (h *Handler) GetTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "incorrect method", http.StatusMethodNotAllowed)
		return
	}
	tasks := h.storage.GetAll()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(tasks); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
