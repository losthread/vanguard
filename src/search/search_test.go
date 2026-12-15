/**
  @author: Parth Naik
*/

package search

import (
	"testing"

	"github.com/losthread/vanguard/src/board"
	"github.com/losthread/vanguard/src/moves"
)

// create a board from a FEN string
func newSearchTestBoard(t *testing.T, fen string) *board.Board {
	t.Helper()

	b, err := board.ParseFEN(fen)

	if err != nil {
		t.Fatalf("failed to parse FEN: %v", err)
	}

	return b
}

// check whether the returned move is legal
func isLegalMove(b *board.Board, target *moves.Move) bool {
	if target == nil {
		return false
	}

	legalMoves := moves.GenerateLegalMoves(b)

	for _, move := range legalMoves {
		if move.From == target.From &&
			move.To == target.To &&
			move.Piece == target.Piece &&
			move.Promotion == target.Promotion &&
			move.Flags == target.Flags {
			return true
		}
	}

	return false
}

func TestSearchBestMove(t *testing.T) {
	b := board.NewBoard()

	tests := []struct {
		name  string
		depth int
	}{
		{"depth_1", 1},
		{"depth_2", 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			move, _ := SearchBestMove(b, test.depth)

			if !isLegalMove(b, move) {
				t.Fatal("search did not return a legal move")
			}
		})
	}
}

func TestSearchCheckmate(t *testing.T) {
	b := newSearchTestBoard(t, "7k/6Q1/6K1/8/8/8/8/8 b - - 0 1")

	move, score := SearchBestMove(b, 3)

	if move != nil {
		t.Fatal("expected nil move in checkmate position")
	}

	if score != -MateScore {
		t.Fatalf("expected score %d, got %d", -MateScore, score)
	}
}

func TestSearchStalemate(t *testing.T) {
	b := newSearchTestBoard(t, "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1")

	move, score := SearchBestMove(b, 3)

	if move != nil {
		t.Fatal("expected nil move in stalemate position")
	}

	if score != 0 {
		t.Fatalf("expected score 0, got %d", score)
	}
}

func TestSearchBoardIntegrity(t *testing.T) {
	b := board.NewBoard()
	originalFEN := board.ToFEN(b)

	SearchBestMove(b, 3)

	currentFEN := board.ToFEN(b)

	if currentFEN != originalFEN {
		t.Fatalf("search modified the original board\nexpected: %s\ngot: %s", originalFEN, currentFEN)
	}
}

func TestSearchInvalidInput(t *testing.T) {
	move, score := SearchBestMove(nil, 3)

	if move != nil || score != 0 {
		t.Fatalf("expected nil move and score 0, got move=%v score=%d", move, score)
	}
}
