package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	port := "8080" //default port

	// If user sets a port via environment variable (optional)
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	// Define handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Log request
		log.Printf("%s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		// Respond
		fmt.Fprintf(w, "Hello from miniHTTP! You requested %s\n", r.URL.Path)
	})

	srv := &http.Server{
		Addr:              ":" + port,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Run server in a goroutine
	go func() {
		log.Printf("miniHTTP running on http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Graceful shutdown on Ctrl+C
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	<-stop //Wait for SIGINT
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Graceful shutdown failed: %v", err)
	}
	log.Println("Server stopped cleanly.")
}
