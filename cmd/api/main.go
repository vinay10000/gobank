package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type healthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

// healthHandler tells callers the server is alive.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	hr := healthResponse{Status: "ok", Service: "gobank"}
	if err := writeJSON(w, http.StatusOK, hr); err != nil {
		log.Println(err)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	err := http.ListenAndServe(":8080", mux)
	log.Fatal(err)
}

func writeJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}
