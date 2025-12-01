package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.opentelemetry.io/otel/propagation"
)

const (
	defaultPort         = "8083"
	defaultServiceName  = "test-jussi-otlp"
	defaultOTLPEndpoint = "http://jaeger:4318"
)

func main() {
	// Get configuration from environment variables
	port := getEnv("PORT", defaultPort)
	serviceName := getEnv("OTEL_SERVICE_NAME", defaultServiceName)
	otlpEndpoint := getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", defaultOTLPEndpoint)

	// Initialize OpenTelemetry
	shutdown, err := SetupTelemetry(serviceName, otlpEndpoint)
	if err != nil {
		log.Fatalf("Failed to initialize OpenTelemetry: %v", err)
	}
	defer shutdown()

	log.Printf("Starting test-jussi-otlp service on port %s", port)
	log.Printf("OpenTelemetry configured: service=%s, endpoint=%s", serviceName, otlpEndpoint)

	// Setup HTTP server
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleJSONRPC)
	mux.HandleFunc("/health", handleHealth)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	log.Printf("Server started successfully on port %s", port)

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// handleJSONRPC handles JSON-RPC 2.0 requests
func handleJSONRPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract trace context from HTTP headers
	propagator := propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
	ctx := propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header))

	// Parse JSON-RPC request
	var jsonrpcReq JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&jsonrpcReq); err != nil {
		http.Error(w, fmt.Sprintf("Invalid JSON: %v", err), http.StatusBadRequest)
		return
	}

	// Validate JSON-RPC version
	if jsonrpcReq.JSONRPC != "2.0" {
		http.Error(w, "Invalid JSON-RPC version", http.StatusBadRequest)
		return
	}

	// Handle request (this will create spans)
	response := HandleRequest(ctx, &jsonrpcReq)

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// handleHealth provides a health check endpoint
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

