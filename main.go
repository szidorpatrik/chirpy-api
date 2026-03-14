package main

import (
	"log"
	"net/http"
)

func main() {
	serveMux := http.NewServeMux()
	
	serveMux.Handle("/", http.FileServer(http.Dir(".")))
	
	httpServer := &http.Server{
		Handler: serveMux,
		Addr:    "0.0.0.0:8080",
	}

	log.Printf("go server listening on: %v\n", httpServer.Addr)
	log.Fatal(httpServer.ListenAndServe())
}
