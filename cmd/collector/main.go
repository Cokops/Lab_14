package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3" // Исправленный импорт для etcd v3
)

// LogEntry represents a parsed log line
type LogEntry struct {
	IP           string `json:"ip"`
	Timestamp    string `json:"timestamp"`
	Method       string `json:"method"`
	URL          string `json:"url"`
	StatusCode   int    `json:"status_code"`
	ResponseTime int    `json:"response_time"`
	UserAgent    string `json:"user_agent"`
}

// WindowAggregation represents aggregated data for a time window
type WindowAggregation struct {
	WindowStart       time.Time      `json:"window_start"`
	WindowEnd         time.Time      `json:"window_end"`
	RecordCount       int            `json:"record_count"`
	URLCount          map[string]int `json:"url_count"`
	AvgResponseTime   float64        `json:"avg_response_time"`
	TotalResponseTime int            `json:"total_response_time"`
	StatusCodes       map[string]int `json:"status_codes"`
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
func (w *WindowAggregation) AddEntry(entry LogEntry) {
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

// Worker handles reading, parsing, and aggregating log files
type Worker struct {
	ID              string
	Client          *clientv3.Client
	LogDir          string
	OutputFile      string
	CancelFunc      context.CancelFunc
	AggregationChan chan *WindowAggregation
	WindowDuration  time.Duration
	MaxRecords      int
}

func NewWorker(id string, client *clientv3.Client, logDir, outputFile string, windowDuration time.Duration, maxRecords int) *Worker {
	return &Worker{
		ID:              id,
		Client:          client,
		LogDir:          logDir,
		OutputFile:      outputFile,
		AggregationChan: make(chan *WindowAggregation, 100),
		WindowDuration:  windowDuration,
		MaxRecords:      maxRecords,
	}
}

func (w *Worker) Start(ctx context.Context) {
	log.Printf("Worker %s: starting\n", w.ID)

	// Graceful shutdown setup
	workerCtx, cancel := context.WithCancel(ctx)
	w.CancelFunc = cancel
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		log.Printf("Worker %s: received shutdown signal\n", w.ID)
		cancel()
	}()

	// Start aggregation processor
	go w.processAggregations(workerCtx)

	// Main worker loop
	for {
		select {
		case <-workerCtx.Done():
			log.Printf("Worker %s: shutting down gracefully\n", w.ID)
			return
		default:
			// Get assigned files from etcd
			assignedFiles, err := w.getAssignedFiles(workerCtx)
			if err != nil {
				log.Printf("Worker %s: error getting assignments: %v\n", w.ID, err)
				time.Sleep(2 * time.Second)
				continue
			}

			// Process each assigned file
			for _, filename := range assignedFiles {
				log.Printf("Worker %s: processing %s\n", w.ID, filename)
				if err := w.processFile(workerCtx, filename); err != nil {
					log.Printf("Worker %s: error processing %s: %v\n", w.ID, filename, err)
				}
			}

			time.Sleep(5 * time.Second)
		}
	}
}

func (w *Worker) getAssignedFiles(ctx context.Context) ([]string, error) {
	resp, err := w.Client.Get(ctx, "assignments/", clientv3.WithPrefix())
	if err != nil {
		return nil, err
	}

	var files []string
	for _, kv := range resp.Kvs {
		if string(kv.Value) == w.ID {
			key := strings.TrimPrefix(string(kv.Key), "assignments/")
			files = append(files, key)
		}
	}

	return files, nil
}

func (w *Worker) processFile(ctx context.Context, filename string) error {
	filepath := w.LogDir + "/" + filename
	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// Create new aggregation window
	currentAgg := NewWindowAggregation()
	windowTimer := time.NewTimer(w.WindowDuration)
	recordCount := 0

	// Reset window
	resetWindow := func() {
		currentAgg = NewWindowAggregation()
		recordCount = 0
		if !windowTimer.Stop() {
			<-windowTimer.C // Drain channel if timer expired
		}
		windowTimer.Reset(w.WindowDuration)
	}

	// Process each line
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			// Flush current window if it has data
			if recordCount > 0 {
				currentAgg.WindowEnd = time.Now()
				w.AggregationChan <- currentAgg
			}
			return ctx.Err()
		case <-windowTimer.C:
			// Window duration reached
			if recordCount > 0 {
				currentAgg.WindowEnd = time.Now()
				w.AggregationChan <- currentAgg
			}
			resetWindow()
		default:
			// Continue processing
		}

		line := scanner.Text()

		// Skip empty lines
		if strings.TrimSpace(line) == "" {
			continue
		}

		// Parse log line
		entry, err := ParseLogLine(line)
		if err != nil {
			log.Printf("Worker %s: failed to parse line in %s: %v\n", w.ID, filename, err)
			continue
		}

		// Add to current aggregation
		currentAgg.AddEntry(entry)
		recordCount++

		// Check if max records reached
		if recordCount >= w.MaxRecords {
			currentAgg.WindowEnd = time.Now()
			w.AggregationChan <- currentAgg
			resetWindow()
		}
	}

	// Flush final window if it has data
	if recordCount > 0 {
		currentAgg.WindowEnd = time.Now()
		w.AggregationChan <- currentAgg
	}

	return scanner.Err()
}

// processAggregations handles sending aggregated data
func (w *Worker) processAggregations(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case agg := <-w.AggregationChan:
			// Convert to JSON and send
			data, err := json.Marshal(agg)
			if err != nil {
				log.Printf("Worker %s: failed to marshal aggregation: %v\n", w.ID, err)
				continue
			}

			// Write to file
			w.writeAggregationToFile(string(data))
		}
	}
}

// writeAggregationToFile writes the aggregated data to file
func (w *Worker) writeAggregationToFile(data string) {
	// Ensure output directory exists
	if err := os.MkdirAll("output", 0755); err != nil {
		log.Printf("Worker %s: failed to create output dir: %v\n", w.ID, err)
		return
	}

	file, err := os.OpenFile(w.OutputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Worker %s: failed to open output file: %v\n", w.ID, err)
		return
	}
	defer file.Close()

	if _, err := file.WriteString(data + "\n"); err != nil {
		log.Printf("Worker %s: failed to write aggregation: %v\n", w.ID, err)
	}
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

func main() {
	workerID := flag.String("id", "worker1", "Worker ID")
	etcdEndpoints := flag.String("etcd", "localhost:2379", "etcd endpoints")
	logDir := flag.String("log-dir", "logs", "Directory containing log files")
	outputFile := flag.String("output", "output/aggregations.jsonl", "Output file for aggregated data")
	windowDuration := flag.Duration("window", 30*time.Second, "Aggregation window duration")
	maxRecords := flag.Int("max-records", 1000, "Maximum records per window")
	flag.Parse()

	// Connect to etcd
	client, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{*etcdEndpoints},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatalf("Failed to connect to etcd: %v", err)
	}
	defer client.Close()

	// Create output directory
	if err := os.MkdirAll("output", 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	// Create worker
	worker := NewWorker(*workerID, client, *logDir, *outputFile, *windowDuration, *maxRecords)

	// Start worker
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	worker.Start(ctx)
}
