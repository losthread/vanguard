/**
 * @author: Parth Naik
 * Position evaluation
 * evaluates position based on material and piece placement
 */

package search

import "github.com/losthread/vanguard/src/board"

const (
	PawnValue   int = 100
	KnightValue int = 300
	BishopValue int = 320
	RookValue   int = 500
	QueenValue  int = 900
	KingValue   int = 0
)

// evaluate balance of a position
func EvaluateMaterial(b *board.Board) int {
	values := [6]int{
		PawnValue,
		KnightValue,
		BishopValue,
		RookValue,
		QueenValue,
		KingValue,
	}

	var score int

	for piece := board.Pawn; piece <= board.King; piece++ {
		whitePieces := b.Pieces[board.White][piece]
		blackPieces := b.Pieces[board.Black][piece]

		score += (countBits(whitePieces) - countBits(blackPieces)) * values[piece]
	}

	if b.SideToMove == board.Black {
		score = -score
	}

	return score
}

// evaluate positional advantages
func EvaluatePosition(b *board.Board) int {
	var score int

	score += evaluateMaterialBalance(b)
	score += evaluatePieceSquareTables(b, board.White)
	score -= evaluatePieceSquareTables(b, board.Black)

	if b.SideToMove == board.Black {
		score = -score
	}

	return score
}

// calculate balance from white's side
func evaluateMaterialBalance(b *board.Board) int {
	values := [6]int{
		PawnValue,
		KnightValue,
		BishopValue,
		RookValue,
		QueenValue,
		KingValue,
	}

	var score int

	for piece := board.Pawn; piece <= board.King; piece++ {
		whitePieces := b.Pieces[board.White][piece]
		blackPieces := b.Pieces[board.Black][piece]

		score += (countBits(whitePieces) - countBits(blackPieces)) * values[piece]
	}

	return score
}

// calculate positional bonuses for a color
func evaluatePieceSquareTables(b *board.Board, color board.Color) int {
	var score int

	for piece := board.Pawn; piece <= board.King; piece++ {
		pieces := b.Pieces[color][piece]

		for pieces != 0 {
			square := uint8(0)

			for !board.CheckBit(pieces, square) {
				square++
			}

			pieces = board.ClearBit(pieces, square)

			if color == board.Black {
				square ^= 56
			}

			score += pieceSquareBonus(piece, square)
		}
	}

	return score
}

// calculate positional bonus for a piece on a square
func pieceSquareBonus(piece board.Piece, square uint8) int {
	file := int(square % 8)
	rank := int(square / 8)

	fileDistance := abs(2 * file - 7)
	rankDistance := abs(2 * rank - 7)

	// higher val. is closer to the center
	center := 14 - fileDistance - rankDistance

	switch piece {
		case board.Pawn:
			// central control is beneficial
			return rank * 5 + center * 2

		case board.Knight:
			// knights are stronger near the center
			return center * 4

		case board.Bishop:
			// bishops benefit from central squares
			return center * 2

		case board.Rook:
			// rooks on the seventh rank are nice
			if rank == 6 {
				return 20
			}

			return 0

		case board.Queen:
			return center

		case board.King:
			// king near the castling squares is safer
			if rank == 0 {
				if file == 2 || file == 6 {
					return 20
				}

				if file == 1 || file == 5 {
					return 10
				}
			}

			return 0
	}
	
	return 0
}

// count the number of set bits in a bitboard
func countBits(bitboard board.Bitboard) int {
	count := 0

	for bitboard != 0 {
		bitboard &= bitboard - 1
		count++
	}

	return count
}

// return the absolute value of an integer
func abs(value int) int {
	if value < 0 {
		return -value
	}

	return value
}
