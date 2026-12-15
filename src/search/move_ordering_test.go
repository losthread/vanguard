/**
  @author: Parth Naik
*/

package search

import (
	"testing"

	"github.com/losthread/vanguard/src/board"
	"github.com/losthread/vanguard/src/moves"
)

func TestOrderMoves(t *testing.T) {
	b := &board.Board{}

	b.Pieces[board.White][board.Pawn] = board.SetBit(0, 8)
	b.Pieces[board.White][board.Queen] = board.SetBit(0, 9)

	b.Pieces[board.Black][board.Pawn] = board.SetBit(0, 16)
	b.Pieces[board.Black][board.Queen] = board.SetBit(0, 17)

	legalMoves := []*moves.Move{
		{From: 8, To: 24, Piece: board.Pawn, Flags: moves.QuietMove},
		{From: 9, To: 16, Piece: board.Queen, Flags: moves.Capture},
		{From: 8, To: 17, Piece: board.Pawn, Flags: moves.Capture},
		{From: 8, To: 16, Piece: board.Pawn, Promotion: board.Queen, Flags: moves.Promotion},
	}

	orderMoves(b, legalMoves)

	expected := []uint8{8, 9, 8, 8}
	expectedFlags := []uint8{
		moves.Capture,
		moves.Capture,
		moves.Promotion,
		moves.QuietMove,
	}

	for i, move := range legalMoves {
		if move.From != expected[i] {
			t.Errorf("move %d: expected from square %d, got %d", i, expected[i], move.From)
		}

		if move.Flags != expectedFlags[i] {
			t.Errorf("move %d: expected flag %d, got %d", i, expectedFlags[i], move.Flags)
		}
	}
}

func TestMoveOrderingScore(t *testing.T) {
	b := &board.Board{}

	b.Pieces[board.Black][board.Queen] = board.SetBit(0, 16)

	capture := &moves.Move{
		From:  8,
		To:    16,
		Piece: board.Pawn,
		Flags: moves.Capture,
	}

	promotion := &moves.Move{
		From:      48,
		To:        56,
		Piece:     board.Pawn,
		Promotion: board.Queen,
		Flags:     moves.Promotion,
	}

	quiet := &moves.Move{
		From:  8,
		To:    24,
		Piece: board.Pawn,
		Flags: moves.QuietMove,
	}

	captureScore := moveOrderingScore(b, capture)
	promotionScore := moveOrderingScore(b, promotion)
	quietScore := moveOrderingScore(b, quiet)

	if captureScore <= promotionScore {
		t.Errorf("capture score should be higher than promotion score")
	}

	if promotionScore <= quietScore {
		t.Errorf("promotion score should be higher than quiet move score")
	}
}

func TestPieceValue(t *testing.T) {
	tests := []struct {
		piece board.Piece
		want  int
	}{
		{board.Pawn, PawnValue},
		{board.Knight, KnightValue},
		{board.Bishop, BishopValue},
		{board.Rook, RookValue},
		{board.Queen, QueenValue},
		{board.King, KingValue},
	}

	for _, test := range tests {
		got := pieceValue(test.piece)

		if got != test.want {
			t.Errorf("pieceValue(%d): expected %d, got %d", test.piece, test.want, got)
		}
	}
}
