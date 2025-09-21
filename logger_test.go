package logger

import (
	"errors"
	"testing"
)

func TestNewLogger(t *testing.T) {
	logger := NewLogger("test_logger")
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}
	if logger.name != "test_logger" {
		t.Errorf("Expected logger name 'test_logger', got '%s'", logger.name)
	}
	if logger.zapLogger == nil {
		t.Fatal("zapLogger is nil")
	}
}

func TestHierarchicalNaming(t *testing.T) {
	parentLogger := NewLogger("app")
	childLogger := parentLogger.GetChild("module")
	grandchildLogger := childLogger.GetChild("submodule")

	if parentLogger.name != "app" {
		t.Errorf("Expected parent name 'app', got '%s'", parentLogger.name)
	}
	if childLogger.name != "app.module" {
		t.Errorf("Expected child name 'app.module', got '%s'", childLogger.name)
	}
	if grandchildLogger.name != "app.module.submodule" {
		t.Errorf("Expected grandchild name 'app.module.submodule', got '%s'", grandchildLogger.name)
	}
}

func TestMessageFormatting(t *testing.T) {
	logger := NewLogger("test_logger")

	tests := []struct {
		template string
		args     []interface{}
		expected string
	}{
		{"Simple message", nil, "Simple message"},
		{"User %s logged in", []interface{}{"alice"}, "User alice logged in"},
		{"Processed %d items in %s", []interface{}{100, "2.5s"}, "Processed 100 items in 2.5s"},
		{"No formatting", []interface{}{"extra", "args"}, "No formatting"},
	}

	for _, test := range tests {
		result := logger.formatMessage(test.template, test.args)
		if result != test.expected {
			t.Errorf("Expected '%s', got '%s'", test.expected, result)
		}
	}
}

func TestLoggerMethods(t *testing.T) {
	logger := NewLogger("test_logger")
	defer logger.Sync()

	// Test basic logging methods
	logger.Info("Test info message", "key", "value")
	logger.Debug("Test debug message")
	logger.Warn("Test warning message", 123, "test")
	logger.Error("Test error message", "error_code", 500)

	// Test template formatting
	logger.Info("User %s logged in from %s", "testuser", "127.0.0.1")

	// Test exception logging
	err := errors.New("test error")
	logger.Exception("Test exception", err, "context", "test")
}

func TestExceptionLogging(t *testing.T) {
	logger := NewLogger("exception_test")
	defer logger.Sync()

	err := errors.New("test error for stack trace")
	logger.Exception("Exception occurred", err, "user_id", 123)

	// This test mainly verifies that Exception doesn't panic
	// The actual stack trace content is tested through visual inspection
	// of the output when running the example
}

func TestLogLevels(t *testing.T) {
	logger := NewLogger("level_test")
	defer logger.Sync()

	// Test all log levels to ensure they don't panic
	logger.Debug("Debug level message")
	logger.Info("Info level message")
	logger.Warn("Warn level message")
	logger.Error("Error level message")

	// Note: Fatal and Panic are not tested as they would terminate/panic the test
}
