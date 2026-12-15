
/*
  @author: Parth Naik
  HTTP API for the Vanguard chess engine
*/

package api

import (
  "encoding/json"
  "net/http"
  "os"
  "strings"
  "sync"
  "github.com/losthread/vanguard/src/board"
  "github.com/losthread/vanguard/src/moves"
  "github.com/losthread/vanguard/src/search"
)

type MoveRequest struct {
  FEN string `json:"fen"`
  Depth int `json:"depth"`
}

type MoveResponse struct {
  BestMove string `json:"bestmove"`
  Score int `json:"score"`
}

var searchMutex sync.Mutex

var allowedOrigins = parseAllowedOrigins()

func parseAllowedOrigins() map[string]bool {
  raw := os.Getenv("ALLOWED_ORIGINS")
  if raw == "" {
    raw = "http://localhost:3000,http://127.0.0.1:3000"
  }

  origins := make(map[string]bool)

  for _, origin := range strings.Split(raw, ",") {
    if origin = strings.TrimSpace(origin); origin != "" {
      origins[origin] = true
    }
  }

  return origins
}

func NewHandler() http.Handler {
  mux := http.NewServeMux()
  mux.HandleFunc("/api/move", handleMove)
  mux.HandleFunc("/health", handleHealth)
  return cors(mux)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
  if r.Method != http.MethodGet && r.Method != http.MethodHead {
    http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    return
  }

  w.WriteHeader(http.StatusOK)
}

func handleMove(w http.ResponseWriter, r *http.Request) {
  if r.Method != http.MethodPost {
    http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    return
  }

  var req MoveRequest

  if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
    http.Error(w, "invalid request", http.StatusBadRequest)
    return
  }

  if req.FEN == "" {
    http.Error(w, "FEN is required", http.StatusBadRequest)
    return
  }

  if req.Depth == 0 {
    req.Depth = 4
  }

  if req.Depth < 1 || req.Depth > 8 {
    http.Error(w, "depth must be between 1 and 8", http.StatusBadRequest)
    return
  }

  b, err := board.ParseFEN(req.FEN)
  if err != nil {
    http.Error(w, "invalid FEN: "+err.Error(), http.StatusBadRequest)
    return
  }

  searchMutex.Lock()
  move, score := search.SearchBestMove(b, req.Depth)
  searchMutex.Unlock()

  response := MoveResponse{
    Score: score,
  }

  if move != nil {
    response.BestMove = moveToUCI(move)
  }

  w.Header().Set("Content-Type", "application/json")
  json.NewEncoder(w).Encode(response)
}

func moveToUCI(move *moves.Move) string {
  result := string([]byte{
    'a' + move.From % 8,
    '1' + move.From / 8,
    'a' + move.To % 8,
    '1' + move.To / 8,
  })

  if move.Flags == moves.Promotion || move.Flags == moves.PromotionCapture {
    switch move.Promotion {
    case board.Queen:
      result += "q"
    case board.Rook:
      result += "r"
    case board.Bishop:
      result += "b"
    case board.Knight:
      result += "n"
    }
  }

  return result
}

func cors(next http.Handler) http.Handler {
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    origin := r.Header.Get("Origin")

    if allowedOrigins[origin] {
      w.Header().Set("Access-Control-Allow-Origin", origin)
    }

    w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

    if r.Method == http.MethodOptions {
      w.WriteHeader(http.StatusNoContent)
      return
    }

    next.ServeHTTP(w, r)
  })
}
