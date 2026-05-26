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
	"sync"
	"syscall"
	"time"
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

// Worker handles reading and parsing log files
type Worker struct {
	ID          string
	Client      *clientv3.Client
	LogDir      string
	BufferSize  int
	Buffer      []LogEntry
	BufferMutex sync.Mutex
	WriteMutex  sync.Mutex
	OutputFile  string
	CancelFunc  context.CancelFunc
}

func NewWorker(id string, client *clientv3.Client, logDir, outputFile string, bufferSize int) *Worker {
	return &Worker{
		ID:         id,
		Client:     client,
		LogDir:     logDir,
		BufferSize: bufferSize,
		Buffer:     make([]LogEntry, 0, bufferSize),
		OutputFile: outputFile,
	}
}

func (w *Worker) Start(ctx context.Context) {
	log.Printf("Worker %s: starting\n", w.ID)

	// Graceful shutdown setup
	ctx, cancel := context.WithCancel(ctx)
	w.CancelFunc = cancel
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		log.Printf("Worker %s: received shutdown signal\n", w.ID)
		cancel()
	}()

	// Main worker loop
	for {
		select {
		case <-ctx.Done():
			log.Printf("Worker %s: shutting down gracefully\n", w.ID)
			w.flushBuffer()
			return
		default:
			// Get assigned files from etcd
			assignedFiles, err := w.getAssignedFiles(ctx)
			if err != nil {
				log.Printf("Worker %s: error getting assignments: %v\n", w.ID, err)
				time.Sleep(2 * time.Second)
				continue
			}

			// Process each assigned file
			for _, filename := range assignedFiles {
				log.Printf("Worker %s: processing %s\n", w.ID, filename)
				if err := w.processFile(ctx, filename); err != nil {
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
	lineNum := 0

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			line := scanner.Text()
			lineNum++

			// Skip empty lines
			if strings.TrimSpace(line) == "" {
				continue
			}

			// Parse log line
			entry, err := ParseLogLine(line)
			if err != nil {
				log.Printf("Worker %s: failed to parse line %d in %s: %v\n", w.ID, lineNum, filename, err)
				continue
			}

			// Add to buffer
			w.addToBuffer(entry)
		}
	}

	return scanner.Err()
}

func (w *Worker) addToBuffer(entry LogEntry) {
	w.BufferMutex.Lock()
	w.Buffer = append(w.Buffer, entry)
	full := len(w.Buffer) >= w.BufferSize
	w.BufferMutex.Unlock()

	if full {
		w.flushBuffer()
	}
}

func (w *Worker) flushBuffer() {
	w.WriteMutex.Lock()
	defer w.WriteMutex.Unlock()

	w.BufferMutex.Lock()
	if len(w.Buffer) == 0 {
		w.BufferMutex.Unlock()
		return
	}
	// Copy buffer and clear
	entries := make([]LogEntry, len(w.Buffer))
	copy(entries, w.Buffer)
	w.Buffer = w.Buffer[:0]
	w.BufferMutex.Unlock()

	// Write to file
	file, err := os.OpenFile(w.OutputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Worker %s: failed to open output file: %v\n", w.ID, err)
		return
	}
	defer file.Close()

	for _, entry := range entries {
		data, err := json.Marshal(entry)
		if err != nil {
			log.Printf("Worker %s: failed to marshal log entry: %v\n", w.ID, err)
			continue
		}
		if _, err := file.WriteString(string(data) + "\n"); err != nil {
			log.Printf("Worker %s: failed to write log entry: %v\n", w.ID, err)
		}
	}

	log.Printf("Worker %s: flushed %d entries to %s\n", w.ID, len(entries), w.OutputFile)
}

// ParseLogLine parses a single log line into LogEntry
// Example: 192.168.1.1 - - [10/Oct/2023:13:55:36 +0000] "GET /index.html HTTP/1.1" 200 1234 "-" "Mozilla/5.0"
func ParseLogLine(line string) (LogEntry, error) {
	var entry LogEntry
	// This is a simplified parser - in production use a more robust one
	parts := strings.Split(line, " ")
	if len(parts) < 10 {
		return entry, fmt.Errorf("invalid log format: too few parts")
	}

	// IP
	entry.IP = parts[0]

	// Timestamp - extract from brackets
	if len(parts[3]) > 1 {
		entry.Timestamp = parts[3][1:] // remove leading [
	}
	if len(parts[4]) > 0 {
		entry.Timestamp += " " + parts[4]
	}
	if len(entry.Timestamp) > 0 && entry.Timestamp[len(entry.Timestamp)-1] == ']' {
		entry.Timestamp = entry.Timestamp[:len(entry.Timestamp)-1] // remove trailing ]
	}

	// Method and URL
	if len(parts[5]) > 1 {
		req := parts[5][1:] // remove leading "
		reqParts := strings.Split(req, " ")
		if len(reqParts) >= 2 {
			entry.Method = reqParts[0]
			entry.URL = reqParts[1]
		}
	}

	// Status code
	statusCode, err := strconv.Atoi(parts[8])
	if err != nil {
		return entry, fmt.Errorf("invalid status code: %v", err)
	}
	entry.StatusCode = statusCode

	// Response time (assuming it's in the last numeric field before user agent)
	// This is simplified - adjust based on your log format
	for i := len(parts) - 1; i >= 0; i-- {
		if val, err := strconv.Atoi(parts[i]); err == nil {
			// Simple heuristic: pick the last number that's not the status code
			if i != 8 {
				entry.ResponseTime = val
				break
			}
		}
	}

	// User agent - everything after the user agent quote
	for i, part := range parts {
		if strings.HasPrefix(part, "\"Mozilla") || strings.HasPrefix(part, "\"Chrome") || strings.HasPrefix(part, "\"Safari") {
			ua := strings.Join(parts[i:], " ")
			if len(ua) > 1 && ua[0] == '"' {
				ua = ua[1:]
			}
			if len(ua) > 0 && ua[len(ua)-1] == '"' {
				ua = ua[:len(ua)-1]
			}
			entry.UserAgent = ua
			break
		}
	}

	return entry, nil
}

func main() {
	workerID := flag.String("id", "worker1", "Worker ID")
	etcdEndpoints := flag.String("etcd", "localhost:2379", "etcd endpoints")
	logDir := flag.String("log-dir", "/var/log/nginx", "Directory containing log files")
	outputFile := flag.String("output", "logs.jsonl", "Output file for parsed logs")
	bufferSize := flag.Int("buffer-size", 100, "Buffer size before writing to file")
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

	// Create worker
	worker := NewWorker(*workerID, client, *logDir, *outputFile, *bufferSize)

	// Start worker
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	worker.Start(ctx)
}
