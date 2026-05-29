package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateLogEntry_Valid(t *testing.T) {
	entry := LogEntry{
		IP:           "192.168.1.1",
		Timestamp:    "10/Oct/2023:13:55:36 +0000",
		Method:       "GET",
		URL:          "/index.html",
		StatusCode:   200,
		ResponseTime: 123,
		UserAgent:    "Mozilla/5.0",
	}


	err := ValidateLogEntry(entry)

	assert.NoError(t, err)
}

func TestValidateLogEntry_InvalidIP(t *testing.T) {
	entry := LogEntry{
		IP:           "-",
		Timestamp:    "10/Oct/2023:13:55:36 +0000",
		Method:       "GET",
		URL:          "/index.html",
		StatusCode:   200,
		ResponseTime: 123,
		UserAgent:    "Mozilla/5.0",
	}

	err := ValidateLogEntry(entry)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid IP")
	assert.Contains(t, err.Error(), "'-'")
}

func TestValidateLogEntry_InvalidStatusCode(t *testing.T) {
	entry := LogEntry{
		IP:           "192.168.1.1",
		Timestamp:    "10/Oct/2023:13:55:36 +0000",
		Method:       "GET",
		URL:          "/index.html",
		StatusCode:   99,
		ResponseTime: 123,
		UserAgent:    "Mozilla/5.0",
	}

	err := ValidateLogEntry(entry)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid HTTP status code")
}

func TestValidateLogEntry_NegativeResponseTime(t *testing.T) {
	entry := LogEntry{
		IP:           "192.168.1.1",
		Timestamp:    "10/Oct/2023:13:55:36 +0000",
		Method:       "GET",
		URL:          "/index.html",
		StatusCode:   200,
		ResponseTime: -50,
		UserAgent:    "Mozilla/5.0",
	}

	err := ValidateLogEntry(entry)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "negative response time")
}

func TestValidateLogEntry_MissingTimestamp(t *testing.T) {
	entry := LogEntry{
		IP:           "192.168.1.1",
		Timestamp:    "-",
		Method:       "GET",
		URL:          "/index.html",
		StatusCode:   200,
		ResponseTime: 123,
		UserAgent:    "Mozilla/5.0",
	}

	err := ValidateLogEntry(entry)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "missing timestamp")
}

func TestValidateLogEntry_MissingURL(t *testing.T) {
	entry := LogEntry{
		IP:           "192.168.1.1",
		Timestamp:    "10/Oct/2023:13:55:36 +0000",
		Method:       "GET",
		URL:          "-",
		StatusCode:   200,
		ResponseTime: 123,
		UserAgent:    "Mozilla/5.0",
	}

	err := ValidateLogEntry(entry)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "missing URL")
}
