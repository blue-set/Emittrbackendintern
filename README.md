# 4-in-a-Row Multiplayer Game

A real-time multiplayer implementation of Connect Four using Go (Backend) and React (Frontend).

## Features
- **Real-time Gameplay**: WebSocket-based communication.
- **Bot Player**: Smarter-than-random bot utilizing Minimax heuristics.
- **Resilience**: Reconnection support (30s grace period) using session storage.
- **Architecture**: Clean Go architecture with split Game/Manager/Repository layers.

## Tech Stack
- **Backend**: Go 1.23, Gorilla WebSocket
- **Frontend**: React, Vite, TailwindCSS
- **Infrastructure**: Docker Compose, PostgreSQL, Kafka

## How to Run

### Prerequisites
- [Go 1.23+](https://go.dev/dl/)
- Node.js & NPM
- (Optional) Docker Desktop

### Option 1: Docker (Recommended)
```bash
docker-compose up --build
```

### Option 2: Local Lite Mode (No Docker)
If you don't have Docker, the app falls back to In-Memory storage and Console logging.

1. **Backend**:
   ```bash
   go mod tidy
   go run cmd/server/main.go
   ```
2. **Frontend**:
   ```bash
   cd web
   npm install
   npm run dev
   ```
   Open http://localhost:5173
