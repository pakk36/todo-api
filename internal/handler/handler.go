package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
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

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/health", h.health)
	return r
}
