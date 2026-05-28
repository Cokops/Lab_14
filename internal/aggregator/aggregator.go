package aggregator

import (
	"time"

	"zad14/internal/parser"
)

// WindowAggregation represents aggregated data for a time window
type WindowAggregation struct {
	WindowStart       time.Time
	WindowEnd         time.Time
	RecordCount       int
	URLCount          map[string]int
	AvgResponseTime   float64
	TotalResponseTime int
	StatusCodes       map[string]int
}

// NewWindowAggregation creates a new aggregation window
func NewWindowAggregation() *WindowAggregation {
	return &WindowAggregation{
		WindowStart:       time.Now(),
		URLCount:          make(map[string]int),
		StatusCodes:       make(map[string]int),
		AvgResponseTime:   0,
		TotalResponseTime: 0,
		RecordCount:       0,
	}
}

// AddEntry adds a log entry to the aggregation
func AddEntry(w *WindowAggregation, entry parser.LogEntry) {
	// Count by URL
	w.URLCount[entry.URL]++

	// Count status codes
	switch {
	case entry.StatusCode >= 200 && entry.StatusCode < 300:
		w.StatusCodes["2xx"]++
	case entry.StatusCode >= 300 && entry.StatusCode < 400:
		w.StatusCodes["3xx"]++
	case entry.StatusCode >= 400 && entry.StatusCode < 500:
		w.StatusCodes["4xx"]++
	case entry.StatusCode >= 500 && entry.StatusCode < 600:
		w.StatusCodes["5xx"]++
	}

	// Update response time metrics
	w.TotalResponseTime += entry.ResponseTime
	w.RecordCount++
	w.AvgResponseTime = float64(w.TotalResponseTime) / float64(w.RecordCount)
}
