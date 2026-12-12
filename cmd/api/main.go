package main

import (
	"fmt"
	"log"
	"net/http"
)

// healthHandler tells callers the server is alive.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"status":"ok"}`)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)

	fmt.Println("GoBank API listening on :8080")
	err := http.ListenAndServe(":8080", mux)
	log.Fatal(err)
}
