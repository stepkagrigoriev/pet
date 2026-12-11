package main

import (
	"log"
	"net/http"
	"pet/internal/cards"
	"pet/internal/handlers"
)

func main() {
	cardRepository := cards.NewCardsMemoryRepository()

	systemHandlers := &handlers.SystemHandler{}
	cardHandlers := handlers.NewCardHandler(cardRepository)
	r := http.NewServeMux()

	r.HandleFunc("/health", systemHandlers.Health)
	r.HandleFunc("GET /cards", cardHandlers.GetAll)
	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
