package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"todo-app/internal/repository"
)

type Handler struct {
	storage *repository.TaskStorage
}

type Request struct {
	Title string `json:"title"`
}

func NewTaskHandler(storage *repository.TaskStorage) *Handler {
	return &Handler{storage: storage}
}

func (h *Handler) GetTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.storage.GetAll()

	v, err := json.Marshal(tasks)
	if err != nil {
		http.Error(w, "failed to get tasks", http.StatusInternalServerError)
		log.Printf("failed to encode tasks: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(v); err != nil {
		log.Printf("failed to response: %v", err)
	}
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var request Request
	err := json.NewDecoder(r.Body).Decode(&request)
	trimTitle := strings.TrimSpace(request.Title)

	if err != nil {
		http.Error(w, "incorrect JSON", http.StatusBadRequest)
		return
	}
	if trimTitle == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	task := h.storage.Create(trimTitle)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(task); err != nil {
		log.Printf("failed to encode task: %v", err)
	}
}

func (h *Handler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "incorrect ID", http.StatusBadRequest)
		return
	}

	task, err := h.storage.GetTaskByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, "something went wrong", http.StatusInternalServerError)
		log.Printf("get task by id error: %v", err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(task); err != nil {
		log.Printf("failed to encode task: %v", err)
	}
}
