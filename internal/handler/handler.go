package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/pakk36/todo-api/internal/httpx"
	"github.com/pakk36/todo-api/internal/task"
)

const maxTitleLen = 100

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

func ParseID(r *http.Request) (int, error) {
	id, convErr := strconv.Atoi(chi.URLParam(r, "id"))
	if convErr != nil || id < 1 {
		return 0, task.ErrInvalidID
	}
	return id, nil
}

func writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, task.ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "task not found")
		log.Printf("Task not found : %v", err)
		return
	}
	httpx.WriteError(w, http.StatusInternalServerError, "internal error")
	log.Printf("Internal server error : %v", err)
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
	// Test cases
	if strings.TrimSpace(in.Title) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "title is required")
		log.Print("Format Error : Empty String")
		return
	}
	if utf8.RuneCountInString(in.Title) > maxTitleLen {
		httpx.WriteError(w, http.StatusBadRequest, "title must be smaller")
		log.Print("Format Error : Too long Title")
		return
	}

	created, createErr := h.store.Create(task.Task{Title: in.Title, Description: in.Description})
	if createErr != nil {
		writeStoreError(w, createErr)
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

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, convErr := ParseID(r)
	if convErr != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid id")
		log.Printf("Invalid id : %v", convErr)
		return
	}

	result, getErr := h.store.Get(id)
	if getErr != nil {
		writeStoreError(w, getErr)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, convErr := ParseID(r)
	if convErr != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid id")
		log.Printf("Invalid ID : %v", convErr)
		return
	}
	delErr := h.store.Delete(id)
	if delErr != nil {
		writeStoreError(w, delErr)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) patch(w http.ResponseWriter, r *http.Request) {
	id, convErr := ParseID(r)
	if convErr != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid id")
		log.Printf("Invalid ID : %v", convErr)
		return
	}
	patch := task.Patch{}
	decErr := json.NewDecoder(r.Body).Decode(&patch)
	if decErr != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad request")
		return
	}
	if patch.Title != nil {
		if strings.TrimSpace(*patch.Title) == "" {
			httpx.WriteError(w, http.StatusBadRequest, "title must not be empty")
			return
		}

		if utf8.RuneCountInString(*patch.Title) > maxTitleLen {
			httpx.WriteError(w, http.StatusBadRequest, "title must be smaller")
			log.Print("Format Error : Too long Title")
			return
		}
	}

	updated, patchErr := h.store.Update(id, patch)
	if patchErr != nil {
		writeStoreError(w, patchErr)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", h.health)
	r.Post("/tasks", h.create)
	r.Get("/tasks", h.list)
	r.Get("/tasks/{id}", h.get)
	r.Delete("/tasks/{id}", h.delete)
	r.Patch("/tasks/{id}", h.patch)

	return r
}
