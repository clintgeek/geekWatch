# Technical Specification: geekWatch (v1.0.0)

## 1. Overview
`geekWatch` is a lightweight, high-concurrency observability agent written in Go. It operates as a sidecar utility to monitor the GeekSuite ecosystem by tailing application logs, aggregating system metrics, and exposing a real-time telemetry stream.

## 2. Functional Requirements

### 2.1 Log Ingestion (The "Tail" Engine)
- **Multi-Source Tailing:** Simultaneously monitor multiple discrete log files (e.g., `basegeek.log`, `storygeek.log`, `geekPR.log`) without file locks. Must support following file descriptor changes (log rotation).
- **Efficient Pattern Matching:** Identify and extract log levels (`INFO`, `WARN`, `ERROR`, `CRITICAL`) and HTTP status codes (`2xx`-`5xx`). Favor fast string searching (e.g., `strings.Contains`) over regex where possible to conserve CPU.
- **Buffer Management:** Implement an internal ring buffer to prevent data loss during high-burst logging events.

### 2.2 System Resource Monitoring
- **Process Tracking:** Monitor CPU and Resident Set Size (RSS) memory usage for specific PIDs associated with the GeekSuite.
- **Disk I/O:** Track write frequency to the logging directory to prevent disk saturation.

### 2.3 Health Probing
- **Endpoint Heartbeats:** Perform periodic GET requests to the `basegeek` GraphQL health check and local LLM (Ollama) endpoints. Must handle connection timeouts gracefully.
- **Latency Calculation:** Measure and record Round Trip Time (RTT) for all internal service pings.

## 3. Technical Architecture

### 3.1 Concurrency Model (Fan-In)
- **Watchers:** One dedicated Goroutine per log file source.
- **The Hub:** A central `Event` channel that collects `LogEntry` structs from all Watchers.
- **Processors:** A worker pool that consumes the `Event` channel to perform pattern matching and metric updates.

### 3.2 Data Structures

```go
type LogEvent struct {
    Source    string    // e.g., "storygeek"
    Level     string    // e.g., "ERROR"
    Message   string    // Raw log line
    Timestamp time.Time 
}

type MetricsSnapshot struct {
    Uptime       time.Duration
    RequestsSec  float64
    ErrorRate    float64
    MemoryUsage  uint64
}
```

## 4. Interfaces & Integration

### 4.1 Input Sources
- **File System:** Local `.log` files defined in `config.yaml`.
- **Process Table:** OS-level process IDs for resource tracking.

### 4.2 Output Sinks
- **WebSocket Server:** A local server (default port 9090) broadcasting a JSON stream of live events for a dashboard.
- **Prometheus Exporter:** An optional `/metrics` endpoint for standard Prometheus scraping.
- **CLI Dashboard:** A simple TUI (Terminal User Interface) showing live status using the `bubbletea` or `termui` library.

## 5. Implementation Constraints
- **Memory Ceiling:** Must maintain a memory footprint <15MB under normal load.
- **Binary Portability:** Must compile to a single static binary with no external runtime dependencies.
- **Signal Handling:** Support graceful shutdown on `SIGINT`/`SIGTERM`, ensuring all file descriptors are closed.