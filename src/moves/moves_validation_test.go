/*
	@author: Parth Naik
*/

package moves

import (
	"github.com/losthread/vanguard/src/board"
	"testing"
)

// create an empty board for testing
func newTestBoard() *board.Board {
	return &board.Board{SideToMove: board.White, EnPassant: -1}
}

// place a piece on the given square
func placePiece(b *board.Board, color board.Color, piece board.Piece, square uint8) {
	b.Pieces[color][piece] = board.SetBit(b.Pieces[color][piece], square)
}

// test finding the king's square
func TestFindKingSquare(t *testing.T) {
	b := newTestBoard()
	placePiece(b, board.White, board.King, 4)

	square, ok := findKingSquare(b, board.White)

	if !ok {
		t.Fatal("expected to find white king")
	}

	if square != 4 {
		t.Errorf("expected square 4, got %d", square)
	}

	_, ok = findKingSquare(b, board.Black)

	if ok {
		t.Error("expected no black king")
	}
}

// test applying moves to a board copy
func TestMakeMove(t *testing.T) {
	t.Run("normal_move", func(t *testing.T) {
		b := newTestBoard()
		placePiece(b, board.White, board.King, 4)
		placePiece(b, board.White, board.Knight, 1)

		move := &Move{
			From:  1,
			To:    18,
			Piece: board.Knight,
			Flags: QuietMove,
		}

		MakeMove(b, move)

		if board.CheckBit(b.Pieces[board.White][board.Knight], 1) {
			t.Error("knight should be removed from source square")
		}

		if !board.CheckBit(b.Pieces[board.White][board.Knight], 18) {
			t.Error("knight should be placed on destination square")
		}

		if b.SideToMove != board.Black {
			t.Error("expected side to move to be black")
		}
	})

	t.Run("capture", func(t *testing.T) {
		b := newTestBoard()
		placePiece(b, board.White, board.King, 4)
		placePiece(b, board.White, board.Rook, 0)
		placePiece(b, board.Black, board.Knight, 8)

		move := &Move{
			From:  0,
			To:    8,
			Piece: board.Rook,
			Flags: Capture,
		}

		MakeMove(b, move)

		if board.CheckBit(b.Pieces[board.Black][board.Knight], 8) {
			t.Error("captured knight should be removed")
		}

		if !board.CheckBit(b.Pieces[board.White][board.Rook], 8) {
			t.Error("rook should be placed on destination square")
		}
	})

	t.Run("en_passant", func(t *testing.T) {
		b := newTestBoard()
		placePiece(b, board.White, board.King, 4)
		placePiece(b, board.White, board.Pawn, 35)
		placePiece(b, board.Black, board.Pawn, 36)

		move := &Move{
			From:  35,
			To:    44,
			Piece: board.Pawn,
			Flags: EnPassant,
		}

		MakeMove(b, move)

		if board.CheckBit(b.Pieces[board.Black][board.Pawn], 36) {
			t.Error("captured pawn should be removed")
		}

		if !board.CheckBit(b.Pieces[board.White][board.Pawn], 44) {
			t.Error("white pawn should be placed on destination square")
		}
	})

	t.Run("promotion", func(t *testing.T) {
		b := newTestBoard()
		placePiece(b, board.White, board.King, 4)
		placePiece(b, board.White, board.Pawn, 48)

		move := &Move{
			From:      48,
			To:        56,
			Piece:     board.Pawn,
			Promotion: board.Queen,
			Flags:     Promotion,
		}

		MakeMove(b, move)

		if board.CheckBit(b.Pieces[board.White][board.Pawn], 56) {
			t.Error("pawn should not remain on destination square")
		}

		if !board.CheckBit(b.Pieces[board.White][board.Queen], 56) {
			t.Error("pawn should be promoted to queen")
		}
	})

	t.Run("kingside_castling", func(t *testing.T) {
		b := newTestBoard()
		placePiece(b, board.White, board.King, 4)
		placePiece(b, board.White, board.Rook, 7)

		move := &Move{
			From:  4,
			To:    6,
			Piece: board.King,
			Flags: KingsideCastle,
		}

		MakeMove(b, move)

		if !board.CheckBit(b.Pieces[board.White][board.King], 6) {
			t.Error("king should move to g1")
		}

		if !board.CheckBit(b.Pieces[board.White][board.Rook], 5) {
			t.Error("rook should move to f1")
		}
	})
}

// test whether moves leave the king safe
func TestIsMoveLegal(t *testing.T) {
	t.Run("pinned_piece", func(t *testing.T) {
		b := newTestBoard()
		placePiece(b, board.White, board.King, 4)
		placePiece(b, board.White, board.Rook, 12)
		placePiece(b, board.Black, board.King, 56)
		placePiece(b, board.Black, board.Rook, 60)

		move := &Move{
			From:  12,
			To:    13,
			Piece: board.Rook,
			Flags: QuietMove,
		}

		if IsMoveLegal(b, move) {
			t.Error("expected pinned rook move to be illegal")
		}
	})

	t.Run("king_moves_into_check", func(t *testing.T) {
		b := newTestBoard()
		placePiece(b, board.White, board.King, 4)
		placePiece(b, board.Black, board.King, 56)
		placePiece(b, board.Black, board.Rook, 60)

		move := &Move{
			From:  4,
			To:    12,
			Piece: board.King,
			Flags: QuietMove,
		}

		if IsMoveLegal(b, move) {
			t.Error("king should not move into check")
		}
	})

	t.Run("resolve_check", func(t *testing.T) {
		b := newTestBoard()
		placePiece(b, board.White, board.King, 4)
		placePiece(b, board.White, board.Rook, 8)
		placePiece(b, board.Black, board.King, 56)
		placePiece(b, board.Black, board.Rook, 60)

		move := &Move{
			From:  8,
			To:    12,
			Piece: board.Rook,
			Flags: QuietMove,
		}

		if !IsMoveLegal(b, move) {
			t.Error("expected rook to block the check legally")
		}
	})

	t.Run("en_passant_exposes_king", func(t *testing.T) {
		b := newTestBoard()
		placePiece(b, board.White, board.King, 36)
		placePiece(b, board.White, board.Pawn, 37)
		placePiece(b, board.Black, board.King, 56)
		placePiece(b, board.Black, board.Pawn, 38)
		placePiece(b, board.Black, board.Rook, 39)

		b.EnPassant = 46

		move := &Move{
			From:  37,
			To:    46,
			Piece: board.Pawn,
			Flags: EnPassant,
		}

		if IsMoveLegal(b, move) {
			t.Error("en passant should be illegal because it exposes the king")
		}
	})

	t.Run("castling_through_attacked_square", func(t *testing.T) {
		b := newTestBoard()
		placePiece(b, board.White, board.King, 4)
		placePiece(b, board.White, board.Rook, 7)
		placePiece(b, board.Black, board.King, 56)
		placePiece(b, board.Black, board.Rook, 61)

		b.CastlingRights = 1 << 0

		move := &Move{
			From:  4,
			To:    6,
			Piece: board.King,
			Flags: KingsideCastle,
		}

		if IsMoveLegal(b, move) {
			t.Error("castling through an attacked square should be illegal")
		}
	})

	t.Run("invalid_source_square", func(t *testing.T) {
		b := newTestBoard()
		placePiece(b, board.White, board.King, 4)
		placePiece(b, board.Black, board.King, 56)

		move := &Move{
			From:  10,
			To:    18,
			Piece: board.Knight,
			Flags: QuietMove,
		}

		if IsMoveLegal(b, move) {
			t.Error("expected move from an empty square to be illegal")
		}
	})
}

// test pseudo legal and legal move generation
func TestMoveGeneration(t *testing.T) {
	t.Run("starting_position_pseudo_legal", func(t *testing.T) {
		b := board.NewBoard()

		moves := GeneratePseudoLegalMoves(b)

		if len(moves) != 20 {
			t.Errorf("expected 20 pseudo legal moves, got %d", len(moves))
		}
	})

	t.Run("starting_position_legal", func(t *testing.T) {
		b := board.NewBoard()

		moves := GenerateLegalMoves(b)

		if len(moves) != 20 {
			t.Errorf("expected 20 legal moves, got %d", len(moves))
		}
	})
}
