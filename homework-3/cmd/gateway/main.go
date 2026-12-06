package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"vyshbuild/internal/gateway"
)

func main() {
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = ":8082"
	}
	directory := os.Getenv("DATA_DIR")
	if directory == "" {
		directory = "data/gateway"
	}
	storeURL := os.Getenv("STORE_URL")
	if storeURL == "" {
		storeURL = "http://localhost:8080"
	}
	analysisURL := os.Getenv("ANALYZE_URL")
	if analysisURL == "" {
		analysisURL = "http://localhost:8081"
	}
	submissions, err := gateway.NewSubmissionStorage(directory)
	if err != nil {
		log.Fatalf("create submission storage: %v", err)
	}
	storeClient, err := gateway.NewStoreClient(storeURL)
	if err != nil {
		log.Fatalf("create store client: %v", err)
	}
	analysisClient, err := gateway.NewAnalysisClient(analysisURL)
	if err != nil {
		log.Fatalf("create analysis client: %v", err)
	}
	service, err := gateway.NewService(submissions, storeClient, analysisClient)
	if err != nil {
		log.Fatalf("create gateway service: %v", err)
	}
	server := &http.Server{
		Addr:              address,
		Handler:           gateway.NewHandler(service),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Gateway listen %s; Store: %s; Analyze: %s", address, storeURL, analysisURL)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
