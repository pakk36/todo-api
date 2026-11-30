package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/pakk36/todo-api/internal/httpx"
	"github.com/pakk36/todo-api/internal/task"
)

type TaskStore interface {
	Create(t task.Task) (task.Task, error)
	List() ([]task.Task, error)
	Get(id int) (task.Task, error)
	Update(id int, t task.Patch) (task.Task, error)
	Delete(int) error
}

type Handler struct {
	store TaskStore
}

func NewHandler(store TaskStore) *Handler {
	return &Handler{store: store}
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	type item struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	var in item
	if decodeErr := json.NewDecoder(r.Body).Decode(&in); decodeErr != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json")
		log.Printf("Decode Error : %v", decodeErr)
		return
	}

	if strings.TrimSpace(in.Title) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "title is required")
		log.Print("Format Error : Empty String")
		return
	}

	created, createErr := h.store.Create(task.Task{Title: in.Title, Description: in.Description})
	if createErr != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		log.Printf("Internal server error : %v", createErr)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	result, listErr := h.store.List()
	if listErr != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		log.Printf("Internal error : %v", listErr)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()

	r.Get("/health", h.health)
	r.Post("/tasks", h.create)
	r.Get("/tasks", h.list)

	return r
}
