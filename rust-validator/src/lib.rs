#![allow(unused_unsafe)]

use std::ffi::{CStr, CString};
use std::os::raw::c_char;

/// Validates an IP address (IPv4 format)
/// 
/// # Arguments
/// 
/// * `ip` - A null-terminated C string containing the IP address
/// 
/// # Returns
/// 
/// 1 if valid, 0 if invalid
#[no_mangle]
pub extern "C" fn validate_ip(ip: *const c_char) -> i32 {
    if ip.is_null() {
        return 0;
    }
    
    let c_str = unsafe { CStr::from_ptr(ip) };
    match c_str.to_str() {
        Ok(s) => {
            // Simple IPv4 validation (x.x.x.x)
            let parts: Vec<&str> = s.split('.').collect();
            if parts.len() != 4 {
                return 0;
            }
            
            for part in parts {
                match part.parse::<u8>() {
                    Ok(_) => continue,
                    Err(_) => return 0,
                }
            }
            
            1 // valid
        }
        Err(_) => 0, // invalid UTF-8
    }
}

/// Validates HTTP status code (100-599)
/// 
/// # Arguments
/// 
/// * `status_code` - The status code to validate
/// 
/// # Returns
/// 
/// 1 if valid, 0 if invalid
#[no_mangle]
pub extern "C" fn validate_status_code(status_code: i32) -> i32 {
    if status_code >= 100 && status_code <= 599 {
        1 // valid
    } else {
        0 // invalid
    }
}

/// Validates response time (0 < response_time < 100000ms)
/// 
/// # Arguments
/// 
/// * `response_time` - The response time in milliseconds
/// 
/// # Returns
/// 
/// 1 if valid, 0 if invalid
#[no_mangle]
pub extern "C" fn validate_response_time(response_time: i32) -> i32 {
    if response_time > 0 && response_time < 100000 {
        1 // valid
    } else {
        0 // invalid
    }
}

/// Validates user agent string (not empty)
/// 
/// # Arguments
/// 
/// * `user_agent` - A null-terminated C string containing the user agent
/// 
/// # Returns
/// 
/// 1 if valid, 0 if invalid
#[no_mangle]
pub extern "C" fn validate_user_agent(user_agent: *const c_char) -> i32 {
    if user_agent.is_null() {
        return 0;
    }
    
    let c_str = unsafe { CStr::from_ptr(user_agent) };
    match c_str.to_str() {
        Ok(s) => {
            if s.trim().is_empty() {
                0 // empty
            } else {
                1 // not empty
            }
        }
        Err(_) => 0, // invalid UTF-8
    }
}

/// Validates a complete log entry
/// 
/// # Arguments
/// 
/// * `ip` - A null-terminated C string containing the IP address
/// * `status_code` - The HTTP status code
/// * `response_time` - The response time in milliseconds
/// * `user_agent` - A null-terminated C string containing the user agent
/// 
/// # Returns
/// 
/// 1 if all fields are valid, 0 if any field is invalid
#[no_mangle]
pub extern "C" fn validate_log_entry(
    ip: *const c_char,
    status_code: i32,
    response_time: i32,
    user_agent: *const c_char,
) -> i32 {
    let ip_valid = validate_ip(ip);
    let status_valid = validate_status_code(status_code);
    let response_valid = validate_response_time(response_time);
    let user_agent_valid = validate_user_agent(user_agent);
    
    if ip_valid == 1 && status_valid == 1 && response_valid == 1 && user_agent_valid == 1 {
        1 // all valid
    } else {
        0 // at least one invalid
    }
}

/// Gets a validation error message for a specific field
/// 
/// # Arguments
/// 
/// * `field` - A null-terminated C string containing the field name ("ip", "status_code", "response_time", "user_agent")
/// * `value` - A null-terminated C string containing the value (for string fields)
/// * `numeric_value` - The numeric value (for numeric fields)
/// 
/// # Returns
/// 
/// A null-terminated C string containing the error message, or null if valid
#[no_mangle]
pub extern "C" fn get_validation_error(
    field: *const c_char,
    value: *const c_char,
    numeric_value: i32,
) -> *mut c_char {
    if field.is_null() {
        return std::ptr::null_mut();
    }
    
    let field_cstr = unsafe { CStr::from_ptr(field) };
    let field_str = match field_cstr.to_str() {
        Ok(s) => s,
        Err(_) => return std::ptr::null_mut(),
    };
    
    let error_msg = match field_str {
        "ip" => {
            if value.is_null() {
                "IP address is null".to_string()
            } else {
                let value_cstr = unsafe { CStr::from_ptr(value) };
                let value_str = match value_cstr.to_str() {
                    Ok(s) => s,
                    Err(_) => return std::ptr::null_mut(),
                };
                
                // Validate IP format
                let parts: Vec<&str> = value_str.split('.').collect();
                if parts.len() != 4 {
                    format!("Invalid IP format: '{}' (expected x.x.x.x)", value_str)
                } else {
                    for part in &parts {
                        if let Err(_) = part.parse::<u8>() {
                            return std::ptr::null_mut(); // Valid format but invalid number
                        }
                    }
                    return std::ptr::null_mut(); // Valid
                }
            }
        },
        "status_code" => {
            if numeric_value < 100 || numeric_value > 599 {
                format!("Status code {} out of range (100-599)", numeric_value)
            } else {
                return std::ptr::null_mut(); // Valid
            }
        },
        "response_time" => {
            if numeric_value <= 0 {
                format!("Response time {}ms must be positive", numeric_value)
            } else if numeric_value >= 100000 {
                format!("Response time {}ms too large (max 100s)", numeric_value)
            } else {
                return std::ptr::null_mut(); // Valid
            }
        },
        "user_agent" => {
            if value.is_null() {
                "User agent is null".to_string()
            } else {
                let value_cstr = unsafe { CStr::from_ptr(value) };
                let value_str = match value_cstr.to_str() {
                    Ok(s) => s,
                    Err(_) => return std::ptr::null_mut(),
                };
                
                if value_str.trim().is_empty() {
                    "User agent cannot be empty".to_string()
                } else {
                    return std::ptr::null_mut(); // Valid
                }
            }
        },
        _ => return std::ptr::null_mut(), // Unknown field
    };
    
    // Convert error message to CString and return pointer
    match CString::new(error_msg) {
        Ok(c_string) => c_string.into_raw(),
        Err(_) => std::ptr::null_mut(),
    }
}

/// Frees a validation error message returned by get_validation_error
/// 
/// # Arguments
/// 
/// * `error_msg` - A pointer to the error message to free
#[no_mangle]
pub extern "C" fn free_validation_error(error_msg: *mut c_char) {
    if !error_msg.is_null() {
        unsafe {
            let _ = CString::from_raw(error_msg);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::ffi::CString;

    #[test]
    fn test_validate_ip() {
        let ip = CString::new("192.168.1.1").unwrap();
        assert_eq!(validate_ip(ip.as_ptr()), 1);
        
        let invalid_ip = CString::new("999.999.999.999").unwrap();
        assert_eq!(validate_ip(invalid_ip.as_ptr()), 0);
        
        let null_ip: *const c_char = std::ptr::null();
        assert_eq!(validate_ip(null_ip), 0);
    }

    #[test]
    fn test_validate_status_code() {
        assert_eq!(validate_status_code(200), 1);
        assert_eq!(validate_status_code(500), 1);
        assert_eq!(validate_status_code(99), 0);
        assert_eq!(validate_status_code(600), 0);
    }

    #[test]
    fn test_validate_response_time() {
        assert_eq!(validate_response_time(1), 1);
        assert_eq!(validate_response_time(50000), 1);
        assert_eq!(validate_response_time(0), 0);
        assert_eq!(validate_response_time(-1), 0);
        assert_eq!(validate_response_time(100000), 0);
    }

    #[test]
    fn test_validate_user_agent() {
        let ua = CString::new("Mozilla/5.0").unwrap();
        assert_eq!(validate_user_agent(ua.as_ptr()), 1);
        
        let empty_ua = CString::new("").unwrap();
        assert_eq!(validate_user_agent(empty_ua.as_ptr()), 0);
        
        let null_ua: *const c_char = std::ptr::null();
        assert_eq!(validate_user_agent(null_ua), 0);
    }

    #[test]
    fn test_validate_log_entry() {
        let ip = CString::new("192.168.1.1").unwrap();
        let ua = CString::new("Mozilla/5.0").unwrap();
        
        assert_eq!(
            validate_log_entry(ip.as_ptr(), 200, 100, ua.as_ptr()), 
            1
        );
        
        assert_eq!(
            validate_log_entry(ip.as_ptr(), 99, 100, ua.as_ptr()), 
            0
        );
    }

    #[test]
    fn test_get_validation_error() {
        let field = CString::new("status_code").unwrap();
        let null_str: *const c_char = std::ptr::null();
        
        let error = get_validation_error(field.as_ptr(), null_str, 99);
        assert!(!error.is_null());
        
        let error_str = unsafe { CStr::from_ptr(error) };
        assert!(error_str.to_str().unwrap().contains("out of range"));
        
        unsafe { free_validation_error(error) };
    }
}