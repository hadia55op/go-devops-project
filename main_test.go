
package main

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestGameHandler(t *testing.T) {
    tests := []struct {
        name       string
        choice     string
        wantStatus int
    }{
        {"Rock", "rock", http.StatusOK},
        {"Paper", "paper", http.StatusOK},
        {"Scissors", "scissors", http.StatusOK},
        {"Invalid choice", "banana", http.StatusBadRequest},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            req := httptest.NewRequest(
                http.MethodGet,
                "/play?choice="+tt.choice,
                nil,
            )

            rec := httptest.NewRecorder()

            gameHandler(rec, req)

            if rec.Code != tt.wantStatus {
                t.Errorf(
                    "expected status %d, got %d",
                    tt.wantStatus,
                    rec.Code,
                )
            }

            if tt.wantStatus == http.StatusOK {
                var response GameResponse

                err := json.Unmarshal(rec.Body.Bytes(), &response)
                if err != nil {
                    t.Fatalf("invalid JSON response: %v", err)
                }

                if response.Player != tt.choice {
                    t.Errorf("expected player %s, got %s",
                        tt.choice, response.Player)
                }

                if response.Computer != "rock" &&
                    response.Computer != "paper" &&
                    response.Computer != "scissors" {
                    t.Errorf("invalid computer choice: %s",
                        response.Computer)
                }
            }
        })
    }
}
