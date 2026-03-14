package main

import (
	"fmt"
	"net/http"
)

func main() {
	serveMux := http.NewServeMux()
	
	serveMux.Handle("/", http.FileServer(http.Dir(".")))
	
	httpServer := http.Server{
		Handler: serveMux,
		Addr:    "0.0.0.0:8080",
	}

	fmt.Printf("go server listening on: %v\n", httpServer.Addr)
	err := httpServer.ListenAndServe()
	if err != nil {
		fmt.Printf("error starting server: %v\n", err)
	}
}
