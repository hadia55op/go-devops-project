
package main

import (
    "encoding/json"
    "log"
    "math/rand"
    "net/http"
    "strings"
)

type GameResponse struct {
    Player   string `json:"player"`
    Computer string `json:"computer"`
    Result   string `json:"result"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "status": "healthy",
    })
}

func gameHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    if r.Method != http.MethodGet {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    player := strings.ToLower(r.URL.Query().Get("choice"))

    if player != "rock" && player != "paper" && player != "scissors" {
        http.Error(w, "Choose rock, paper, or scissors", http.StatusBadRequest)
        return
    }

    choices := []string{"rock", "paper", "scissors"}
    computer := choices[rand.Intn(3)]

    result := "Draw!"

    if player != computer {
        if (player == "rock" && computer == "scissors") ||
            (player == "paper" && computer == "rock") ||
            (player == "scissors" && computer == "paper") {
            result = "You win!"
        } else {
            result = "Computer wins!"
        }
    }

    response := GameResponse{
        Player: player,
        Computer: computer,
        Result: result,
    }

    json.NewEncoder(w).Encode(response)
}

func main() {
    http.HandleFunc("/health", healthHandler)
    http.HandleFunc("/play", gameHandler)

    log.Println("Server starting on port 8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}

