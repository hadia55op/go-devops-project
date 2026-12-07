package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    response := map[string]string{
        "message":     "Hello from Go and Docker!",
        "application": "DevOps Learning Project",
        "status":      "running",
    }

    json.NewEncoder(w).Encode(response)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)

    fmt.Fprintln(w, `{"status":"healthy"}`)
}

func main() {
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/health", healthHandler)

    port := os.Getenv("PORT")
    if port == "" {
        port = "8081"
    }

    log.Println("Go application starting on port", port)

    log.Fatal(http.ListenAndServe(":"+port, nil))
}
