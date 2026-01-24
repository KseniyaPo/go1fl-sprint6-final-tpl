package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
	"github.com/go-chi/chi/v5"
)

func New(log *log.Logger) *http.Server {
	routes := chi.NewRouter()
	routes.Get("/", handlers.Home)
	routes.Post("/upload", handlers.Upload(log))

	return &http.Server{
		Addr:         ":8080",
		Handler:      routes,
		ErrorLog:     log,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}
}
