fn main() {
    println!("// log_validator.h");
    println!("// Auto-generated C header for Rust log validator\n");
    println!("#ifndef LOG_VALIDATOR_H");
    println!("#define LOG_VALIDATOR_H\n");
    
    println!("#ifdef __cplusplus");
    println!("extern \"C\" {\n");
    println!("#endif\n");
    
    println!("// Validates an IP address (IPv4 format)");
    println!("// Returns 1 if valid, 0 if invalid");
    println!("int validate_ip(const char* ip);\n");
    
    println!("// Validates HTTP status code (100-599)");
    println!("// Returns 1 if valid, 0 if invalid");
    println!("int validate_status_code(int status_code);\n");
    
    println!("// Validates response time (0 < response_time < 100000ms)");
    println!("// Returns 1 if valid, 0 if invalid");
    println!("int validate_response_time(int response_time);\n");
    
    println!("// Validates user agent string (not empty)");
    println!("// Returns 1 if valid, 0 if invalid");
    println!("int validate_user_agent(const char* user_agent);\n");
    
    println!("// Validates a complete log entry");
    println!("// Returns 1 if all fields are valid, 0 if any field is invalid");
    println!("int validate_log_entry(\n    const char* ip,\n    int status_code,\n    int response_time,\n    const char* user_agent\n);\n");
    
    println!("// Gets a validation error message for a specific field");
    println!("// Returns a null-terminated C string containing the error message, or null if valid");
    println!("// Caller is responsible for freeing the memory with free_validation_error()\n");
    println!("char* get_validation_error(\n    const char* field,\n    const char* value,\n    int numeric_value\n);\n");
    
    println!("// Frees a validation error message returned by get_validation_error");
    println!("void free_validation_error(char* error_msg);\n");
    
    println!("#ifdef __cplusplus");
    println!("}\n");
    println!("#endif\n");
    
    println!("#endif // LOG_VALIDATOR_H");
}