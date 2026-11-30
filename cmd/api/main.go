package main

import (
	"log"
	"net/http"

	"github.com/pakk36/todo-api/internal/handler"
	"github.com/pakk36/todo-api/internal/task"
)

func main() {
	store := task.NewStore()
	h := handler.NewHandler(store)
	log.Fatal(http.ListenAndServe(":8080", h.Routes()))
}
