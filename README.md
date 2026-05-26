# Distributed Nginx/Apache Log Collector

A Go-based distributed log collector that uses etcd for coordination and load balancing.

## Architecture

- **Coordinator**: Manages worker assignments using etcd leases and key-value store
- **Workers**: Multiple collector instances that process assigned log files
- **etcd**: Distributed key-value store for coordination and leader election

## Features

- Distributed processing with multiple collector instances
- Dynamic load balancing via etcd coordination
- Graceful shutdown with SIGINT/SIGTERM handling
- Batched writing to output with JSONL format
- Fault tolerance with worker TTL and reassignment

## Log Entry Structure

```go
type LogEntry struct {
    IP           string `json:"ip"`
    Timestamp    string `json:"timestamp"`
    Method       string `json:"method"`
    URL          string `json:"url"`
    StatusCode   int    `json:"status_code"`
    ResponseTime int    `json:"response_time"`
    UserAgent    string `json:"user_agent"`
}
```

## Prerequisites

- Go 1.19+
- Docker
- Docker Compose
- etcd client (optional)

## Setup

1. Create directory structure:

```bash
mkdir -p logs output
```

2. Add sample log files to the `logs` directory.

3. Build the Go binaries:

```bash
# Build coordinator
go build -o bin/coordinator cmd/coordinator/main.go

# Build collector
go build -o bin/collector cmd/collector/main.go
```

## Running with Docker Compose

The recommended way to run the system is using Docker Compose:

```bash
# Start the entire stack
docker-compose up --build

# Start in detached mode
docker-compose up -d --build

# View logs
docker-compose logs -f

# Stop the stack
docker-compose down
```

## Running Manually

Alternatively, you can run the components manually:

1. Start etcd:

```bash
# Run etcd container
docker run -d --name etcd -p 2379:2379 -e ALLOW_NONE_AUTHENTICATION=yes bitnami/etcd:3.5
```

2. Start the coordinator:

```bash
./bin/coordinator \
  --etcd=localhost:2379 \
  --log-dir=./logs \
  --worker-ttl=30
```

3. Start collector workers:

```bash
# Terminal 1
./bin/collector \
  --id=worker1 \
  --etcd=localhost:2379 \
  --log-dir=./logs \
  --output=./output/logs.jsonl \
  --buffer-size=100

# Terminal 2
./bin/collector \
  --id=worker2 \
  --etcd=localhost:2379 \
  --log-dir=./logs \
  --output=./output/logs.jsonl \
  --buffer-size=100
```

## Configuration

### Collector Flags

- `--id`: Unique worker ID (default: worker1)
- `--etcd`: etcd endpoints (default: localhost:2379)
- `--log-dir`: Directory containing log files (default: /var/log/nginx)
- `--output`: Output file for parsed logs (default: logs.jsonl)
- `--buffer-size`: Buffer size before writing to file (default: 100)

### Coordinator Flags

- `--etcd`: etcd endpoints (default: localhost:2379)
- `--log-dir`: Directory containing log files (default: /var/log/nginx)
- `--worker-ttl`: Worker TTL in seconds (default: 30)

## Example Log File

Create `logs/access.log` with the following content:

```
192.168.1.1 - - [10/Oct/2023:13:55:36 +0000] "GET /index.html HTTP/1.1" 200 1234 "-" "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
192.168.1.2 - - [10/Oct/2023:13:55:37 +0000] "POST /api/users HTTP/1.1" 201 567 "-" "curl/7.68.0"
192.168.1.3 - - [10/Oct/2023:13:55:38 +0000] "GET /styles.css HTTP/1.1" 200 890 "-" "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"
192.168.1.4 - - [10/Oct/2023:13:55:39 +0000] "GET /image.png HTTP/1.1" 200 2450 "-" "Mozilla/5.0 (iPhone; CPU iPhone OS 15_0 like Mac OS X)"
192.168.1.5 - - [10/Oct/2023:13:55:40 +0000] "GET /script.js HTTP/1.1" 404 123 "-" "Mozilla/5.0 (Linux; Android 11)"
```

## Expected Output

The parsed logs will be written to `output/logs.jsonl` in JSON Lines format:

```json
{"ip":"192.168.1.1","timestamp":"10/Oct/2023:13:55:36 +0000","method":"GET","url":"/index.html","status_code":200,"response_time":1234,"user_agent":"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"}
{"ip":"192.168.1.2","timestamp":"10/Oct/2023:13:55:37 +0000","method":"POST","url":"/api/users","status_code":201,"response_time":567,"user_agent":"curl/7.68.0"}
{"ip":"192.168.1.3","timestamp":"10/Oct/2023:13:55:38 +0000","method":"GET","url":"/styles.css","status_code":200,"response_time":890,"user_agent":"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"}
```

## How It Works

1. **Coordinator**:
   - Connects to etcd
   - Monitors for active workers
   - Discovers log files in the specified directory
   - Randomly assigns files to available workers
   - Rebalances assignments when workers join/leave

2. **Workers**:
   - Register with etcd using a lease
   - Maintain heartbeat to keep lease alive
   - Query etcd for assigned files
   - Parse log entries and buffer results
   - Write batches to output file in JSON Lines format

3. **Fault Tolerance**:
   - Workers have TTL (30s by default)
   - If a worker fails, its lease expires
   - Coordinator detects expired leases and reassigns work
   - No single point of failure

## Graceful Shutdown

All components handle SIGINT (Ctrl+C) and SIGTERM signals:

- Workers: Stop processing, flush buffer, unregister from etcd
- Coordinator: Stop assignment loop, unregister from etcd

## Monitoring etcd State

You can inspect the etcd state using the etcdctl command:

```bash
# List all keys
etcdctl --endpoints=localhost:2379 get "" --prefix

# Watch worker registrations
etcdctl --endpoints=localhost:2379 watch workers/

# Watch file assignments
etcdctl --endpoints=localhost:2379 watch assignments/
```

## Future Improvements

- Add metrics collection (Prometheus)
- Implement log file rotation handling
- Add support for different log formats (CLF, JSON, etc.)
- Implement checkpointing for fault-tolerant processing
- Add TLS encryption for etcd communication
- Implement leader election for multiple coordinators
- Add rate limiting and backpressure
- Support for cloud storage output (S3, GCS, etc.)
