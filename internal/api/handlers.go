package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Todo struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

type Handler struct {
	todos  []Todo
	mu     sync.RWMutex
	nextID int
}

func NewHandler() *Handler {
	return &Handler{
		todos:  make([]Todo, 0),
		nextID: 1,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.URL.Path {
	case "/todos", "/todos/":
		switch r.Method {
		case http.MethodGet:
			h.getTodos(w, r)
		case http.MethodPost:
			h.createTodo(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	default:
		if r.Method == http.MethodPut || r.Method == http.MethodDelete {
			var id int
			if _, err := fmt.Sscanf(r.URL.Path, "/todos/%d", &id); err == nil {
				if r.Method == http.MethodPut {
					h.updateTodo(w, r, id)
				} else {
					h.deleteTodo(w, r, id)
				}
				return
			}
		}
		http.NotFound(w, r)
	}
}

func (h *Handler) getTodos(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	json.NewEncoder(w).Encode(h.todos)
}

func (h *Handler) createTodo(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text string `json:"text"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Text == "" {
		http.Error(w, "Text is required", http.StatusBadRequest)
		return
	}

	h.mu.Lock()
	todo := Todo{
		ID:        h.nextID,
		Text:      req.Text,
		Completed: false,
		CreatedAt: time.Now(),
	}
	h.nextID++
	h.todos = append(h.todos, todo)
	h.mu.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

func (h *Handler) updateTodo(w http.ResponseWriter, r *http.Request, id int) {
	var req struct {
		Text      *string `json:"text"`
		Completed *bool   `json:"completed"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for i := range h.todos {
		if h.todos[i].ID == id {
			if req.Text != nil {
				h.todos[i].Text = *req.Text
			}
			if req.Completed != nil {
				h.todos[i].Completed = *req.Completed
			}
			json.NewEncoder(w).Encode(h.todos[i])
			return
		}
	}

	http.NotFound(w, r)
}

func (h *Handler) deleteTodo(w http.ResponseWriter, r *http.Request, id int) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for i, todo := range h.todos {
		if todo.ID == id {
			h.todos = append(h.todos[:i], h.todos[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.NotFound(w, r)
}
