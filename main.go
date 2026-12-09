package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World!"))
	})

	addr := ":8080"
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
