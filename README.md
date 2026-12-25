# Go Load Balancer

A lightweight HTTP load balancer written in Go.
Uses Round Robin and the Go standard library with no external dependencies.

## Configuration

Configure the listening port and backend addresses in `config.json`:

```json
{
    "port": 8080,
    "backends": [
        "http://localhost:8081",
        "http://localhost:8082",
        "http://localhost:8083"
    ]
}
```

## Getting Started

Start backend instances in separate terminals:

```bash
go run ./cmd/backend -port=8081
go run ./cmd/backend -port=8082
go run ./cmd/backend -port=8083
```

Start the load balancer from the project root:

```bash
go run ./cmd/balancer
```

Verify request distribution:

```bash
for i in {1..6}; do curl -s localhost:8080; done
```

## Benchmark

Tested locally on Apple M4 Pro (24 GB RAM) with three backend instances.

```bash
hey -n 10000 -c 100 http://localhost:8080
```

| Metric | Result |
| :--- | ---: |
| Requests | 10,000 |
| Concurrency | 100 |
| Throughput | 21,782 req/s |
| Average latency | 4.4 ms |
| P95 latency | 10.3 ms |
| P99 latency | 20.6 ms |
| Success rate | 100% |

Results from a short local benchmark without TLS.