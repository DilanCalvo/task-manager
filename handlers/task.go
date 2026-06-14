package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"task-manager/store"
	//"task-manager/models"
)

type TaskHandler struct {
	store *store.TaskStore
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) error {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    return json.NewEncoder(w).Encode(data)
}

func NewTaskHandler(s *store.TaskStore) *TaskHandler {
	return &TaskHandler{store: s}
}

func (h *TaskHandler) HandleGetAll(w http.ResponseWriter, r *http.Request) {
	tasks := h.store.GetAll()
	writeJSON(w, http.StatusOK, tasks)
}

func (h *TaskHandler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
		Description string `json:"description"`
	}

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Title == ""{
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	task := h.store.Create(req.Title, req.Description)
	writeJSON(w, http.StatusCreated, task)
}


func (h *TaskHandler) HandleGetOne(w http.ResponseWriter, r *http.Request){
	IDStr := r.PathValue("id")
	ID, err := strconv.Atoi(IDStr)

	if err != nil{
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	task, exists := h.store.GetById(ID)
	if !exists { 
		http.Error(w, "Task Not Found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) HandleUpdate(w http.ResponseWriter, r *http.Request){
	IDStr := r.PathValue("id")
	ID, err := strconv.Atoi(IDStr)

	if err != nil{
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Title string `json:"title"`
		Description string `json:"description"`
		Done bool `json:"done"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	task, err := h.store.Update(ID, req.Title, req.Description, req.Done)
	if err != nil {
		http.Error(w, "Task Not Found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) HandleDelete(w http.ResponseWriter, r *http.Request) {
	IDStr := r.PathValue("id")
	ID, err := strconv.Atoi(IDStr)

	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if !h.store.Delete(ID) {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}