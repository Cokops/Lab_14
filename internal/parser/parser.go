package parser

import (
	"fmt"
	"strconv"
	"strings"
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

// ParseLogLine parses a single log line into LogEntry
// Example: 192.168.1.1 - - [10/Dec/2024:13:45:23 +0000] "GET /index.html HTTP/1.1" 200 1234 "-" "Mozilla/5.0"
func ParseLogLine(line string) (LogEntry, error) {
	var entry LogEntry

	// Пример: 192.168.1.1 - - [10/Dec/2024:13:45:23 +0000] "GET /index.html HTTP/1.1" 200 1234 "-" "Mozilla/5.0"
	parts := strings.Split(line, " ")
	if len(parts) < 10 {
		return entry, fmt.Errorf("invalid log format: too few parts")
	}

	// IP (первое поле)
	entry.IP = parts[0]

	// Timestamp - извлекаем из квадратных скобок
	for idx, part := range parts {
		if strings.HasPrefix(part, "[") {
			timestamp := strings.TrimPrefix(part, "[")
			if idx+1 < len(parts) && strings.Contains(parts[idx+1], "]") {
				timestamp += " " + strings.TrimSuffix(parts[idx+1], "]")
			} else {
				timestamp = strings.TrimSuffix(timestamp, "]")
			}
			entry.Timestamp = timestamp
			break
		}
	}

	// Method и URL (в кавычках)
	for _, part := range parts {
		if strings.HasPrefix(part, `"`) && strings.Contains(part, "HTTP") {
			req := strings.TrimPrefix(part, `"`)
			reqParts := strings.Split(req, " ")
			if len(reqParts) >= 2 {
				entry.Method = reqParts[0]
				entry.URL = reqParts[1]
			}
			break
		}
	}

	// Status code
	for idx, part := range parts {
		if code, err := strconv.Atoi(part); err == nil && code >= 100 && code <= 599 {
			entry.StatusCode = code
			// Response time (следующее число после статуса)
			if idx+1 < len(parts) {
				if respTime, err := strconv.Atoi(parts[idx+1]); err == nil {
					entry.ResponseTime = respTime
				}
			}
			break
		}
	}

	// User Agent (последнее поле в кавычках)
	for i := len(parts) - 1; i >= 0; i-- {
		if strings.Contains(parts[i], `"`) && (strings.Contains(parts[i], "Mozilla") ||
			strings.Contains(parts[i], "curl") || strings.Contains(parts[i], "Python")) {
			ua := parts[i]
			ua = strings.TrimPrefix(ua, `"`)
			ua = strings.TrimSuffix(ua, `"`)
			entry.UserAgent = ua
			break
		}
	}

	return entry, nil
}
