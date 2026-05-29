package parser

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestParseLogLine_Valid(t *testing.T) {
	line := "192.168.1.1 - - [10/Oct/2023:13:55:36 +0000] \"GET /index.html HTTP/1.1\" 200 1234 \"-\" \"Mozilla/5.0\""

	entry, err := ParseLogLine(line)

	assert.NoError(t, err)
	assert.Equal(t, "192.168.1.1", entry.IP)
	assert.Equal(t, "10/Oct/2023:13:55:36 +0000", entry.Timestamp)
	assert.Equal(t, "GET", entry.Method)
	assert.Equal(t, "/index.html", entry.URL)
	assert.Equal(t, 200, entry.StatusCode)
	assert.Equal(t, 1234, entry.ResponseTime)
	assert.Equal(t, "Mozilla/5.0", entry.UserAgent)
}

func TestParseLogLine_ValidWithDifferentFormat(t *testing.T) {
	line := "10.0.0.1 - - [10/Dec/2024:13:45:23 +0300] \"POST /api/login HTTP/1.1\" 404 567 \"-\" \"curl/7.68.0\""

	entry, err := ParseLogLine(line)

	assert.NoError(t, err)
	assert.Equal(t, "10.0.0.1", entry.IP)
	assert.Equal(t, "POST", entry.Method)
	assert.Equal(t, "/api/login", entry.URL)
	assert.Equal(t, 404, entry.StatusCode)
	assert.Equal(t, 567, entry.ResponseTime)
	assert.Equal(t, "curl/7.68.0", entry.UserAgent)
}

func TestParseLogLine_InvalidFormat(t *testing.T) {
	line := "invalid log format"

	_, err := ParseLogLine(line)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no method found")
}

func TestParseLogLine_MissingFields(t *testing.T) {
	// Строка без кавычек - должна вызвать ошибку
	line := "192.168.1.1 - - [10/Oct/2023:13:55:36 +0000]"

	_, err := ParseLogLine(line)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no method found")
}

func TestParseLogLine_EmptyLine(t *testing.T) {
	line := ""

	_, err := ParseLogLine(line)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty line")
}

func TestParseTimestamp(t *testing.T) {
	tsStr := "10/Oct/2023:13:55:36 +0000"

	layout := "02/Jan/2006:15:04:05 -0700"
	expected, err := time.Parse(layout, tsStr)

	assert.NoError(t, err)
	assert.Equal(t, 2023, expected.Year())
	assert.Equal(t, time.October, expected.Month())
	assert.Equal(t, 10, expected.Day())
	assert.Equal(t, 13, expected.Hour())
	assert.Equal(t, 55, expected.Minute())
	assert.Equal(t, 36, expected.Second())
}
