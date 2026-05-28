//go:build cgo
// +build cgo

package main

import (
	"testing"
	"zad14/internal/parser"
	"github.com/stretchr/testify/assert"
)

func TestValidateLogEntry_Valid(t *testing.T) {
	entry := parser.LogEntry{
		IP:           "192.168.1.1",
		StatusCode:   200,
		ResponseTime: 100,
		UserAgent:    "Mozilla/5.0",
	}

	assert.True(t, ValidateLogEntry(entry))
}

func TestValidateLogEntry_InvalidIP(t *testing.T) {
	entry := parser.LogEntry{
		IP:           "999.999.999.999",
		StatusCode:   200,
		ResponseTime: 100,
		UserAgent:    "Mozilla/5.0",
	}

	assert.False(t, ValidateLogEntry(entry))
}

func TestValidateLogEntry_InvalidStatusCode(t *testing.T) {
	entry := parser.LogEntry{
		IP:           "192.168.1.1",
		StatusCode:   99,
		ResponseTime: 100,
		UserAgent:    "Mozilla/5.0",
	}

	assert.False(t, ValidateLogEntry(entry))
}

func TestValidateLogEntry_InvalidResponseTime(t *testing.T) {
	entry := parser.LogEntry{
		IP:           "192.168.1.1",
		StatusCode:   200,
		ResponseTime: 0,
		UserAgent:    "Mozilla/5.0",
	}

	assert.False(t, ValidateLogEntry(entry))
}
