package server

import (
	"log"
	"net/http"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
	"github.com/go-chi/chi/v5"
)

func New(log *log.Logger) *http.Server {
	routes := chi.NewRouter()
	routes.Get("/", handlers.Home)
	routes.Post("/upload", handlers.Upload(log))

	return &http.Server{
		Addr:     ":8080",
		Handler:  routes,
		ErrorLog: log,
		// ReadTimeout:  5,
		// WriteTimeout: 10,
		// IdleTimeout:  15,
	}
}
