package parser

import (
	"fmt"
	"strconv"
	"strings"
)

type LogEntry struct {
	IP           string
	Timestamp    string
	Method       string
	URL          string
	StatusCode   int
	ResponseTime int
	UserAgent    string
}

func ParseLogLine(line string) (LogEntry, error) {
	var entry LogEntry

	if len(line) == 0 {
		return entry, fmt.Errorf("empty line")
	}

	// Находим первую кавычку с методом
	startQuote := strings.Index(line, `"`)
	if startQuote == -1 {
		return entry, fmt.Errorf("no method found")
	}

	endQuote := strings.Index(line[startQuote+1:], `"`)
	if endQuote == -1 {
		return entry, fmt.Errorf("no closing quote")
	}
	endQuote += startQuote + 1

	// Извлекаем метод и URL
	methodPart := line[startQuote+1 : endQuote]
	methodParts := strings.Split(methodPart, " ")
	if len(methodParts) >= 2 {
		entry.Method = methodParts[0]
		entry.URL = methodParts[1]
	}

	// Извлекаем IP (первое слово)
	parts := strings.Fields(line)
	if len(parts) >= 1 {
		entry.IP = parts[0]
	}

	// Извлекаем timestamp (в квадратных скобках)
	startBracket := strings.Index(line, "[")
	if startBracket != -1 {
		endBracket := strings.Index(line, "]")
		if endBracket != -1 && endBracket > startBracket {
			entry.Timestamp = line[startBracket+1 : endBracket]
		}
	}

	// Извлекаем status code и response time
	for i, part := range parts {
		if code, err := strconv.Atoi(part); err == nil && code >= 100 && code <= 599 {
			entry.StatusCode = code
			if i+1 < len(parts) {
				if rt, err := strconv.Atoi(parts[i+1]); err == nil {
					entry.ResponseTime = rt
				}
			}
			break
		}
	}

	// Извлекаем user agent (последняя кавычка)
	lastQuote := strings.LastIndex(line, `"`)
	if lastQuote != -1 && lastQuote > startQuote {
		ua := line[lastQuote+1:]
		ua = strings.TrimSpace(ua)
		// Убираем возможную вторую кавычку в конце
		ua = strings.TrimSuffix(ua, `"`)
		entry.UserAgent = ua
	}

	// Если user agent пустой, используем последний элемент
	if entry.UserAgent == "" && len(parts) > 0 {
		entry.UserAgent = parts[len(parts)-1]
		entry.UserAgent = strings.Trim(entry.UserAgent, `"`)
	}

	// Проверка
	if entry.Method == "" {
		return entry, fmt.Errorf("method not found in line: %s", line)
	}
	if entry.URL == "" {
		return entry, fmt.Errorf("URL not found in line: %s", line)
	}

	return entry, nil
}
