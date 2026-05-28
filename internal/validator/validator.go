package validator

import "fmt"

// LogEntry represents a parsed log line
type LogEntry struct {
	IP           string
	Timestamp    string
	Method       string
	URL          string
	StatusCode   int
	ResponseTime int
	UserAgent    string
}

// ValidateLogEntry validates a parsed log entry
func ValidateLogEntry(entry LogEntry) error {
	// Проверка IP
	if entry.IP == "" || entry.IP == "-" {
		return ValidationError{Field: "IP", Value: entry.IP, Reason: "invalid or missing IP"}
	}

	// Проверка timestamp
	if entry.Timestamp == "" || entry.Timestamp == "-" {
		return ValidationError{Field: "Timestamp", Value: entry.Timestamp, Reason: "missing timestamp"}
	}

	// Проверка method
	if entry.Method == "" {
		return ValidationError{Field: "Method", Value: entry.Method, Reason: "missing HTTP method"}
	}

	// Проверка URL
	if entry.URL == "" || entry.URL == "-" {
		return ValidationError{Field: "URL", Value: entry.URL, Reason: "missing URL"}
	}

	// Проверка status code
	if entry.StatusCode < 100 || entry.StatusCode > 599 {
		return ValidationError{Field: "StatusCode", Value: fmt.Sprintf("%d", entry.StatusCode), Reason: "invalid HTTP status code"}
	}

	// Response time может быть 0, но не отрицательным
	if entry.ResponseTime < 0 {
		return ValidationError{Field: "ResponseTime", Value: fmt.Sprintf("%d", entry.ResponseTime), Reason: "negative response time"}
	}

	return nil
}

// ValidationError represents a validation error
type ValidationError struct {
	Field  string
	Value  string
	Reason string
}

// Error returns the error message
func (e ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: '%s' (%s)", e.Field, e.Value, e.Reason)
}
