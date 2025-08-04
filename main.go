package main

import (
    "encoding/json"
    "log"
    "net/http"
    "github.com/rs/cors"
)

type Message struct {
    Text string `json:"text"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    msg := Message{Text: "Hello from Go server!"}
    json.NewEncoder(w).Encode(msg)
}

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/api/hello", helloHandler)

    // Enable CORS for all origins (for React frontend to access)
    handler := cors.Default().Handler(mux)

    log.Println("Server listening on http://localhost:8080")
    if err := http.ListenAndServe(":8080", handler); err != nil {
        log.Fatal(err)
    }
}
