package main

import (
	"bufio"
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"zad14/internal/aggregator"
	"zad14/internal/parser"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// Worker handles reading, parsing, and aggregating log files
type Worker struct {
	ID              string
	Client          *clientv3.Client
	LogDir          string
	OutputFile      string
	CancelFunc      context.CancelFunc
	AggregationChan chan *aggregator.WindowAggregation
	WindowDuration  time.Duration
	MaxRecords      int
}

func NewWorker(id string, client *clientv3.Client, logDir, outputFile string, windowDuration time.Duration, maxRecords int) *Worker {
	return &Worker{
		ID:              id,
		Client:          client,
		LogDir:          logDir,
		OutputFile:      outputFile,
		AggregationChan: make(chan *aggregator.WindowAggregation, 100),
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
	currentAgg := aggregator.NewWindowAggregation()
	windowTimer := time.NewTimer(w.WindowDuration)
	recordCount := 0

	// Reset window
	resetWindow := func() {
		currentAgg = aggregator.NewWindowAggregation()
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

		// Parse log line (используем parser напрямую)
		entry, err := parser.ParseLogLine(line)
		if err != nil {
			log.Printf("Worker %s: failed to parse line in %s: %v\n", w.ID, filename, err)
			continue
		}

		// Add to current aggregation (передаём parser.LogEntry)
		aggregator.AddEntry(currentAgg, entry)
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

// Убираем функцию-обёртку ParseLogLine, используем parser.ParseLogLine напрямую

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

	// Start the Arrow Flight server in a goroutine
	go StartFlightServer(worker.AggregationChan, "8080")

	// Start worker
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	worker.Start(ctx)
}
