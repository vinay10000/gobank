package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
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
	port := ":" + getEnv("PORT", "8080")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	log.Println("Port is : ", port)
	err := http.ListenAndServe(port, mux)
	log.Fatal(err)
}

func writeJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value

}
