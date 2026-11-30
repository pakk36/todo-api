package handler

import "github.com/pakk36/todo-api/internal/task"

type TaskStore interface {
	Create(task task.Task) (task.Task, error)
	List() ([]task.Task, error)
	Get(id int) (task.Task, error)
	Update(id int, task task.Patch) (task.Task, error)
	Delete(int) error
}

