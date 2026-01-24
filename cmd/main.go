package main

import (
	"log"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	if err := server.New(log.Default()).ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
