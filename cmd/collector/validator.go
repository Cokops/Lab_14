//go:build cgo
// +build cgo

package main

/*
#include <stdlib.h>
#include "log_validator.h"
*/
import "C"
import (
	"fmt"
	"log"
	"unsafe"
)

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

// ValidateLogEntry validates a log entry using the Rust validator library
// Returns true if valid, false if invalid (with error logging)
func ValidateLogEntry(entry LogEntry) bool {
	// Convert Go strings to C strings
	ipC := C.CString(entry.IP)
	uaC := C.CString(entry.UserAgent)
	defer C.free(unsafe.Pointer(ipC))
	defer C.free(unsafe.Pointer(uaC))

	// Call Rust validation function
	result := C.validate_log_entry(ipC, C.int(entry.StatusCode), C.int(entry.ResponseTime), uaC)

	// If invalid, log specific errors
	if result == 0 {
		logInvalidField("ip", entry.IP, "", int(entry.StatusCode))
		logInvalidField("status_code", "", entry.IP, int(entry.StatusCode))
		logInvalidField("response_time", "", entry.IP, int(entry.ResponseTime))
		logInvalidField("user_agent", entry.UserAgent, "", 0)
	}

	return result == 1
}

// logInvalidField logs a validation error for a specific field
func logInvalidField(field, valueString, ip string, valueInt int) {
	// Convert field to C string
	fieldC := C.CString(field)
	valueC := C.CString(valueString)
	defer C.free(unsafe.Pointer(fieldC))
	defer C.free(unsafe.Pointer(valueC))

	// Get validation error message
	errorC := C.get_validation_error(fieldC, valueC, C.int(valueInt))
	if errorC != nil {
		// Convert C string to Go string
		errorGo := C.GoString(errorC)
		// Log the error
		if ip != "" {
			log.Printf("Validation error for IP %s: %s", ip, errorGo)
		} else {
			log.Printf("Validation error: %s", errorGo)
		}
		// Free the error message
		C.free_validation_error(errorC)
	}
}

// exportHeader generates the C header file for the Rust library
// This would be run once to generate log_validator.h
func exportHeader() {
	header := `// log_validator.h
// Auto-generated C header for Rust log validator

#ifndef LOG_VALIDATOR_H
#define LOG_VALIDATOR_H

#ifdef __cplusplus
extern "C" {
#endif

// Validates an IP address (IPv4 format)
// Returns 1 if valid, 0 if invalid
int validate_ip(const char* ip);

// Validates HTTP status code (100-599)
// Returns 1 if valid, 0 if invalid
int validate_status_code(int status_code);

// Validates response time (0 < response_time < 100000ms)
// Returns 1 if valid, 0 if invalid
int validate_response_time(int response_time);

// Validates user agent string (not empty)
// Returns 1 if valid, 0 if invalid
int validate_user_agent(const char* user_agent);

// Validates a complete log entry
// Returns 1 if all fields are valid, 0 if any field is invalid
int validate_log_entry(
    const char* ip,
    int status_code,
    int response_time,
    const char* user_agent
);

// Gets a validation error message for a specific field
// Returns a null-terminated C string containing the error message, or null if valid
// Caller is responsible for freeing the memory with free_validation_error()
char* get_validation_error(
    const char* field,
    const char* value,
    int numeric_value
);

// Frees a validation error message returned by get_validation_error
void free_validation_error(char* error_msg);

#ifdef __cplusplus
}
#endif

#endif // LOG_VALIDATOR_H`

	// In a real implementation, this would write to a file
	fmt.Println(header)
}
