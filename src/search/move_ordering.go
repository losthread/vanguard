/**
 * @author: Parth Naik
 * prioritizes promising moves to improve alpha-beta pruning
 */

package search

import (
	"sort"

	"github.com/losthread/vanguard/src/board"
	"github.com/losthread/vanguard/src/moves"
)

// order moves based on their priority
func orderMoves(b *board.Board, legalMoves []*moves.Move) {
	sort.SliceStable(legalMoves, func(i, j int) bool {
		scoreI := moveOrderingScore(b, legalMoves[i])
		scoreJ := moveOrderingScore(b, legalMoves[j])

		return scoreI > scoreJ
	})
}

// calculate priority score of a move
func moveOrderingScore(b *board.Board, move *moves.Move) int {
	if move.Flags == moves.EnPassant {
		return 10000 + PawnValue * 10 - PawnValue
	}

	if move.Flags == moves.Capture || move.Flags == moves.PromotionCapture {
		capturedPiece, _, exists := b.PieceAt(move.To)

		if !exists {
			return 10000
		}

		return 10000 + pieceValue(capturedPiece) * 10 - pieceValue(move.Piece)
	}

	if move.Flags == moves.Promotion {
		return 9000 + pieceValue(move.Promotion)
	}

	return 0
}

// return the material value of a piece
func pieceValue(piece board.Piece) int {
	values := [6]int{
		PawnValue,
		KnightValue,
		BishopValue,
		RookValue,
		QueenValue,
		KingValue,
	}

	if piece > board.King {
		return 0
	}

	return values[piece]
}
