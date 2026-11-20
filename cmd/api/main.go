package main

import (
	"log"
	"net/http"
	"todo-app/internal/handler"

	"todo-app/internal"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "incorrect method", http.StatusMethodNotAllowed)
		return
	}
	w.Write([]byte("OK"))
}

func main() {
	storage := internal.NewTaskStorage()
	newHandler := handler.NewTaskHandler(storage)

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/tasks", newHandler.GetTasks)
	log.Println("server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("server start on :8080 error:", err)
	}
}
