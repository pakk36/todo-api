package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	Hi string
}

func (s *Server) Hello(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
 
func (s *Server) routes() *chi.Mux {
	cas := chi.NewRouter()
	cas.HandleFunc("GET /health", s.Hello)
	return cas
}

func main() {
	server := Server{Hi: "Hello"}
	log.Fatal(http.ListenAndServe(":8080", server.routes()))
}
