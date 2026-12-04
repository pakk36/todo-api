package task

import (
	"cmp"
	"errors"
	"slices"
	"sync"
	"time"
)

var ErrNotFound = errors.New("task not found")
var ErrInvalidID = errors.New("invalid id")

type Store struct {
	tasks  map[int]Task
	nextID int
	mu     sync.Mutex
}

type Patch struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Completed   *bool   `json:"completed"`
}

type Task struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	Date        time.Time `json:"date"`
	Id          int       `json:"id"`
}

func NewStore() *Store {
	return &Store{tasks: make(map[int]Task), nextID: 1}
}

func (list *Store) Create(task Task) (Task, error) {
	list.mu.Lock()         // Lock
	defer list.mu.Unlock() // until end
	task.Id = list.nextID
	task.Date = time.Now()     // Add ID to task
	list.tasks[task.Id] = task // Add task to the list
	list.nextID++              // Step for naext ID
	return task, nil
}

func (list *Store) List() ([]Task, error) {
	list.mu.Lock()
	defer list.mu.Unlock()
	result := make([]Task, 0, len(list.tasks))
	for _, task := range list.tasks {
		result = append(result, task)
	}
	slices.SortFunc(result, func(a, b Task) int { return cmp.Compare(a.Id, b.Id) })
	return result, nil
}

func (list *Store) Get(id int) (Task, error) {
	list.mu.Lock()
	defer list.mu.Unlock()
	task, ok := list.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	return task, nil
}

func (list *Store) Update(id int, task Patch) (Task, error) {
	list.mu.Lock()
	defer list.mu.Unlock()
	prev, ok := list.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	if task.Title != nil {
		prev.Title = *task.Title
	}
	if task.Description != nil {
		prev.Description = *task.Description
	}
	if task.Completed != nil {
		prev.Completed = *task.Completed
	}
	list.tasks[id] = prev
	return prev, nil
}

func (list *Store) Delete(id int) error {
	list.mu.Lock()
	defer list.mu.Unlock()
	_, ok := list.tasks[id]
	if !ok {
		return ErrNotFound
	}
	delete(list.tasks, id)
	return nil
}
