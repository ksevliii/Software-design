package orders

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
	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Amount      int64  `json:"amount"`
			Description string `json:"description"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid order JSON", http.StatusBadRequest)
			return
		}
		order, err := CreateOrder(r.Context(), db, r.Header.Get("X-User-ID"), input.Amount, input.Description)
		switch {
		case errors.Is(err, ErrInvalidOrder):
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		case err != nil:
			log.Printf("create order: %v", err)
			http.Error(w, "could not create order", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(order); err != nil {
			log.Printf("write order response: %v", err)
		}
	})
	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, r *http.Request) {
		userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
		if userID == "" {
			http.Error(w, "X-User-ID is required", http.StatusBadRequest)
			return
		}
		orders, err := ListOrders(r.Context(), db, userID)
		if err != nil {
			log.Printf("list orders: %v", err)
			http.Error(w, "could not list orders", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(orders); err != nil {
			log.Printf("write orders response: %v", err)
		}
	})
	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
		if userID == "" {
			http.Error(w, "X-User-ID is required", http.StatusBadRequest)
			return
		}
		order, err := GetOrder(r.Context(), db, userID, r.PathValue("id"))
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			http.Error(w, "order not found", http.StatusNotFound)
			return
		case err != nil:
			log.Printf("get order: %v", err)
			http.Error(w, "could not read order", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(order); err != nil {
			log.Printf("write order response: %v", err)
		}
	})
	return mux
}
