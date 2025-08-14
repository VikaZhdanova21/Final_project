package app

import (
	"first/3107/internal/handlers"
	"first/3107/internal/storage"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	Router *chi.Mux
}

func NewServer(taskStorage *storage.SQLiteStorage) *Server {
	server := &Server{
		Router: chi.NewRouter(),
	}
	server.ConfigureRouter(taskStorage)
	return server
}

func (server *Server) ConfigureRouter(taskStorage *storage.SQLiteStorage) {
	server.Router.Use(middleware.Logger)
	fmt.Println("conf")

	taskHandler := handlers.NewTaskHandler(taskStorage)

	// API routes
	server.Router.Route("/api", func(r chi.Router) {
		r.Route("/tasks", func(r chi.Router) {
			r.Get("/", taskHandler.GetTasks)
		})

		r.Route("/task", func(r chi.Router) {
			r.Post("/", taskHandler.AddTask)
			r.Get("/", taskHandler.GetTask)
			r.Put("/", taskHandler.UpdateTask)
			r.Delete("/", taskHandler.DeleteTask)
			r.Post("/done", taskHandler.DoneTask)
		})

		r.Get("/nextdate", taskHandler.NextDate)
	})

	// Static files
	//fileServer := http.FileServer(http.Dir("./web"))
	fileServer := http.FileServer(http.Dir("web"))
	server.Router.Handle("/*", fileServer)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.Router.ServeHTTP(w, r)
}
