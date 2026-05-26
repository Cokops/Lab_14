package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"zad14/internal/coordinator" // Исправлено: zad14 с маленькой буквы

	clientv3 "go.etcd.io/etcd/client/v3"
)

func main() {
	etcdEndpoints := flag.String("etcd", "localhost:2379", "etcd endpoints")
	logDir := flag.String("log-dir", "/var/log/nginx", "Directory containing log files")
	workerTTL := flag.Int64("worker-ttl", 30, "Worker TTL in seconds")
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

	// Create coordinator
	coord := coordinator.NewCoordinator(client, *logDir, *workerTTL)

	// Generate worker ID based on timestamp
	workerID := "coordinator-" + strconv.FormatInt(time.Now().Unix(), 10)

	// Register with etcd
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	deregister, err := coord.RegisterWorker(ctx, workerID)
	if err != nil {
		log.Fatalf("Failed to register coordinator: %v", err)
	}
	defer func() {
		if err := coord.DeregisterWorker(context.Background(), workerID); err != nil {
			log.Printf("Failed to deregister coordinator: %v", err)
		}
	}()

	// Graceful shutdown setup
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		log.Println("Coordinator: received shutdown signal")
		cancel()
		deregister()
	}()

	// Start coordinator
	coord.Start(ctx)
}
