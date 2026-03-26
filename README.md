# geekWatch

`geekWatch` is a lightweight, high-concurrency observability agent written in Go. It operates as a sidecar utility to monitor systems by tailing logs, aggregating metrics, and exposing a real-time telemetry stream via WebSockets and a Terminal UI.

## Features

- **Multi-Source Tailing**: Simultaneously monitor multiple log files with support for log rotation.
- **Efficient Pattern Matching**: Identifies log levels (INFO, WARN, ERROR, CRITICAL) using fast string matching.
- **Service Health Probes**: Periodic HTTP heartbeats with latency (RTT) tracking.
- **Real-time Broadcasting**: Streams all events over WebSockets (port 9090) for external dashboards.
- **Interactive TUI**: A built-in terminal dashboard for immediate local monitoring.
- **Minimal Footprint**: Compiles to a ~12MB static binary with <15MB memory usage.

## Installation

### Prerequisites
- Go 1.21+ (Installed automatically in `~/.local/bin` if using the provided setup).

### Build from Source
```bash
go build -o geekwatch ./cmd/geekwatch
```

## Configuration

Edit `config.yaml` to define your log sources and health endpoints:

```yaml
logs:
  - path: /var/log/app.log
    source: my-app
endpoints:
  - url: http://localhost:8080/health
    name: api-health
```

## Usage

Start the agent:
```bash
./geekwatch
```

### Dashboard Controls
- **`q`** or **`Ctrl+C`**: Quit the agent.
- **WebSocket Stream**: Connect to `ws://localhost:9090/ws` for live JSON events.

## License

This project is licensed under the GNU General Public License v3.0 - see the [LICENSE](LICENSE) file for details.
