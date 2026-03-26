# geekWatch Implementation Steps

This document outlines the step-by-step process for building the `geekWatch` agent. It must be followed exactly in this order.

## Phase 1: Project Setup & Scaffolding
1. **Initialize Go Module**: 
   - Run: `mkdir -p /mnt/Media/Projects/geekWatch && cd /mnt/Media/Projects/geekWatch`
   - Run: `go mod init github.com/geeksuite/geekWatch`
2. **Create Directory Structure**: 
   - Run: `mkdir -p cmd/geekwatch internal/config internal/tail internal/metrics internal/hub internal/api`
   - Create `cmd/geekwatch/main.go` with a basic `package main` and `func main() { fmt.Println("geekWatch starting...") }`.
3. **Setup Basic Config**: 
   - Create `config.yaml` in the root directory.
   - Add dummy data:
     ```yaml
     logs:
       - path: /tmp/basegeek.log
         source: basegeek
     endpoints:
       - url: http://localhost:4000/health
         name: basegeek_gql
     ```
4. **Implement Config Loader**: 
   - Run: `go get github.com/spf13/viper`
   - Create `internal/config/config.go`.
   - Write a `LoadConfig(path string)` function that uses `viper` to read the `config.yaml` and return a populated Go struct.

## Phase 2: Log Ingestion (The "Tail" Engine)
1. **Setup File Tailing Library**: 
   - Run: `go get github.com/nxadm/tail`
2. **Implement Basic Tailing**: 
   - Create `internal/tail/tailer.go`.
   - Write a function `StartTailing(filePath string)` that uses the `tail` library to print new lines to stdout. Ensure `ReOpen: true` is set in the tail config to handle log rotation.
3. **Basic Parsing**: 
   - In `tailer.go`, implement a helper function `extractLevel(line string) string` that uses `strings.Contains` to check for "INFO", "WARN", "ERROR", "CRITICAL".
4. **Define LogEvent Struct**: 
   - Create `internal/hub/types.go`.
   - Add the `LogEvent` struct from `THE_PLAN.md`.

## Phase 3: Event Hub and Processing
1. **Create The Hub**: 
   - Create `internal/hub/hub.go`.
   - Define a `Hub` struct holding an `EventStream chan LogEvent`.
   - Create a `NewHub()` function that initializes the channel with a buffer (e.g., `make(chan LogEvent, 1000)`).
2. **Connect Tailers to Hub**: 
   - Modify `StartTailing` to accept the `Hub` as an argument.
   - Instead of printing to stdout, construct a `LogEvent` and send it to `hub.EventStream <- event`.
3. **Implement The Processor Pool**: 
   - In `internal/hub/hub.go`, write a `RunProcessors(workers int)` function.
   - Launch Goroutines that `range` over the `EventStream` channel and simply `fmt.Printf("[%s] %s: %s\n", event.Source, event.Level, event.Message)`.
4. **Wire it together in Main**:
   - Update `main.go` to initialize the Config, create the Hub, start the Processor pool, and kick off a Tailer for each log file defined in the config.

## Phase 4: Output Sinks (WebSocket)
1. **Setup WebSocket Library**:
   - Run: `go get github.com/gorilla/websocket`
2. **Setup WebSocket Server**: 
   - Create `internal/api/server.go`.
   - Create a simple HTTP server on port `:9090` with a `/ws` route handling protocol upgrades.
3. **Broadcast Events**: 
   - Modify the Hub's Processor pool (or create a dedicated broadcaster Goroutine) to maintain a list of active WebSocket clients.
   - When a `LogEvent` is pulled from the channel, marshal it to JSON and send it over the active WebSocket connections.

## Phase 5: Resource Monitoring & Health Probing
1. **Implement Health Probes**: 
   - Create `internal/metrics/health.go`.
   - Write a Goroutine that triggers every 30 seconds to make `http.Get` requests to the URLs in `config.yaml`, calculating the latency (`time.Since`).
2. **Implement Process Tracking (Optional for V1 MVP)**: 
   - Run: `go get github.com/shirou/gopsutil/v3/process`
   - Add a Goroutine to capture CPU/Memory for GeekSuite PIDs.
3. **Broadcast Metrics**: 
   - Ensure the health status and latency are periodically sent over the WebSocket stream.

## Phase 6: Polish
1. **Add TUI**: 
   - Run: `go get github.com/charmbracelet/bubbletea`
   - Implement a basic terminal interface in `cmd/geekwatch/tui.go` to show live counts of ERRORs and WARNs without needing a browser.
2. **Handle Graceful Shutdown**: 
   - In `main.go`, set up a channel to listen for `os.Interrupt` (SIGTERM/SIGINT).
   - Ensure you cleanly stop tailing files and close the HTTP server before exiting.
