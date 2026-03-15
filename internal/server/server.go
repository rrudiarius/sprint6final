package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	LoggerServer *log.Logger
	HttpServer   *http.Server
}

func (s *Server) StartServer() error {
	s.LoggerServer.Println("Сервер запущен на порту", s.HttpServer.Addr)
	return s.HttpServer.ListenAndServe()
}

func Router(logger *log.Logger) *Server {

	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.ReturnHtml)
	mux.HandleFunc("/upload", handlers.UploadHandler)

	httpServer := http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{LoggerServer: logger, HttpServer: &httpServer}
}
