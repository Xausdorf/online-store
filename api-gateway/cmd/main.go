package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

func main() {
	orderServiceURL := os.Getenv("ORDER_SERVICE_URL")
	if orderServiceURL == "" {
		orderServiceURL = "http://localhost:8081"
	}
	paymentServiceURL := os.Getenv("PAYMENT_SERVICE_URL")
	if paymentServiceURL == "" {
		paymentServiceURL = "http://localhost:8082"
	}
	port := "8080"

	orderTarget, _ := url.Parse(orderServiceURL)
	paymentTarget, _ := url.Parse(paymentServiceURL)

	orderProxy := httputil.NewSingleHostReverseProxy(orderTarget)
	paymentProxy := httputil.NewSingleHostReverseProxy(paymentTarget)

	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Proxying to Order Service: %s %s", r.Method, r.URL.Path)
		orderProxy.ServeHTTP(w, r)
	})

	http.HandleFunc("/account", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Proxying to Payment Service: %s %s", r.Method, r.URL.Path)
		paymentProxy.ServeHTTP(w, r)
	})
	http.HandleFunc("/balance", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Proxying to Payment Service: %s %s", r.Method, r.URL.Path)
		paymentProxy.ServeHTTP(w, r)
	})
	http.HandleFunc("/deposit", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Proxying to Payment Service: %s %s", r.Method, r.URL.Path)
		paymentProxy.ServeHTTP(w, r)
	})

	log.Printf("Starting API Gateway on port %s", port)
	if err := http.ListenAndServe(":"+port, corsMiddleware(http.DefaultServeMux)); err != nil {
		log.Fatal(err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
