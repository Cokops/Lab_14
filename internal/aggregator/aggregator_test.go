package aggregator

import (
	"testing"
	"time"

	"zad14/internal/parser"
	"github.com/stretchr/testify/assert"
)

func TestAddEntry(t *testing.T) {
	agg := NewWindowAggregation()

	entry1 := parser.LogEntry{
		IP:           "192.168.1.1",
		Timestamp:    "10/Oct/2023:13:55:36 +0000",
		Method:       "GET",
		URL:          "/index.html",
		StatusCode:   200,
		ResponseTime: 123,
		UserAgent:    "Mozilla/5.0",
	}

	entry2 := parser.LogEntry{
		IP:           "192.168.1.2",
		Timestamp:    "10/Oct/2023:13:55:37 +0000",
		Method:       "POST",
		URL:          "/api/users",
		StatusCode:   404,
		ResponseTime: 456,
		UserAgent:    "curl/7.68.0",
	}

	AddEntry(agg, entry1)
	AddEntry(agg, entry2)

	assert.Equal(t, 2, agg.RecordCount)
	assert.Equal(t, 579, agg.TotalResponseTime)
	assert.Equal(t, 289.5, agg.AvgResponseTime)
	assert.Equal(t, 1, agg.URLCount["/index.html"])
	assert.Equal(t, 1, agg.URLCount["/api/users"])
	assert.Equal(t, 1, agg.StatusCodes["2xx"])
	assert.Equal(t, 1, agg.StatusCodes["4xx"])
}

func TestNewWindowAggregation(t *testing.T) {
	agg := NewWindowAggregation()

	assert.WithinDuration(t, time.Now(), agg.WindowStart, time.Second)
	assert.NotNil(t, agg.URLCount)
	assert.NotNil(t, agg.StatusCodes)
	assert.Equal(t, 0, agg.RecordCount)
	assert.Equal(t, 0, agg.TotalResponseTime)
	assert.Equal(t, 0.0, agg.AvgResponseTime)
}
