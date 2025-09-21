package main

import (
	"errors"
	"fmt"

	"github.com/CodeWizard198/logger"
)

func main() {
	// Create main logger with hierarchical naming
	mainLogger := logger.NewLogger("my_app")
	defer mainLogger.Sync()

	// Create child loggers for different modules
	dbLogger := mainLogger.GetChild("database")
	authLogger := mainLogger.GetChild("auth")
	apiLogger := mainLogger.GetChild("api")

	// Basic logging with key-value args
	mainLogger.Info("Application started", "version", "1.0.0", "env", "production")

	// Template-based logging (Python-style formatting)
	dbLogger.Info("Connecting to database %s on port %d", "localhost", 5432)

	// Debug logging with structured args
	authLogger.Debug("User authentication attempt", "user_id", 12345, "ip", "192.168.1.100")

	// Warning with mixed args
	apiLogger.Warn("High memory usage detected: %s", "memory_usage", "85%", "threshold", "80%")

	// Error logging with automatic stack trace
	err := errors.New("connection timeout after 30 seconds")
	dbLogger.Error("Database connection failed", "error", err.Error(), "host", "localhost", "port", 5432, "timeout", "30s")

	// Exception logging with full stack trace
	fmt.Println("\n--- Exception with stack trace ---")
	authLogger.Exception("Authentication service failure", errors.New("JWT token validation failed"), "user_id", 12345, "token_type", "bearer")

	// Hierarchical logger demonstration
	fmt.Println("\n--- Hierarchical logging ---")
	processLogger := mainLogger.GetChild("process").GetChild("worker")
	processLogger.Info("Worker started", "worker_id", "worker-001", "queue", "high-priority")

	// Template formatting examples
	fmt.Println("\n--- Template formatting ---")
	mainLogger.Info("User %s logged in from %s", "alice", "192.168.1.50")
	mainLogger.Info("Processing completed: %d items in %s", 150, "2.5s")

	mainLogger.Info("Application shutdown complete")
}
