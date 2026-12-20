package payments

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewHandler(db *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", func(w http.ResponseWriter, r *http.Request) {
		userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
		if userID == "" {
			http.Error(w, "X-User-ID is required", http.StatusBadRequest)
			return
		}
		result, err := db.Exec(r.Context(), `
			INSERT INTO accounts (user_id)
			VALUES ($1)
			ON CONFLICT (user_id) DO NOTHING
		`, userID)
		if err != nil {
			log.Printf("create account: %v", err)
			http.Error(w, "could not create account", http.StatusInternalServerError)
			return
		}
		if result.RowsAffected() == 0 {
			http.Error(w, "account already exists", http.StatusConflict)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(map[string]any{"user_id": userID, "balance": 0}); err != nil {
			log.Printf("write account response: %v", err)
		}
	})
	mux.HandleFunc("GET /accounts/balance", func(w http.ResponseWriter, r *http.Request) {
		userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
		if userID == "" {
			http.Error(w, "X-User-ID is required", http.StatusBadRequest)
			return
		}
		var balance int64
		err := db.QueryRow(r.Context(), "SELECT balance FROM accounts WHERE user_id = $1", userID).Scan(&balance)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			http.Error(w, "account not found", http.StatusNotFound)
			return
		case err != nil:
			log.Printf("read account balance: %v", err)
			http.Error(w, "could not read account balance", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"user_id": userID, "balance": balance}); err != nil {
			log.Printf("write balance response: %v", err)
		}
	})
	mux.HandleFunc("POST /accounts/top-up", func(w http.ResponseWriter, r *http.Request) {
		userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
		if userID == "" {
			http.Error(w, "X-User-ID is required", http.StatusBadRequest)
			return
		}
		var input struct {
			Amount int64 `json:"amount"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&input); err != nil || input.Amount <= 0 {
			http.Error(w, "amount must be a positive integer in kopecks", http.StatusBadRequest)
			return
		}
		var balance int64
		err := db.QueryRow(r.Context(), `
		UPDATE accounts
		SET balance = balance + $2
		WHERE user_id = $1
		RETURNING balance
	`, userID, input.Amount).Scan(&balance)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			http.Error(w, "account not found", http.StatusNotFound)
			return
		case err != nil:
			log.Printf("top up account: %v", err)
			http.Error(w, "could not top up account", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"user_id": userID, "balance": balance}); err != nil {
			log.Printf("write top-up response: %v", err)
		}
	})
	return mux
}
