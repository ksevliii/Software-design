package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"vyshbuild/internal/store"
)

func main() {
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = ":8080"
	}
	directory := os.Getenv("DATA_DIR")
	if directory == "" {
		directory = "data/store"
	}
	storage, err := store.NewStorage(directory)
	if err != nil {
		log.Fatalf("create storage: %v", err)
	}
	server := &http.Server{
		Addr:              address,
		Handler:           store.NewHandler(storage),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Store listen %s", address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
