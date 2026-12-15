/**
  @author: Parth Naik
*/

package search

import (
	"testing"

	"github.com/losthread/vanguard/src/board"
)

// parse a FEN position for evaluation tests
func newEvaluationTestBoard(t *testing.T, fen string) *board.Board {
	t.Helper()

	b, err := board.ParseFEN(fen)

	if err != nil {
		t.Fatalf("failed to parse FEN: %v", err)
	}

	return b
}

func TestEvaluateMaterial(t *testing.T) {
	tests := []struct {
		name     string
		fen      string
		expected int
	}{
		{
			name:     "equal_material",
			fen:      "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			expected: 0,
		},
		{
			name:     "white_extra_pawn",
			fen:      "4k3/8/8/8/8/8/P7/4K3 w - - 0 1",
			expected: 100,
		},
		{
			name:     "black_extra_knight",
			fen:      "4k3/8/8/8/8/8/8/1n2K3 w - - 0 1",
			expected: -300,
		},
		{
			name:     "black_to_move",
			fen:      "4k3/8/8/8/8/8/P7/4K3 b - - 0 1",
			expected: -100,
		},
		{
			name:     "white_extra_queen",
			fen:      "4k3/8/8/8/8/8/8/Q3K3 w - - 0 1",
			expected: 900,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			b := newEvaluationTestBoard(t, test.fen)

			got := EvaluateMaterial(b)

			if got != test.expected {
				t.Errorf("expected %d, got %d", test.expected, got)
			}
		})
	}
}

func TestEvaluatePosition(t *testing.T) {
	tests := []struct {
		name     string
		fen      string
		expected int
	}{
		{
			name:     "equal_position",
			fen:      "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			expected: 0,
		},
		{
			name:     "white_knight_center",
			fen:      "4k3/8/8/8/3N4/8/8/4K3 w - - 0 1",
			expected: 348,
		},
		{
			name:     "white_knight_edge",
			fen:      "4k3/8/8/8/8/8/8/N3K3 w - - 0 1",
			expected: 300,
		},
		{
			name:     "black_knight_center",
			fen:      "4k3/8/8/8/3n4/8/8/4K3 w - - 0 1",
			expected: -348,
		},
		{
			name:     "black_to_move",
			fen:      "4k3/8/8/8/3n4/8/8/4K3 b - - 0 1",
			expected: 348,
		},
		{
			name:     "white_advanced_pawn",
			fen:      "4k3/8/8/8/P7/8/8/4K3 w - - 0 1",
			expected: 127,
		},
		{
			name:     "white_starting_pawn",
			fen:      "4k3/8/8/8/8/8/P7/4K3 w - - 0 1",
			expected: 109,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			b := newEvaluationTestBoard(t, test.fen)

			got := EvaluatePosition(b)

			if got != test.expected {
				t.Errorf("expected %d, got %d", test.expected, got)
			}
		})
	}
}

func TestPieceSquareBonus(t *testing.T) {
	tests := []struct {
		name     string
		piece    board.Piece
		square   uint8
		expected int
	}{
		{
			name:     "pawn_advancement",
			piece:    board.Pawn,
			square:   24,
			expected: 27,
		},
		{
			name:     "knight_center",
			piece:    board.Knight,
			square:   27,
			expected: 48,
		},
		{
			name:     "knight_corner",
			piece:    board.Knight,
			square:   0,
			expected: 0,
		},
		{
			name:     "bishop_center",
			piece:    board.Bishop,
			square:   27,
			expected: 24,
		},
		{
			name:     "rook_seventh_rank",
			piece:    board.Rook,
			square:   48,
			expected: 20,
		},
		{
			name:     "queen_center",
			piece:    board.Queen,
			square:   27,
			expected: 12,
		},
		{
			name:     "king_castling_square",
			piece:    board.King,
			square:   2,
			expected: 20,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := pieceSquareBonus(test.piece, test.square)

			if got != test.expected {
				t.Errorf("expected %d, got %d", test.expected, got)
			}
		})
	}
}

func TestEvaluatePieceSquareTables(t *testing.T) {
	tests := []struct {
		name     string
		fen      string
		color    board.Color
		expected int
	}{
		{
			name:     "white_knight_center",
			fen:      "4k3/8/8/8/3N4/8/8/4K3 w - - 0 1",
			color:    board.White,
			expected: 48,
		},
		{
			name:     "black_knight_center",
			fen:      "4k3/8/8/8/3n4/8/8/4K3 w - - 0 1",
			color:    board.Black,
			expected: 48,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			b := newEvaluationTestBoard(t, test.fen)

			got := evaluatePieceSquareTables(b, test.color)

			if got != test.expected {
				t.Errorf("expected %d, got %d", test.expected, got)
			}
		})
	}
}

func TestCountBits(t *testing.T) {
	tests := []struct {
		name     string
		bitboard board.Bitboard
		expected int
	}{
		{
			name:     "empty",
			bitboard: 0,
			expected: 0,
		},
		{
			name:     "single_bit",
			bitboard: 1,
			expected: 1,
		},
		{
			name:     "multiple_bits",
			bitboard: 0b101101,
			expected: 4,
		},
		{
			name:     "all_bits",
			bitboard: ^board.Bitboard(0),
			expected: 64,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := countBits(test.bitboard)

			if got != test.expected {
				t.Errorf("expected %d, got %d", test.expected, got)
			}
		})
	}
}

func TestAbs(t *testing.T) {
	tests := []struct {
		name     string
		value    int
		expected int
	}{
		{name: "positive", value: 5, expected: 5},
		{name: "negative", value: -5, expected: 5},
		{name: "zero", value: 0, expected: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := abs(test.value)

			if got != test.expected {
				t.Errorf("expected %d, got %d", test.expected, got)
			}
		})
	}
}
