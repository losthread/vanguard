/*
@Author: Parth Naik
*/
package moves

import (
	"testing"

	"github.com/losthread/vanguard/src/board"
)

// create an empty board for testing
func newMoveGenTestBoard() *board.Board {
	return &board.Board{
		SideToMove: board.White,
		EnPassant:  -1,
	}
}

// place a piece on the given square
func placeMoveGenPiece(b *board.Board, color board.Color, piece board.Piece, square uint8) {
	b.Pieces[color][piece] = board.SetBit(b.Pieces[color][piece], square)
}

// check whether a move exists in the given move list
func hasMove(moves []*Move, from, to uint8, flags uint8) bool {
	for _, move := range moves {
		if move.From == from && move.To == to && move.Flags == flags {
			return true
		}
	}

	return false
}

// count moves with the given flags
func countMovesWithFlags(moves []*Move, flags uint8) int {
	count := 0

	for _, move := range moves {
		if move.Flags == flags {
			count++
		}
	}

	return count
}

// test pawn move generation
func TestGeneratePawnMoves(t *testing.T) {
	t.Run("white_single_and_double_push", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.Pawn, 8)

		moves := GeneratePawnMoves(b)

		if !hasMove(moves, 8, 16, QuietMove) {
			t.Error("expected single pawn push from a2 to a3")
		}

		if !hasMove(moves, 8, 24, DoublePawnPush) {
			t.Error("expected double pawn push from a2 to a4")
		}

		if len(moves) != 2 {
			t.Errorf("expected 2 moves, got %d", len(moves))
		}
	})

	t.Run("black_single_and_double_push", func(t *testing.T) {
		b := newMoveGenTestBoard()
		b.SideToMove = board.Black
		placeMoveGenPiece(b, board.Black, board.Pawn, 55)

		moves := GeneratePawnMoves(b)

		if !hasMove(moves, 55, 47, QuietMove) {
			t.Error("expected single pawn push from h7 to h6")
		}

		if !hasMove(moves, 55, 39, DoublePawnPush) {
			t.Error("expected double pawn push from h7 to h5")
		}

		if len(moves) != 2 {
			t.Errorf("expected 2 moves, got %d", len(moves))
		}
	})

	t.Run("blocked_pawn_push", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.Pawn, 8)
		placeMoveGenPiece(b, board.White, board.Pawn, 16)

		moves := GeneratePawnMoves(b)

		if hasMove(moves, 8, 16, QuietMove) {
			t.Error("pawn should not move forward onto an occupied square")
		}

		if hasMove(moves, 8, 24, DoublePawnPush) {
			t.Error("pawn should not double push through an occupied square")
		}
	})

	t.Run("pawn_capture", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.Pawn, 28)
		placeMoveGenPiece(b, board.Black, board.Knight, 35)

		moves := GeneratePawnMoves(b)

		if !hasMove(moves, 28, 35, Capture) {
			t.Error("expected pawn capture from e4 to d5")
		}
	})

	t.Run("pawn_promotion", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.Pawn, 48)

		moves := GeneratePawnMoves(b)

		if countMovesWithFlags(moves, Promotion) != 4 {
			t.Errorf("expected 4 promotion moves, got %d", countMovesWithFlags(moves, Promotion))
		}

		if len(moves) != 4 {
			t.Errorf("expected 4 moves, got %d", len(moves))
		}
	})

	t.Run("pawn_promotion_capture", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.Pawn, 54)
		placeMoveGenPiece(b, board.Black, board.Rook, 63)

		moves := GeneratePawnMoves(b)

		if countMovesWithFlags(moves, PromotionCapture) != 4 {
			t.Errorf("expected 4 promotion captures, got %d", countMovesWithFlags(moves, PromotionCapture))
		}
	})

	t.Run("en_passant", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.Pawn, 36)
		placeMoveGenPiece(b, board.Black, board.Pawn, 35)
		b.EnPassant = 43

		moves := GeneratePawnMoves(b)

		if !hasMove(moves, 36, 43, EnPassant) {
			t.Error("expected en passant move from e5 to d6")
		}
	})

	t.Run("blocked_double_push", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.Pawn, 8)
		placeMoveGenPiece(b, board.Black, board.Knight, 24)

		moves := GeneratePawnMoves(b)

		if hasMove(moves, 8, 24, DoublePawnPush) {
			t.Error("pawn should not double push through an occupied square")
		}
	})
}

// test knight move generation
func TestGenerateKnightMoves(t *testing.T) {
	b := newMoveGenTestBoard()
	placeMoveGenPiece(b, board.White, board.Knight, 27)

	moves := GenerateKnightMoves(b)

	if len(moves) != 8 {
		t.Errorf("expected 8 knight moves, got %d", len(moves))
	}

	if !hasMove(moves, 27, 44, QuietMove) {
		t.Error("expected knight move from d4 to e6")
	}
}

// test bishop move generation
func TestGenerateBishopMoves(t *testing.T) {
	b := newMoveGenTestBoard()
	placeMoveGenPiece(b, board.White, board.Bishop, 27)

	moves := GenerateBishopMoves(b)

	if len(moves) != 13 {
		t.Errorf("expected 13 bishop moves, got %d", len(moves))
	}

	if !hasMove(moves, 27, 63, QuietMove) {
		t.Error("expected bishop move from d4 to h8")
	}
}

// test rook move generation
func TestGenerateRookMoves(t *testing.T) {
	b := newMoveGenTestBoard()
	placeMoveGenPiece(b, board.White, board.Rook, 27)

	moves := GenerateRookMoves(b)

	if len(moves) != 14 {
		t.Errorf("expected 14 rook moves, got %d", len(moves))
	}

	if !hasMove(moves, 27, 59, QuietMove) {
		t.Error("expected rook move from d4 to d8")
	}
}

// test queen move generation
func TestGenerateQueenMoves(t *testing.T) {
	b := newMoveGenTestBoard()
	placeMoveGenPiece(b, board.White, board.Queen, 27)

	moves := GenerateQueenMoves(b)

	if len(moves) != 27 {
		t.Errorf("expected 27 queen moves, got %d", len(moves))
	}

	if !hasMove(moves, 27, 63, QuietMove) {
		t.Error("expected queen move from d4 to h8")
	}
}

// test king move generation
func TestGenerateKingMoves(t *testing.T) {
	b := newMoveGenTestBoard()
	placeMoveGenPiece(b, board.White, board.King, 27)

	moves := GenerateKingMoves(b)

	if len(moves) != 8 {
		t.Errorf("expected 8 king moves, got %d", len(moves))
	}

	if !hasMove(moves, 27, 35, QuietMove) {
		t.Error("expected king move from d4 to d5")
	}
}

// test castling move generation
func TestGenerateCastlingMoves(t *testing.T) {
	t.Run("kingside_castling", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.King, 4)
		placeMoveGenPiece(b, board.White, board.Rook, 7)
		placeMoveGenPiece(b, board.Black, board.King, 60)

		b.CastlingRights = 1 << 0

		moves := GenerateKingMoves(b)

		if !hasMove(moves, 4, 6, KingsideCastle) {
			t.Error("expected white kingside castling")
		}
	})

	t.Run("queenside_castling", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.King, 4)
		placeMoveGenPiece(b, board.White, board.Rook, 0)
		placeMoveGenPiece(b, board.Black, board.King, 60)

		b.CastlingRights = 1 << 1

		moves := GenerateKingMoves(b)

		if !hasMove(moves, 4, 2, QueensideCastle) {
			t.Error("expected white queenside castling")
		}
	})

	t.Run("blocked_castling", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.King, 4)
		placeMoveGenPiece(b, board.White, board.Rook, 7)
		placeMoveGenPiece(b, board.White, board.Bishop, 5)
		placeMoveGenPiece(b, board.Black, board.King, 60)

		b.CastlingRights = 1 << 0

		moves := GenerateKingMoves(b)

		if hasMove(moves, 4, 6, KingsideCastle) {
			t.Error("castling should not be generated when the path is blocked")
		}
	})

	t.Run("missing_rook", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.King, 4)
		placeMoveGenPiece(b, board.Black, board.King, 60)

		b.CastlingRights = 1 << 0

		moves := GenerateKingMoves(b)

		if hasMove(moves, 4, 6, KingsideCastle) {
			t.Error("castling should not be generated without a rook")
		}
	})
}

// test the generic piece move generator
func TestGeneratePieceMoves(t *testing.T) {
	t.Run("enemy_piece_blocker", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.Rook, 0)
		placeMoveGenPiece(b, board.Black, board.Knight, 8)

		moves := GenerateRookMoves(b)

		if !hasMove(moves, 0, 8, Capture) {
			t.Error("rook should be able to capture the enemy knight")
		}

		if hasMove(moves, 0, 16, QuietMove) {
			t.Error("rook should not move beyond an occupied square")
		}
	})

	t.Run("friendly_piece_blocker", func(t *testing.T) {
		b := newMoveGenTestBoard()
		placeMoveGenPiece(b, board.White, board.Rook, 0)
		placeMoveGenPiece(b, board.White, board.Pawn, 8)
		placeMoveGenPiece(b, board.Black, board.Knight, 16)

		moves := GenerateRookMoves(b)

		if hasMove(moves, 0, 8, QuietMove) {
			t.Error("rook should not move onto a friendly piece")
		}

		if hasMove(moves, 0, 16, Capture) {
			t.Error("rook should not capture through a friendly piece")
		}
	})
}

// test move generation from the starting position
func TestGenerateStartingPositionMoves(t *testing.T) {
	b := board.NewBoard()

	moves := GeneratePawnMoves(b)

	if len(moves) != 16 {
		t.Errorf("expected 16 pawn moves, got %d", len(moves))
	}

	if len(GenerateKnightMoves(b)) != 4 {
		t.Errorf("expected 4 knight moves, got %d", len(GenerateKnightMoves(b)))
	}

	if len(GenerateBishopMoves(b)) != 0 {
		t.Errorf("expected 0 bishop moves, got %d", len(GenerateBishopMoves(b)))
	}

	if len(GenerateRookMoves(b)) != 0 {
		t.Errorf("expected 0 rook moves, got %d", len(GenerateRookMoves(b)))
	}

	if len(GenerateQueenMoves(b)) != 0 {
		t.Errorf("expected 0 queen moves, got %d", len(GenerateQueenMoves(b)))
	}

	if len(GenerateKingMoves(b)) != 0 {
		t.Errorf("expected 0 king moves, got %d", len(GenerateKingMoves(b)))
	}
}
