package logger

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	zapLogger *zap.Logger
	name      string
}

// NewLogger creates a new logger with hierarchical naming support (e.g., "my_app.module")
func NewLogger(name string) *Logger {
	config := zap.NewProductionConfig()
	config.EncoderConfig = zap.NewProductionEncoderConfig()
	config.EncoderConfig.TimeKey = "datetime"
	config.EncoderConfig.MessageKey = "message"
	config.EncoderConfig.StacktraceKey = "exc"
	config.EncoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		// Format with milliseconds: "2023-10-27 14:30:15,123"
		ms := t.Nanosecond() / 1000000
		formatted := fmt.Sprintf("%s,%03d", t.Format("2006-01-02 15:04:05"), ms)
		enc.AppendString(formatted)
	}

	config.EncoderConfig.CallerKey = ""

	zapLogger, _ := config.Build()
	return &Logger{
		zapLogger: zapLogger,
		name:      name,
	}
}

// GetChild creates a child logger with dot-separated hierarchical naming
func (l *Logger) GetChild(childName string) *Logger {
	return NewLogger(l.name + "." + childName)
}

func (l *Logger) getCallerInfo() (string, int) {
	_, file, line, ok := runtime.Caller(3) // Skip 3 levels: getCallerInfo -> log -> public method
	if !ok {
		return "unknown", 0
	}
	return file, line
}

// formatMessage handles message formatting with template support
func (l *Logger) formatMessage(template string, args []interface{}) string {
	if len(args) == 0 {
		return template
	}

	// Check if template contains format verbs
	if strings.Contains(template, "%") {
		return fmt.Sprintf(template, args...)
	}

	return template
}

// parseFields converts variadic args to fields map and format args
func (l *Logger) parseFields(template string, args []interface{}) (map[string]interface{}, []interface{}) {
	fields := make(map[string]interface{})
	formatArgs := make([]interface{}, 0)
	
	// If template contains format verbs, prioritize format args
	if strings.Contains(template, "%") {
		// Count format verbs to determine how many args are for formatting
		formatCount := strings.Count(template, "%s") + strings.Count(template, "%d") + 
		             strings.Count(template, "%v") + strings.Count(template, "%f") +
		             strings.Count(template, "%t") + strings.Count(template, "%x") +
		             strings.Count(template, "%o") + strings.Count(template, "%e") +
		             strings.Count(template, "%g")
		
		// Take format args first
		if formatCount > 0 && len(args) >= formatCount {
			formatArgs = args[:formatCount]
			args = args[formatCount:]
		}
	}
	
	// Process remaining args as key-value pairs
	i := 0
	for i < len(args) {
		// If current arg is a string and next arg exists, treat as key-value pair
		if i+1 < len(args) {
			if key, ok := args[i].(string); ok {
				fields[key] = args[i+1]
				i += 2
				continue
			}
		}
		// If no template formatting and single arg, treat as format arg
		if !strings.Contains(template, "%") {
			formatArgs = append(formatArgs, args[i])
		}
		i++
	}
	
	return fields, formatArgs
}

func (l *Logger) log(level zapcore.Level, template string, args []interface{}) {
	pathname, lineno := l.getCallerInfo()
	now := time.Now()

	// Parse fields and format args from input args
	structuredFields, formatArgs := l.parseFields(template, args)

	// Format message with format args if it's a template
	finalMessage := l.formatMessage(template, formatArgs)

	zapFields := []zap.Field{
		zap.Int64("timestamp", now.UnixMilli()),
		zap.String("name", l.name),
		zap.String("pathname", pathname),
		zap.Int("lineno", lineno),
	}

	// Add structured fields
	if len(structuredFields) > 0 {
		zapFields = append(zapFields, zap.Any("args", structuredFields))
	}


	switch level {
	case zapcore.DebugLevel:
		l.zapLogger.Debug(finalMessage, zapFields...)
	case zapcore.InfoLevel:
		l.zapLogger.Info(finalMessage, zapFields...)
	case zapcore.WarnLevel:
		l.zapLogger.Warn(finalMessage, zapFields...)
	case zapcore.ErrorLevel:
		l.zapLogger.Error(finalMessage, zapFields...)
	case zapcore.FatalLevel:
		l.zapLogger.Fatal(finalMessage, zapFields...)
	case zapcore.PanicLevel:
		l.zapLogger.Panic(finalMessage, zapFields...)
	}
}

// Debug logs a debug message
func (l *Logger) Debug(template string, args ...interface{}) {
	l.log(zapcore.DebugLevel, template, args)
}

// Info logs an info message
func (l *Logger) Info(template string, args ...interface{}) {
	l.log(zapcore.InfoLevel, template, args)
}

// Warn logs a warning message
func (l *Logger) Warn(template string, args ...interface{}) {
	l.log(zapcore.WarnLevel, template, args)
}

// Error logs an error message with automatic stack trace
func (l *Logger) Error(template string, args ...interface{}) {
	l.log(zapcore.ErrorLevel, template, args)
}

// Exception logs an error with full stack trace (alias for Error for compatibility)
func (l *Logger) Exception(template string, err error, args ...interface{}) {
	// Add error to fields if provided
	if err != nil {
		args = append(args, "error", err.Error())
	}
	l.log(zapcore.ErrorLevel, template, args)
}

// Fatal logs a fatal message and terminates the program
func (l *Logger) Fatal(template string, args ...interface{}) {
	l.log(zapcore.FatalLevel, template, args)
}

// Panic logs a panic message and panics
func (l *Logger) Panic(template string, args ...interface{}) {
	l.log(zapcore.PanicLevel, template, args)
}

// Sync flushes any buffered log entries
func (l *Logger) Sync() {
	l.zapLogger.Sync()
}
