package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	
	mux.Handle("/", http.FileServer(http.Dir(".")))

	httpServer := &http.Server{
		Handler: mux,
		Addr:    "0.0.0.0:8080",
	}

	log.Printf("go server listening on: %v\n", httpServer.Addr)
	log.Fatal(httpServer.ListenAndServe())
}
