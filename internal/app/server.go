package app

import (
	"first/3107/internal/api"
	"log"
	"net/http"
	"os"
)

type Server struct {
	logger *log.Logger
	port   string
}

func NewServer(logger *log.Logger) *Server {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	return &Server{
		logger: logger,
		port:   port,
	}
}

func (s *Server) Start() error {

	api.Init()
	webDir := "./web"

	fileServer := http.FileServer(http.Dir(webDir))

	http.Handle("/", fileServer)

	s.logger.Println("The server is running on http://localhost:" + s.port)
	return http.ListenAndServe(":"+s.port, nil)
}
