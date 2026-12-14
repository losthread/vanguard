/**
 * @author: Parth Naik
 * Move validation module
 * Checks whether pseudo legal moves are strictly legal w.r.t chess rules
 *
 * We simulate each move on a board copy and check if
 * the moving side's king is left in check
 */

package moves

import (
	"github.com/losthread/vanguard/src/board"
)

// find the square occupied by given color's king
func findKingSquare(b *board.Board, color board.Color) (uint8, bool) {
	king := b.Pieces[color][board.King]

	for square := uint8(0); square < 64; square++ {
		if board.CheckBit(king, square) {
			return square, true
		}
	}

	return 0, false
}

// apply a move to a board copy
func makeMove(b *board.Board, move *Move) {
	color := b.SideToMove
	enemyColor := color ^ 1

	// check whether the move is a capture
	capture := move.Flags == Capture || move.Flags == PromotionCapture || move.Flags == EnPassant

	// remove the moving piece from its source square
	b.Pieces[color][move.Piece] = board.ClearBit(
		b.Pieces[color][move.Piece],
		move.From,
	)

	// handle captures
	switch move.Flags {
	case Capture, PromotionCapture:
		for piece := board.Pawn; piece <= board.King; piece++ {
			if board.CheckBit(b.Pieces[enemyColor][piece], move.To) {
				b.Pieces[enemyColor][piece] = board.ClearBit(
					b.Pieces[enemyColor][piece],
					move.To,
				)
				break
			}
		}

	case EnPassant:
		capturedSquare := move.To

		if color == board.White {
			capturedSquare -= 8
		} else {
			capturedSquare += 8
		}

		b.Pieces[enemyColor][board.Pawn] = board.ClearBit(
			b.Pieces[enemyColor][board.Pawn],
			capturedSquare,
		)
	}

	// handle promotion
	if move.Flags == Promotion || move.Flags == PromotionCapture {
		b.Pieces[color][move.Promotion] = board.SetBit(
			b.Pieces[color][move.Promotion],
			move.To,
		)
	} else {
		b.Pieces[color][move.Piece] = board.SetBit(
			b.Pieces[color][move.Piece],
			move.To,
		)
	}

	// handle castling rook movement
	if move.Flags == KingsideCastle {
		rookFrom := move.From + 3
		rookTo := move.From + 1

		b.Pieces[color][board.Rook] = board.ClearBit(
			b.Pieces[color][board.Rook],
			rookFrom,
		)

		b.Pieces[color][board.Rook] = board.SetBit(
			b.Pieces[color][board.Rook],
			rookTo,
		)
	} else if move.Flags == QueensideCastle {
		rookFrom := move.From - 4
		rookTo := move.From - 1

		b.Pieces[color][board.Rook] = board.ClearBit(
			b.Pieces[color][board.Rook],
			rookFrom,
		)

		b.Pieces[color][board.Rook] = board.SetBit(
			b.Pieces[color][board.Rook],
			rookTo,
		)
	}

	// update castling rights
	if move.Piece == board.King {
		if color == board.White {
			b.CastlingRights &^= 0b0011
		} else {
			b.CastlingRights &^= 0b1100
		}
	}

	// remove castling rights when a rook moves
	if move.Piece == board.Rook {
		switch move.From {
		case 0:
			b.CastlingRights &^= 1 << 1
		case 7:
			b.CastlingRights &^= 1 << 0
		case 56:
			b.CastlingRights &^= 1 << 3
		case 63:
			b.CastlingRights &^= 1 << 2
		}
	}

	// remove castling rights when a rook is captured
	if capture {
		switch move.To {
		case 0:
			b.CastlingRights &^= 1 << 1
		case 7:
			b.CastlingRights &^= 1 << 0
		case 56:
			b.CastlingRights &^= 1 << 3
		case 63:
			b.CastlingRights &^= 1 << 2
		}
	}

	// update en passant square
	b.EnPassant = -1

	if move.Flags == DoublePawnPush {
		if color == board.White {
			b.EnPassant = int8(move.From + 8)
		} else {
			b.EnPassant = int8(move.From - 8)
		}
	}

	// update halfmove clock
	if move.Piece == board.Pawn || capture {
		b.HalfMoveClock = 0
	} else {
		b.HalfMoveClock++
	}

	// update fullmove counter
	if color == board.Black {
		b.FullMoveCounter++
	}

	// switch the side to move
	b.SideToMove = enemyColor
}

// check whether a move leaves the moving side's king safe
func IsMoveLegal(b *board.Board, move *Move) bool {
	if b == nil || move == nil || move.From >= 64 || move.To >= 64 {
		return false
	}

	color := b.SideToMove
	enemyColor := color ^ 1

	// check whether the piece type is valid
	if move.Piece > board.King {
		return false
	}

	// the source square must contain the moving piece
	if !board.CheckBit(b.Pieces[color][move.Piece], move.From) {
		return false
	}

	// the destination cannot contain a friendly piece
	if board.CheckBit(b.Occupancy(color), move.To) {
		return false
	}

	// the moving side must have a king
	kingSquare, ok := findKingSquare(b, color)
	if !ok {
		return false
	}

	// castling cannot start while the king is in check
	if move.Flags == KingsideCastle || move.Flags == QueensideCastle {
		if move.Piece != board.King || move.From != kingSquare {
			return false
		}

		if IsSquareAttacked(b, kingSquare, enemyColor) {
			return false
		}

		// check the square the king crosses
		transitSquare := move.From + 1

		if move.Flags == QueensideCastle {
			transitSquare = move.From - 1
		}

		transitBoard := *b

		transitBoard.Pieces[color][board.King] = board.ClearBit(transitBoard.Pieces[color][board.King], move.From)
		transitBoard.Pieces[color][board.King] = board.SetBit(transitBoard.Pieces[color][board.King], transitSquare)

		if IsSquareAttacked(&transitBoard, transitSquare, enemyColor) {
			return false
		}
	}

	// simulate the move on a copy of the board
	nextBoard := *b
	makeMove(&nextBoard, move)

	// find the king's new square
	kingSquare, ok = findKingSquare(&nextBoard, color)
	if !ok {
		return false
	}

	// the king must not be in check after the move
	return !IsSquareAttacked(&nextBoard, kingSquare, enemyColor)
}

// generate all pseudo legal moves
func GeneratePseudoLegalMoves(b *board.Board) []*Move {
	var moves []*Move

	moves = append(moves, GeneratePawnMoves(b)...)
	moves = append(moves, GenerateKnightMoves(b)...)
	moves = append(moves, GenerateBishopMoves(b)...)
	moves = append(moves, GenerateRookMoves(b)...)
	moves = append(moves, GenerateQueenMoves(b)...)
	moves = append(moves, GenerateKingMoves(b)...)

	return moves
}

// generate only legal moves
func GenerateLegalMoves(b *board.Board) []*Move {
	pseudoLegalMoves := GeneratePseudoLegalMoves(b)

	var legalMoves []*Move

	for _, move := range pseudoLegalMoves {
		if IsMoveLegal(b, move) {
			legalMoves = append(legalMoves, move)
		}
	}

	return legalMoves
}
