package main

import (
	"log"
	"net/http"
	"pet/internal/handlers"
)

func main() {
	systemHandles := &handlers.SystemHandler{}

	r := http.NewServeMux()
	r.HandleFunc("/health", systemHandles.Health)

	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
