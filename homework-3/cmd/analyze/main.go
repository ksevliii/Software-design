package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"vyshbuild/internal/analyze"
)

func main() {
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = ":8081"
	}
	directory := os.Getenv("DATA_DIR")
	if directory == "" {
		directory = "data/analyze"
	}
	storeURL := os.Getenv("STORE_URL")
	if storeURL == "" {
		storeURL = "http://localhost:8091"
	}
	storeClient, err := analyze.NewStoreClient(storeURL)
	if err != nil {
		log.Fatalf("create store client: %v", err)
	}
	reports, err := analyze.NewReportStorage(directory)
	if err != nil {
		log.Fatalf("create report storage: %v", err)
	}
	service, err := analyze.NewService(storeClient, reports)
	if err != nil {
		log.Fatalf("create analysis service: %v", err)
	}
	server := &http.Server{
		Addr:              address,
		Handler:           analyze.NewHandler(service),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Analyze listen %s; Store: %s", address, storeURL)
	if err := server.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
