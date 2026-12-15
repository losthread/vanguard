# Vanguard

[![Latest release](https://img.shields.io/github/v/release/losthread/vanguard?sort=semver&label=release)](https://github.com/losthread/vanguard/releases/latest)

A fast, classical chess engine around 1000-1200 elo under a 20Kb executable in Go, has a NextJS frontend for playing against it, or use the CLI after installing it from [releases](https://github.com/losthread/vanguard/releases/latest).

It uses bitboard-based (64-bit int) board representation. It generates pseudo-legal moves for all pieces, filters them into legal moves, and also handles special moves including castling, en passant, and promotions. The search pipeline uses Negamax with Alpha-Beta pruning, iterative deepening, and move ordering. Quiescence search looks further into important captures to avoid stopping the search in the middle of a tactical sequence. Position evaluation scores the board using piece values and piece-square tables to determine which side has positional and material advantage.

## Features

Engine

- Legal and pseudo-legal move generation
- Castling, en passant, and pawn promotion
- FEN parsing and serialization.

Interfaces

- TUI using UCI protocol
- Interactive nextJS web interface

## Usage

Visit [Vanguard](https://losthread.github.io/vanguard/) to play directly with the hosted server.

## Building and running

Prerequisites

- Go 1.23+
- Node.js 20.9+ and npm
- Docker and Docker Compose (optional)

Clone the repo

```bash
git clone https://github.com/losthread/vanguard.git
cd vanguard
```

### Running with docker

From the project root:

```bash
docker compose up --build

docker compose down #to stop the container
```

Then just visit *https://localhost:3000* for the web interaface

### Running without docker

Build and run the Engine

```bash
go build -o bin/vanguard ./cmd/vanguard
./bin/vanguard
```

This will enable the UCI interface, the following commands are suported

```bash
uci
isready
position startpos <your_move> (eg: g1f3 for knight g1 -> f3)
go depth <1-8>
quit
```

### Run the backend

```bash
go run ./cmd/vanguard
http://localhost:8000
```

### Run the frontend

```bash
cd web
npm install
npm run dev
```

## API

### POST /api/move

Requests the engine's best move for a given position.

Request:

```json
{
  "fen": "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
  "depth": 4
}
```

Response:

```json
{
  "bestmove": "b1c3",
  "score": 18
}
```

Open http://localhost:3000.

## File Structure

```text
vanguard/
├── .github/
│   ├── workflows/
│   │   ├── ci.yaml      # CI pipeline
│   │   ├── cd.yaml      # CD pipeline
│   │   └── pages.yaml   # CD pipeline
├── assets/
├── cmd/
│   └── vanguard/        # HTTP API entrypoint
│       └── main.go
├── src/
│   ├── api/
│   ├── board/
│   ├── moves/
│   ├── search/
│   └── uci/             # universal chess interface GUI helpers
├── web/
│   ├── Dockerfile
│   └── app/
├── Dockerfile
├── docker-compose.yaml
├── go.mod
├── LICENSE
└── README.md
```

## Reference

Huge thanks to https://chessprogramming.org for navigating me through the planning of the engine and its components. Also check out their subreddit https://www.reddit.com/r/chessprogramming/

PS: It beat me in bullet/blitz and time controls, and lost in rapid, although the Elo rating is not formally verified yet, I used 2 accounts on https://www.chess.com to play against it and used their game review to get an estimate of the rating.

### AI Disclosure

I used deepseek v4.1 flash on opencode for some tests and calculations, debugging the frontend, naming CLI comands and help with CI/CD pipelines.

## Limitations

- It plays really well at times, although it makes unnecessary pawn pushes frequently

## Contributions

Contributions are welcome! Feel free to open issues or make a PR

## License

MIT
