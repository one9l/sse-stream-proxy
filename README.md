# sse-stream-proxy

`sseproxy` is a small HTTP reverse proxy for server-sent event streams. It forwards event bytes without rewriting them and keeps in-memory counters for completed streams, dispatched events, and stream duration.

## Quick start

Install and run against a local event source:

```sh
go install github.com/one9l/sse-stream-proxy@latest
sseproxy --listen :8080 --upstream http://localhost:9000
```

The listener logs its address and upstream at startup:

```text
2026/01/14 10:02:11 sseproxy listening on :8080 upstream http://localhost:9000
```

Read the stream with curl:

```sh
curl -N http://localhost:8080/stream
```

```text
event: tick
data: {"seq":1}

event: tick
data: {"seq":2}
```

Inspect the counters in another terminal:

```sh
curl -s http://localhost:8080/stats
```

```json
{"active":0,"completed":2,"events":14,"average_duration_ms":183.5}
```

## How it works

The proxy opens one upstream request per downstream request and forwards `Last-Event-ID` when present. Response headers are copied with hop-by-hop headers removed. The body is scanned line by line with a bounded buffer; lines are written through immediately and flushed after each line. An event is counted when a blank line closes a block that contained at least one SSE field (`data:`, `event:`, `id:`, or `retry:`). Comment-only keepalives are forwarded but not counted.

Duration is wall-clock time from the first upstream byte handoff to the end of the downstream copy. Counters are process-local and reset on restart.

## Options

| Flag | Default | Purpose |
| --- | --- | --- |
| `--listen` | `:8080` | Address for the proxy listener. |
| `--upstream` | `http://localhost:9000` | Base URL of the SSE source. |
| `--header-timeout` | `10s` | Maximum wait for upstream response headers. |

Only `GET` is accepted on `/stream`; `/stats` returns the current JSON snapshot. Upstream schemes are limited to `http` and `https`.

## Project layout

- `main.go` parses flags and starts the HTTP server.
- `proxy.go` forwards streams and counts dispatched events.
- `recorder.go` stores counters and serves `/stats`.
- `proxy_test.go` exercises event counting and path joining.

## Development

```sh
gofmt -w .
go vet ./...
go test ./...
```

The code uses only the Go standard library. Tests use `httptest` and do not require network access.

## Limitations

The proxy does not reconnect dropped upstream streams, rewrite event payloads, or persist counters. It assumes newline-delimited SSE framing and a single upstream origin. Very large individual SSE lines beyond the scanner limit terminate the stream copy.
