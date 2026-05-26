// log_validator.h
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

#endif // LOG_VALIDATOR_H