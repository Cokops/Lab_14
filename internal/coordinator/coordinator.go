package coordinator

import (
	"context"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// Coordinator manages worker assignments using etcd
type Coordinator struct {
	Client    *clientv3.Client
	LogDir    string
	WorkerTTL int64 // Time-to-live for worker leases in seconds
}

func NewCoordinator(client *clientv3.Client, logDir string, workerTTL int64) *Coordinator {
	return &Coordinator{
		Client:    client,
		LogDir:    logDir,
		WorkerTTL: workerTTL,
	}
}

func (c *Coordinator) Start(ctx context.Context) {
	log.Println("Coordinator: starting")

	// Main coordination loop
	for {
		select {
		case <-ctx.Done():
			log.Println("Coordinator: shutting down")
			return
		default:
			// Discover active workers
			workers, err := c.getActiveWorkers(ctx)
			if err != nil {
				log.Printf("Coordinator: error getting active workers: %v", err)
				time.Sleep(2 * time.Second)
				continue
			}

			if len(workers) == 0 {
				log.Println("Coordinator: no active workers")
				time.Sleep(5 * time.Second)
				continue
			}

			// Get log files
			files, err := c.getLogFiles()
			if err != nil {
				log.Printf("Coordinator: error getting log files: %v", err)
				time.Sleep(5 * time.Second)
				continue
			}

			if len(files) == 0 {
				log.Println("Coordinator: no log files found")
				time.Sleep(10 * time.Second)
				continue
			}

			// Assign files to workers
			err = c.assignFiles(ctx, workers, files)
			if err != nil {
				log.Printf("Coordinator: error assigning files: %v", err)
			}

			time.Sleep(10 * time.Second)
		}
	}
}

func (c *Coordinator) getActiveWorkers(ctx context.Context) ([]string, error) {
	resp, err := c.Client.Get(ctx, "workers/", clientv3.WithPrefix())
	if err != nil {
		return nil, err
	}

	var workers []string
	for _, kv := range resp.Kvs {
		workerID := strings.TrimPrefix(string(kv.Key), "workers/")
		workers = append(workers, workerID)
	}

	return workers, nil
}

func (c *Coordinator) getLogFiles() ([]string, error) {
	files, err := os.ReadDir(c.LogDir)
	if err != nil {
		return nil, err
	}

	var logFiles []string
	for _, file := range files {
		if !file.IsDir() && (strings.HasSuffix(file.Name(), ".log") || strings.Contains(file.Name(), "access")) {
			logFiles = append(logFiles, file.Name())
		}
	}

	return logFiles, nil
}

func (c *Coordinator) assignFiles(ctx context.Context, workers, files []string) error {
	// Clear previous assignments
	if _, err := c.Client.Delete(ctx, "assignments/", clientv3.WithPrefix()); err != nil {
		return err
	}

	// Randomly assign files to workers
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for _, file := range files {
		worker := workers[rng.Intn(len(workers))]
		key := "assignments/" + file
		if _, err := c.Client.Put(ctx, key, worker); err != nil {
			return err
		}
	}

	log.Printf("Coordinator: assigned %d files to %d workers", len(files), len(workers))
	return nil
}

// RegisterWorker registers a worker with etcd
func (c *Coordinator) RegisterWorker(ctx context.Context, workerID string) (context.CancelFunc, error) {
	// Create a lease with TTL
	leaseResp, err := c.Client.Grant(ctx, c.WorkerTTL)
	if err != nil {
		return nil, err
	}

	// Keep the lease alive
	leaseID := leaseResp.ID
	ctx, cancel := context.WithCancel(ctx)
	keepAliveChan, err := c.Client.KeepAlive(ctx, leaseID)
	if err != nil {
		cancel()
		return nil, err
	}

	// Start keep-alive goroutine
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case _, ok := <-keepAliveChan:
				if !ok {
					return
				}
			}
		}
	}()

	// Register worker with lease
	key := "workers/" + workerID
	if _, err := c.Client.Put(ctx, key, "active", clientv3.WithLease(leaseID)); err != nil {
		cancel()
		return nil, err
	}

	log.Printf("Worker %s: registered with lease ID %x", workerID, leaseID)
	return cancel, nil
}

// DeregisterWorker removes worker registration
func (c *Coordinator) DeregisterWorker(ctx context.Context, workerID string) error {
	key := "workers/" + workerID
	_, err := c.Client.Delete(ctx, key)
	return err
}
