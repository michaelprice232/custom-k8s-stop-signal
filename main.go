// Simple app to gracefully shut down an HTTP server on various OS signals.

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Create a simple HTTP server
	server := &http.Server{
		Addr: ":8080",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = fmt.Fprintf(w, "Hello! Server is running. PID: %d\n", os.Getpid())
		}),
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port 8080, PID: %d", os.Getpid())
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Create channel to listen for interrupt signals
	sigChan := make(chan os.Signal, 1)

	// Register the channel to receive specific signals
	// Using SIGUSR1 as our custom shutdown signal instead of SIGTERM
	signal.Notify(sigChan, syscall.SIGUSR1, syscall.SIGTERM, syscall.SIGINT)

	// Block until we receive a signal
	sig := <-sigChan
	log.Printf("Received signal: %v", sig)

	// Handle different signals
	switch sig {
	case syscall.SIGUSR1:
		log.Println("Received SIGUSR1 - initiating graceful shutdown")
	case syscall.SIGTERM:
		log.Println("Received SIGTERM - initiating graceful shutdown")
	case syscall.SIGINT:
		log.Println("Received SIGINT (Ctrl+C) - initiating graceful shutdown")
	}

	// Create a context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Println("Shutting down server gracefully...")

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Shutdown timed out after 30 seconds")
		} else {
			log.Printf("Shutdown error: %v", err)
		}
		log.Printf("Server forced to shutdown: %v", err)
		os.Exit(1)
	}

	log.Println("Server shutdown completed successfully")
	log.Println("Application exited")
}
