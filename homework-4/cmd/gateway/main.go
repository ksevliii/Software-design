package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	payments, err := newProxy("PAYMENTS_URL")
	if err != nil {
		return err
	}
	orders, err := newProxy("ORDERS_URL")
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle("POST /accounts", payments)
	mux.Handle("POST /accounts/top-up", payments)
	mux.Handle("GET /accounts/balance", payments)
	mux.Handle("POST /orders", orders)
	mux.Handle("GET /orders", orders)
	mux.Handle("GET /orders/{id}", orders)
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8096"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Gateway listens on %s", addr)
	return server.ListenAndServe()
}

func newProxy(envName string) (*httputil.ReverseProxy, error) {
	target, err := url.Parse(os.Getenv(envName))
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", envName, err)
	}
	if (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" {
		return nil, fmt.Errorf("%s must be an absolute HTTP or HTTPS URL", envName)
	}
	return &httputil.ReverseProxy{Rewrite: func(request *httputil.ProxyRequest) {
		request.SetURL(target)
	}}, nil
}
