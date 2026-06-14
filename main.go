package main

import (
	"log"
	"net/http"

	"task-manager/handlers"
	"task-manager/store"
)

func main() {
	// Build the dependency chain: store to handler.
	taskStore := store.NewTaskStore()
	taskHandler := handlers.NewTaskHandler(taskStore)

	// Go 1.22+ lets us put the HTTP method and a path variable {id} directly in the route pattern, so each method gets its own handler
	// and we read the id with r.PathValue("id"). No manual switch needed.
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tasks", taskHandler.HandleGetAll)
	mux.HandleFunc("POST /tasks", taskHandler.HandleCreate)
	mux.HandleFunc("GET /tasks/{id}", taskHandler.HandleGetOne)
	mux.HandleFunc("PUT /tasks/{id}", taskHandler.HandleUpdate)
	mux.HandleFunc("DELETE /tasks/{id}", taskHandler.HandleDelete)

	addr := ":8080"
	log.Printf("Task Manager API listening on %s", addr)

	// ListenAndServe only returns when the server stops, always with an error.
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
