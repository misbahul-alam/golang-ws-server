# golang-ws-server

A minimal WebSocket chat server built with Go.

## Run

```bash
go run ./cmd/server
```
Server starts on `http://localhost:8080`.

## Connect

**Endpoint:** `ws://localhost:8080/ws`

**Username (Optional):**
`ws://localhost:8080/ws?username=YourName`

## Features
- Real-time broadcasting
- Concurrent design
- Memory-safe client management
