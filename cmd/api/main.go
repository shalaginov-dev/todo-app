package main

import (
	"log"
	"net/http"
	"todo-app/internal/handler"
	"todo-app/internal/repository"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "incorrect method", http.StatusMethodNotAllowed)
		return
	}
	w.Write([]byte("OK"))
}

func main() {
	storage := repository.NewTaskStorage()
	newHandler := handler.NewTaskHandler(storage)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /tasks", newHandler.GetTasks)
	mux.HandleFunc("POST /tasks", newHandler.CreateTask)
	mux.HandleFunc("GET /tasks/{id}", newHandler.GetTaskByID)
	log.Println("server started on :8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal("server start on :8080 error:", err)
	}
}
