# Logger

A high-performance, structured logging library for Go applications built on top of [Zap](https://github.com/uber-go/zap). This library provides a simplified API with powerful features including hierarchical naming, automatic stack tracing, template formatting, and structured field support.

## Features

- **Structured Logging**: JSON output with consistent field structure
- **Hierarchical Naming**: Support for dot-separated logger names (e.g., `my_app.database.connection`)
- **Automatic Stack Traces**: Error-level logs automatically include stack traces in the `exc` field
- **Template Formatting**: Support for both template strings and structured fields
- **Performance**: Built on Zap for high-performance logging
- **Configurable Output**: Customizable datetime formatting with millisecond precision
- **Multiple Log Levels**: Debug, Info, Warn, Error, Fatal, and Panic levels

## Installation

```bash
go get github.com/CodeWizard198/logger
```

## Quick Start

```go
package main

import (
    "errors"
    "github.com/CodeWizard198/logger"
)

func main() {
    // Create a logger
    log := logger.NewLogger("my_app")
    
    // Basic logging
    log.Info("Application started")
    log.Warn("This is a warning")
    log.Error("This is an error") // Automatically includes stack trace
    
    // Structured logging with fields
    log.Info("User logged in", "user_id", 12345, "ip", "192.168.1.100")
    
    // Template formatting
    log.Info("User %s logged in from %s", "alice", "192.168.1.50")
    
    // Exception logging with error details
    err := errors.New("connection timeout")
    log.Exception("Database connection failed", err, "host", "localhost", "port", 5432)
    
    // Hierarchical logging
    dbLogger := log.GetChild("database")
    dbLogger.Info("Connection established")
}
```

## Log Output Format

The logger outputs JSON with the following structure:

```json
{
  "timestamp": 1758429809107,
  "datetime": "2025-09-21 12:43:29,107",
  "name": "my_app",
  "level": "error",
  "pathname": "/path/to/file.go",
  "lineno": 21,
  "message": "Application started",
  "fields": {
    "env": "production",
    "version": "1.0.0"
  },
  "exc": "goroutine 1 [running]:\n..."
}
```

### Field Descriptions

| Field | Type | Description |
|-------|------|-------------|
| `timestamp` | int64 | Unix timestamp in milliseconds |
| `datetime` | string | Human-readable datetime with milliseconds |
| `name` | string | Logger name (supports hierarchical naming) |
| `level` | string | Log level (DEBUG, INFO, WARN, ERROR, FATAL, PANIC) |
| `pathname` | string | Source file path |
| `lineno` | int | Source line number |
| `message` | string | Log message |
| `fields` | object | Additional structured fields (optional) |
| `exc` | string | Stack trace for ERROR level and above (optional) |

## API Reference

### Creating Loggers

```go
// Create a new logger
log := logger.NewLogger("my_app")

// Create child loggers with hierarchical naming
dbLogger := log.GetChild("database")        // Creates "my_app.database"
connLogger := dbLogger.GetChild("connection") // Creates "my_app.database.connection"
```

### Logging Methods

```go
// Basic logging methods
log.Debug("Debug message")
log.Info("Info message")
log.Warn("Warning message")
log.Error("Error message")    // Automatically includes stack trace
log.Fatal("Fatal message")    // Terminates program
log.Panic("Panic message")    // Causes panic

// Exception logging with error object
err := errors.New("something went wrong")
log.Exception("Operation failed", err, "context", "additional info")
```

### Template Formatting

The logger supports format string templates:

```go
// Template formatting
log.Info("User %s logged in from %s", "alice", "192.168.1.50")
log.Error("Failed to connect to %s:%d", "localhost", 5432)

// Mixed template and structured fields
log.Info("User %s logged in", "alice", "session_id", "abc123", "ip", "192.168.1.50")
```

### Structured Fields

Add structured data as key-value pairs:

```go
// Simple fields
log.Info("Operation completed", "duration", "2.5s", "items_processed", 150)

// Complex fields
log.Error("Database error", 
    "error_code", 500,
    "table", "users",
    "query_duration", "30s",
    "affected_rows", 0)
```

### Stack Traces

Stack traces are automatically included for ERROR level and above:

```go
log.Error("Something went wrong") // Includes stack trace in 'exc' field
log.Fatal("Critical error")       // Includes stack trace in 'exc' field

// Manual stack trace inclusion
log.Info("Debug checkpoint", "force_stack", true)
```

## Best Practices

1. **Use Hierarchical Naming**: Organize loggers by component or module
   ```go
   appLogger := logger.NewLogger("my_app")
   dbLogger := appLogger.GetChild("database")
   apiLogger := appLogger.GetChild("api")
   ```

2. **Structured Fields**: Use key-value pairs for searchable data
   ```go
   log.Info("Request processed", 
       "method", "POST",
       "path", "/api/users",
       "status_code", 200,
       "duration_ms", 45)
   ```

3. **Error Context**: Provide context when logging errors
   ```go
   log.Error("Failed to save user",
       "user_id", userID,
       "email", email,
       "error", err.Error())
   ```

4. **Performance**: Use appropriate log levels in production
   ```go
   // Use Debug for development, Info+ for production
   log.Debug("Processing item %d", i) // Won't appear in production
   ```

## Examples

See the [example](example/main.go) directory for a complete working example demonstrating all features.

## Requirements

- Go 1.18 or later
- [Zap logging library](https://github.com/uber-go/zap)

## Acknowledgments

- Built on top of [Uber's Zap](https://github.com/uber-go/zap) logging library
- Inspired by Python's logging module structure
